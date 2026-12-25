package deploy

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	assets "sbts/deploy"
	"sbts/internal/config"
	"sbts/internal/systemd"
)

type service interface {
	Check(string) error
	Action(string) error
	Inspect(bool) (systemd.State, error)
}

type fileChange struct {
	path          string
	mode          os.FileMode
	before, after []byte
}

func (f fileChange) stage(data []byte) (string, error) {
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".sbts-*.json")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Chmod(f.mode)
	}
	if err == nil {
		err = tmp.Sync()
	}
	err = errors.Join(err, tmp.Close())
	if err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}

func (f fileChange) restore() error {
	if f.before == nil {
		return os.Remove(f.path)
	}
	name, err := f.stage(f.before)
	if err != nil {
		return err
	}
	defer os.Remove(name)
	return os.Rename(name, f.path)
}

type deployment struct {
	source, run, unit fileChange
	subUnit           fileChange
	online            service
	subState          systemd.State
	desired           config.Subscription
	previous          config.Config
	state             systemd.State
}

func (d *deployment) files() []*fileChange {
	list := []*fileChange{&d.source, &d.run, &d.unit}
	if d.online != nil {
		list = append(list, &d.subUnit)
	}
	return list
}

func (d *deployment) load(s service) error {
	for _, f := range d.files() {
		info, err := os.Lstat(f.path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 4<<20 || (runtime.GOOS == "linux" && info.Mode().Perm() != f.mode) {
			return fmt.Errorf("已有文件类型、大小或权限异常：%s", f.path)
		}
		f.before, err = os.ReadFile(f.path)
		if err != nil {
			return err
		}
	}
	installed := d.unit.before != nil
	hasConfig := installed || (d.run.before != nil && d.source.before != nil && d.retained())
	if hasConfig != (d.run.before != nil) || hasConfig != (d.source.before != nil) || (installed && !bytes.Equal(d.unit.before, []byte(systemd.Template))) {
		return errors.New("发现不完整或非 SBTS 管理的部署，拒绝覆盖")
	}
	if hasConfig {
		prev, err := config.ParseSource(d.source.before)
		if err != nil {
			return err
		}
		d.previous = prev
	}
	state, err := s.Inspect(installed)
	d.state = state
	if err == nil && d.online != nil {
		if d.subUnit.before != nil && (!installed || !bytes.Equal(d.subUnit.before, assets.ManagedSubscription())) {
			return errors.New("拒绝覆盖非托管的订阅服务")
		}
		d.subState, err = d.online.Inspect(d.subUnit.before != nil)
	}
	return err
}

func (d *deployment) prepare(c config.Config, raw []byte) error {
	d.desired = c.Subscription
	d.subUnit.after = d.subUnit.before
	if d.desired.Enabled {
		if d.online == nil {
			return errors.New("未配置订阅服务管理器")
		}
		d.subUnit.after = assets.ManagedSubscription()
		token := d.previous.Subscription.Token
		if d.desired.Token == "" {
			if token == "" {
				token = config.NewToken()
			}
			var err error
			raw, err = config.WithToken(raw, token)
			if err != nil {
				return err
			}
			d.desired.Token = token
			checked, err := config.ParseSource(raw)
			if err != nil || checked.Subscription != d.desired {
				return errors.New("生成的订阅配置未通过校验")
			}
		} else if token != "" && token != d.desired.Token {
			return errors.New("已有订阅 Token 与输入不同，请留空以沿用当前 Token")
		}
		if err := d.desired.Validate(); err != nil {
			return err
		}
	}
	data, err := config.Generate(c, d.run.before)
	if err != nil {
		return err
	}
	d.run.after = append(data, '\n')
	d.source.after = raw
	d.unit.after = []byte(systemd.Template)
	return nil
}

func (d deployment) unchanged(s service) error {
	for _, f := range d.files() {
		info, err := os.Lstat(f.path)
		if os.IsNotExist(err) && f.before == nil {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || f.before == nil {
			return fmt.Errorf("部署文件已变更：%s", f.path)
		}
		data, err := os.ReadFile(f.path)
		if err != nil || !bytes.Equal(data, f.before) {
			return fmt.Errorf("部署文件已变更：%s", f.path)
		}
	}
	state, err := s.Inspect(d.unit.before != nil)
	if err != nil {
		return err
	}
	if state != d.state {
		return errors.New("服务状态已变化，请重新执行部署")
	}
	if d.online != nil {
		state, err = d.online.Inspect(d.subUnit.before != nil)
		if err != nil {
			return err
		}
		if state != d.subState {
			return errors.New("订阅服务状态已变化，请重新部署")
		}
	}
	return nil
}

func (d *deployment) apply(s service) (err error) {
	candidate, err := d.run.stage(d.run.after)
	if err != nil {
		return err
	}
	defer os.Remove(candidate)
	if err = s.Check(candidate); err != nil {
		return fmt.Errorf("候选配置校验失败，未替换运行文件：%w", err)
	}
	if err = d.unchanged(s); err != nil {
		return err
	}
	reload := d.unit.before == nil || !bytes.Equal(d.subUnit.before, d.subUnit.after)
	changed := !bytes.Equal(d.run.before, d.run.after)
	var written []fileChange
	var reloaded, enabled, started bool
	var subStopped, subDisabled, subEnabled, subStarted bool
	defer func() {
		if err == nil {
			return
		}
		// 先取消可能的自动重启，再恢复旧文件和原有服务状态。
		var rollback []error
		if subStarted {
			rollback = append(rollback, d.online.Action("stop"))
		}
		if subEnabled {
			rollback = append(rollback, d.online.Action("disable"))
		}
		if started {
			rollback = append(rollback, s.Action("stop"))
		}
		if enabled {
			rollback = append(rollback, s.Action("disable"))
		}
		for i := len(written) - 1; i >= 0; i-- {
			rollback = append(rollback, written[i].restore())
		}
		if reloaded {
			rollback = append(rollback, s.Action("daemon-reload"))
		}
		if started && d.state.Active {
			rollback = append(rollback, s.Action("start"))
		}
		if subDisabled {
			rollback = append(rollback, d.online.Action("enable"))
		}
		if subStopped {
			rollback = append(rollback, d.online.Action("start"))
		}
		if e := errors.Join(rollback...); e != nil {
			err = errors.Join(err, fmt.Errorf("恢复未完成，请检查服务：%w", e))
		}
	}()
	if d.subState.Active && (!d.desired.Enabled || d.previous.Subscription.Address() != d.desired.Address()) {
		subStopped = true
		if err = d.online.Action("stop"); err != nil {
			return err
		}
	}
	if d.subState.Enabled && !d.desired.Enabled {
		subDisabled = true
		if err = d.online.Action("disable"); err != nil {
			return err
		}
	}
	for _, f := range d.files() {
		if bytes.Equal(f.before, f.after) {
			continue
		}
		name := candidate
		if f.path != d.run.path {
			name, err = f.stage(f.after)
			if err != nil {
				return err
			}
			defer os.Remove(name)
		}
		if err = os.Rename(name, f.path); err != nil {
			return err
		}
		written = append(written, *f)
	}
	if reload {
		reloaded = true
		if err = s.Action("daemon-reload"); err != nil {
			return err
		}
	}
	if !d.state.Enabled {
		enabled = true
		if err = s.Action("enable"); err != nil {
			return err
		}
	}
	if !d.state.Active || changed {
		op := "start"
		if d.state.Active {
			op = "restart"
		}
		started = true
		if err = s.Action(op); err != nil {
			return err
		}
	}
	state, err := s.Inspect(true)
	if err != nil {
		return err
	}
	if !state.Active || !state.Enabled {
		return errors.New("服务未处于运行并启用状态")
	}
	if d.desired.Enabled {
		if !d.subState.Enabled {
			subEnabled = true
			if err = d.online.Action("enable"); err != nil {
				return fmt.Errorf("启用订阅服务：%w", err)
			}
		}
		if !d.subState.Active || subStopped {
			subStarted = true
			if err = d.online.Action("start"); err != nil {
				return fmt.Errorf("启动订阅服务：%w", err)
			}
		}
	}
	if d.subUnit.after != nil {
		actual, e := d.online.Inspect(true)
		if e != nil {
			return e
		}
		if actual.Active != d.desired.Enabled || actual.Enabled != d.desired.Enabled {
			return errors.New("订阅服务状态未达到预期")
		}
	}
	if d.desired.Enabled {
		return checkSubscription(d.desired)
	}
	return nil
}
