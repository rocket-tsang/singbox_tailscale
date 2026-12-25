package main

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"sbts/internal/config"
)

func TestShortcuts(t *testing.T) {
	c, err := config.Load("../../configs/example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.json")
	generate := func() {
		data, err := config.Generate(c, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	generate()
	run := func(wantErr bool, args ...string) string {
		root := &cobra.Command{Use: "sbts", SilenceUsage: true, SilenceErrors: true}
		root.PersistentFlags().StringP("config", "c", "", "")
		registerSubscriptions(root)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(append(args, "-c", path, "--server", "entry.example.org"))
		if err := root.Execute(); (err != nil) != wantErr {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	all := run(false, "node")
	if all != run(false, "nodes") || strings.Count(all, "://") != 5 {
		t.Fatal("links differ")
	}
	for i, p := range protocols {
		link := run(false, "node", strconv.Itoa(i+1))
		if !strings.HasPrefix(link, p+"://") || !strings.Contains(all, link) {
			t.Fatal(p)
		}
		qr := run(false, "qr", strings.ToUpper(p))
		if !strings.HasPrefix(qr, link) || strings.Count(qr, "://") != 1 || strings.Count(qr, "\n") < 10 {
			t.Fatal(p)
		}
	}
	if strings.Count(run(false, "qr"), "://") != 5 {
		t.Fatal("qr")
	}
	c.Protocols = map[string]config.Protocol{"tuic": c.Protocols["tuic"]}
	generate()
	if !strings.HasPrefix(run(false, "node", "4"), "tuic://") {
		t.Fatal("number changed")
	}
	for _, bad := range []string{"1", "0", "6", "missing"} {
		if run(true, "node", bad) != "" {
			t.Fatal("unexpected output")
		}
	}
}

func TestEntryPrompt(t *testing.T) {
	var addrs []net.Addr
	for _, s := range []string{"10.0.0.1/8", "100.64.0.2/32", "192.0.2.3/32"} {
		_, a, _ := net.ParseCIDR(s)
		addrs = append(addrs, a)
	}
	host := suggestAddress(addrs)
	if host != "192.0.2.3" || suggestAddress(append(addrs, addrs[2])) != "" {
		t.Fatal(host)
	}
	var out bytes.Buffer
	for input, want := range map[string]string{"\n": host, "-\n": "", "bad:443\nexample.org\n": "example.org"} {
		if got, err := askServer(strings.NewReader(input), &out, host); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	out.Reset()
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	if err := afterInstall(cmd, ""); err != nil || out.Len() != 0 {
		t.Fatal("noninteractive", err)
	}
}
