package systemd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
}
