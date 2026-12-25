package systemd

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	assets "sbts/deploy"
)

func TestUnitSyntax(t *testing.T) {
	tool, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("systemd-analyze unavailable")
	}
	dir := t.TempDir()
	// 只验证临时单元语法，不注册单元，不调用真实代理或 Tailscale。
	for name, text := range map[string]string{Unit: Template, SubscriptionUnit: string(assets.ManagedSubscription())} {
		path := filepath.Join(dir, name)
		text = strings.NewReplacer(Binary, "/bin/true", "/usr/local/bin/sbts", "/bin/true").Replace(text)
		if err = os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(tool, "verify", path).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, out)
		}
	}
}

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"systemctl", "journalctl"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$CALLS"
if [ "$1" = show ]; then
 echo LoadState=not-found
 echo ActiveState=inactive
 exit 4
fi
`), 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "calls")
	t.Setenv("CALLS", path)
	t.Setenv("PATH", dir)
	m := Manager{Ctx: context.Background()}
	if _, err := m.Inspect(false); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for _, op := range []string{"stop", "enable", "disable", "logs"} {
		if err := m.Command(&out, op, true, 25); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "stop "+Unit+"\nenable "+Unit+"\ndisable "+Unit+"\n--no-pager -u "+Unit+" -n 25 -f") {
		t.Fatal(string(data), err)
	}
	m.Subscription = true
	if err = m.Action("enable"); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil || !strings.HasSuffix(string(data), "enable "+SubscriptionUnit+"\n") {
		t.Fatal("wrong subscription unit")
	}
}
