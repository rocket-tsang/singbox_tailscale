package deploy

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	assets "sbts/deploy"
	"sbts/internal/systemd"
	"strings"
	"testing"
)

func TestUninstallRetain(t *testing.T) {
	dir := t.TempDir()
	s := new(fakeService)
	first := prepareTest(t, dir, s, false)
	if e := first.apply(s); e != nil {
		t.Fatal(e)
	}
	sub := &fakeService{state: systemd.State{Active: true, Enabled: true}, fail: "stop"}
	d := testDeployment(dir)
	d.online = sub
	d.subUnit = fileChange{path: filepath.Join(dir, systemd.SubscriptionUnit), mode: 0644}
	if e := os.WriteFile(d.subUnit.path, assets.ManagedSubscription(), 0644); e != nil {
		t.Fatal(e)
	}
	if e := d.load(s); e != nil {
		t.Fatal(e)
	}
	if _, e := d.statePath(); e != nil {
		t.Fatal(e)
	}
	if e := d.detach(s); e == nil || !s.state.Active {
		t.Fatal("stop failure")
	}
	sub.fail = ""
	if e := d.detach(s); e != nil {
		t.Fatal(e)
	}
	if !d.retained() || s.state.Active || s.state.Enabled || sub.state.Active || sub.state.Enabled {
		t.Fatal("unexpected state")
	}
	for _, p := range []string{d.unit.path, d.subUnit.path} {
		if _, e := os.Stat(p); !os.IsNotExist(e) {
			t.Fatal(p)
		}
	}
	next := prepareTest(t, dir, s, false)
	if !bytes.Equal(next.run.after, first.run.after) {
		t.Fatal("credentials changed")
	}
	d.previous.Tailscale.State = "/var/lib/other"
	if _, e := d.statePath(); e == nil {
		t.Fatal("state mismatch")
	}
	if e := os.WriteFile(d.run.path, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	check := testDeployment(dir)
	if check.load(s) == nil {
		t.Fatal("accepted changed config")
	}
}

func TestUninstallConfirmation(t *testing.T) {
	for _, tc := range []struct {
		input     string
		purge, ok bool
	}{{"", false, false}, {"yes", true, false}, {"uninstall\n", true, false}, {"purge\n", true, true}, {"uninstall\n", false, true}} {
		if (confirmRemoval(strings.NewReader(tc.input), io.Discard, tc.purge) == nil) != tc.ok {
			t.Fatal(tc)
		}
	}
}
