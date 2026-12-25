package deploy

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (d deployment) receipt() string {
	return filepath.Join(filepath.Dir(d.source.path), ".sbts-retained")
}
func (d deployment) digest() []byte {
	return []byte(fmt.Sprintf("%x %x\n", sha256.Sum256(d.source.before), sha256.Sum256(d.run.before)))
}
func (d deployment) retained() bool {
	info, e := os.Lstat(d.receipt())
	if e != nil || !info.Mode().IsRegular() || info.Size() != int64(len(d.digest())) {
		return false
	}
	b, e := os.ReadFile(d.receipt())
	return e == nil && bytes.Equal(b, d.digest())
}

func (d deployment) statePath() (string, error) {
	p := d.previous.Tailscale.State
	var run struct {
		Endpoints []struct {
			Type  string
			State string `json:"state_directory"`
		}
	}
	if path.Clean(p) != p || !strings.HasPrefix(p, "/var/lib/") || p == "/var/lib/sbts" || json.Unmarshal(d.run.before, &run) != nil || len(run.Endpoints) != 1 || run.Endpoints[0].Type != "tailscale" || run.Endpoints[0].State != p {
		return "", errors.New("状态目录异常或与运行配置不一致，拒绝清理")
	}
	return p, nil
}

func confirmRemoval(in io.Reader, out io.Writer, purge bool) error {
	word := "uninstall"
	if purge {
		word = "purge"
		fmt.Fprintln(out, "警告：配置、凭据和本地设备身份将永久删除。")
	}
	fmt.Fprintf(out, "输入 %s 确认卸载：", word)
	s := bufio.NewScanner(in)
	if !s.Scan() || strings.TrimSpace(s.Text()) != word {
		return errors.New("卸载已取消")
	}
	return nil
}

func (d deployment) detach(s service) error {
	if err := d.unchanged(s); err != nil {
		return err
	}
	if d.unit.before == nil {
		return nil
	}
	for _, u := range []struct {
		svc  service
		file fileChange
	}{{d.online, d.subUnit}, {s, d.unit}} {
		if u.file.before == nil {
			continue
		}
		for _, op := range []string{"stop", "disable"} {
			if err := u.svc.Action(op); err != nil {
				return err
			}
		}
	}
	// 在移除单元前记录配置，允许中断后继续清理或重新安装。
	if !d.retained() {
		f, err := os.OpenFile(d.receipt(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(d.digest())
		if err = errors.Join(err, f.Close()); err != nil {
			os.Remove(d.receipt())
			return err
		}
	}
	if d.subUnit.before != nil {
		if err := os.Remove(d.subUnit.path); err != nil {
			return err
		}
	}
	if err := os.Remove(d.unit.path); err != nil {
		return err
	}
	return s.Action("daemon-reload")
}
