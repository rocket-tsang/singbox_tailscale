package systemd

import (
	"strings"
	"testing"
)

func TestParseState(t *testing.T) {
	absent := "LoadState=not-found\nActiveState=inactive"
	if _, err := parseState(absent, false); err != nil {
		t.Fatal(err)
	}
	data := "LoadState=loaded\nFragmentPath=" + UnitPath + "\nActiveState=active\nUnitFileState=enabled"
	if s, err := parseState(data, true); err != nil || !s.Enabled || !s.Active {
		t.Fatal(s, err)
	}
	for _, bad := range []string{absent, data + "\nDropInPaths=/etc/override.conf", strings.ReplaceAll(data, "active", "activating"), strings.ReplaceAll(data, UnitPath, "/other")} {
		if _, err := parseState(bad, true); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := parseState(data, false); err == nil {
		t.Fatal("unexpected takeover")
	}
}
