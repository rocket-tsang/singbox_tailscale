package deploy

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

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
	previous          config.Config
	state             systemd.State
}

func (d *deployment) load(s service) error {
	for _, f := range []*fileChange{&d.source, &d.run, &d.unit} {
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
	if installed != (d.run.before != nil) || installed != (d.source.before != nil) || (installed && !bytes.Equal(d.unit.before, []byte(systemd.Template))) {
		return errors.New("发现不完整或非 SBTS 管理的部署，拒绝覆盖")
	}
	if installed {
		prev, err := config.Load(d.source.path)
		if err != nil {
			return err
		}
		d.previous = prev
	}
	state, err := s.Inspect(installed)
	d.state = state
	return err
}

func (d *deployment) prepare(c config.Config, raw []byte) error {
	if token := d.previous.Subscription.Token; token != "" && token != c.Subscription.Token {
		return errors.New("已有订阅 Token 与输入不同，请使用当前配置，避免覆盖已轮换的 Token")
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
	for _, f := range []fileChange{d.source, d.run, d.unit} {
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
	first := d.unit.before == nil
	changed := !bytes.Equal(d.run.before, d.run.after)
	var written []fileChange
	var reloaded, enabled, started bool
	defer func() {
		if err == nil {
			return
		}
		// 先取消可能的自动重启，再恢复旧文件和原有服务状态。
		var rollback []error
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
		if e := errors.Join(rollback...); e != nil {
			err = errors.Join(err, fmt.Errorf("恢复未完成，请检查服务：%w", e))
		}
	}()
	for _, f := range []fileChange{d.source, d.run, d.unit} {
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
		written = append(written, f)
	}
	if first {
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
	return nil
}
