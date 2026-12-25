package deploy

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"sbts/internal/config"
	"sbts/internal/systemd"
)

type fakeService struct {
	state systemd.State
	fail  string
	ops   []string
}

func (f *fakeService) Inspect(bool) (systemd.State, error) { return f.state, nil }
func (f *fakeService) Check(path string) error {
	if f.fail == "check" {
		return errors.New("bad candidate")
	}
	if bin := os.Getenv("SBTS_TEST_CORE"); bin != "" {
		return exec.Command(bin, "check", "-c", path).Run()
	}
	return nil
}
func (f *fakeService) Action(op string) error {
	f.ops = append(f.ops, op)
	if f.fail == op {
		return errors.New(op)
	}
	switch op {
	case "start", "restart":
		f.state.Active = true
	case "stop":
		f.state.Active = false
	case "enable":
		f.state.Enabled = true
	case "disable":
		f.state.Enabled = false
	}
	return nil
}
func testDeployment(dir string) deployment {
	return deployment{
		source: fileChange{path: filepath.Join(dir, "config.yaml"), mode: 0600},
		run:    fileChange{path: filepath.Join(dir, "sing-box.json"), mode: 0600},
		unit:   fileChange{path: filepath.Join(dir, systemd.Unit), mode: 0644},
	}
}
func prepareTest(t *testing.T, dir string, f *fakeService, change bool) deployment {
	t.Helper()
	d := testDeployment(dir)
	if err := d.load(f); err != nil {
		t.Fatal(err)
	}
	c, raw, err := config.LoadSource("../../configs/example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if change {
		raw = bytes.Replace(raw, []byte("33447"), []byte("33448"), 1)
		p := c.Protocols["vless_reality"]
		p.Port = 33448
		c.Protocols["vless_reality"] = p
	}
	if err = d.prepare(c, raw); err != nil {
		t.Fatal(err)
	}
	return d
}
func TestApply(t *testing.T) {
	dir := t.TempDir()
	f := new(fakeService)
	first := prepareTest(t, dir, f, false)
	if err := first.apply(f); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.ops, ",") != "daemon-reload,enable,start" {
		t.Fatal(f.ops)
	}
	f.ops = nil
	same := prepareTest(t, dir, f, false)
	if !bytes.Equal(first.run.after, same.run.after) {
		t.Fatal("凭据或证书意外变化")
	}
	if err := same.apply(f); err != nil || len(f.ops) != 0 {
		t.Fatal(err, f.ops)
	}
	changed := prepareTest(t, dir, f, true)
	f.fail = "restart"
	if changed.apply(f) == nil || strings.Join(f.ops, ",") != "restart,stop,start" {
		t.Fatal(f.ops)
	}
	for _, file := range []fileChange{first.run, first.source, first.unit} {
		data, err := os.ReadFile(file.path)
		if err != nil || !bytes.Equal(data, file.after) {
			t.Fatal("未恢复", file.path, err)
		}
	}
	f.ops = nil
	f.fail = ""
	if err := changed.apply(f); err != nil || strings.Join(f.ops, ",") != "restart" {
		t.Fatal(err, f.ops)
	}
}
func TestInstallFailures(t *testing.T) {
	for _, op := range []string{"check", "daemon-reload", "enable", "start"} {
		t.Run(op, func(t *testing.T) {
			dir := t.TempDir()
			f := &fakeService{fail: op}
			d := prepareTest(t, dir, f, false)
			if d.apply(f) == nil {
				t.Fatal("expected error")
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 || f.state.Active || f.state.Enabled {
				t.Fatal(files, err, f.state)
			}
		})
	}
}
func TestConflict(t *testing.T) {
	dir := t.TempDir()
	f := new(fakeService)
	d := prepareTest(t, dir, f, false)
	if err := os.WriteFile(d.unit.path, []byte("foreign"), 0644); err != nil {
		t.Fatal(err)
	}
	if d.apply(f) == nil || len(f.ops) != 0 {
		t.Fatal("覆盖并发更改")
	}
	other := testDeployment(dir)
	if other.load(f) == nil {
		t.Fatal("接管外部服务")
	}
}
