package deploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"sbts/internal/core"
	"sbts/internal/systemd"
)

const cliPath = "/usr/local/bin/sbts"

func ownedFile(p string) (bool, error) {
	i, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if !i.Mode().IsRegular() || i.Mode().Perm()&0022 != 0 || i.Sys().(*syscall.Stat_t).Uid != 0 {
		return false, fmt.Errorf("文件归属或权限异常：%q", p)
	}
	return true, nil
}

func stateFiles(p string) ([]string, error) {
	if e := trustedDir(p, false); e != nil {
		return nil, e
	}
	i, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if i.Mode().Perm() != 0700 {
		return nil, fmt.Errorf("状态目录权限异常：%q", p)
	}
	entries, e := os.ReadDir(p)
	if e != nil {
		return nil, e
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		switch name {
		case "tailscaled.state", "tailscaled.log.conf", "tailscaled.log1.txt", "tailscaled.log2.txt":
		default:
			return nil, fmt.Errorf("状态目录含未识别项目 %q，拒绝清理", name)
		}
		file := filepath.Join(p, name)
		ok, e := ownedFile(file)
		if e != nil {
			return nil, e
		}
		if ok {
			files = append(files, file)
		}
	}
	return append(files, p), nil
}

func Uninstall(ctx context.Context, in io.Reader, out io.Writer, dry, purge bool) error {
	if os.Geteuid() != 0 {
		return errors.New("请使用 sudo 或 root 执行")
	}
	for _, dir := range []string{core.Directory, "/etc/sbts", "/etc/systemd/system", "/usr/local/bin"} {
		if err := trustedDir(dir, false); err != nil {
			return err
		}
	}
	lock, err := os.Open(core.Directory)
	if err == nil {
		defer lock.Close()
		if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			return fmt.Errorf("无法获取部署锁：%w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	mgr := systemd.Manager{Ctx: ctx}
	d := deployment{source: fileChange{path: systemd.Source, mode: 0600}, run: fileChange{path: systemd.Config, mode: 0600}, unit: fileChange{path: systemd.UnitPath, mode: 0644}, subUnit: fileChange{path: systemd.SubscriptionPath, mode: 0644}, online: systemd.Manager{Ctx: ctx, Subscription: true}}
	for _, f := range d.files() {
		if _, err = ownedFile(f.path); err != nil {
			return err
		}
	}
	receipt, err := ownedFile(d.receipt())
	if err != nil {
		return err
	}
	if err = d.load(mgr); err != nil {
		return err
	}
	if receipt && !d.retained() {
		return errors.New("卸载记录与配置不符")
	}
	var remove []string
	if dry {
		fmt.Fprintln(out, "卸载预演，不修改文件或服务")
	}
	for _, f := range []fileChange{d.subUnit, d.unit} {
		if f.before != nil {
			fmt.Fprintln(out, "停止、禁用并删除", f.path)
		}
	}
	if d.source.before != nil {
		if purge {
			p, e := d.statePath()
			if e != nil {
				return e
			}
			remove, e = stateFiles(p)
			if e != nil {
				return e
			}
			if host, e := SavedServer(); e == nil && host != "" {
				remove = append(remove, serverPath)
			}
			remove = append(remove, d.run.path, d.source.path, d.receipt())
		} else {
			fmt.Fprintf(out, "保留 %s、%s 和设备状态 %q\n", d.source.path, d.run.path, d.previous.Tailscale.State)
			if d.unit.before != nil {
				fmt.Fprintln(out, "记录配置摘要", d.receipt())
			}
		}
	}
	release, err := core.Resolve("", runtime.GOARCH)
	if err != nil {
		return err
	}
	found, err := release.Inspect(core.Directory)
	if err != nil {
		return err
	}
	if _, err = os.Readlink(systemd.Binary); err == nil {
		remove = append(remove, systemd.Binary)
	} else if !os.IsNotExist(err) {
		return err
	}
	if found {
		remove = append(remove, filepath.Join(core.Directory, core.Name))
	}
	if ok, e := ownedFile(cliPath); e != nil {
		return e
	} else if ok {
		self, e := os.Stat("/proc/self/exe")
		target, tErr := os.Stat(cliPath)
		if e == nil && tErr == nil && os.SameFile(self, target) {
			remove = append(remove, cliPath)
		} else {
			fmt.Fprintln(out, "保留其他 CLI", cliPath)
		}
	}
	if len(remove) == 0 && d.unit.before == nil {
		fmt.Fprintln(out, "没有需要卸载的项目")
		return nil
	}
	for _, p := range remove {
		fmt.Fprintf(out, "删除 %q\n", p)
	}
	if dry {
		return nil
	}
	if err = confirmRemoval(in, out, purge); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if foundNow, e := release.Inspect(core.Directory); e != nil || foundNow != found {
		return errors.New("内核已变化，请重新预览")
	}
	if len(remove) > 0 && remove[len(remove)-1] == cliPath {
		self, e := os.Stat("/proc/self/exe")
		target, tErr := os.Lstat(cliPath)
		if e != nil || tErr != nil || !os.SameFile(self, target) {
			return errors.New("CLI 已变化，请重新预览")
		}
	}
	if err = d.detach(mgr); err != nil {
		return err
	}
	for _, p := range remove {
		if err = os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	fmt.Fprintln(out, "卸载完成")
	return nil
}
