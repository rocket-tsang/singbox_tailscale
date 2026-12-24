package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWeb(t *testing.T) {
	c, e := Load("../../configs/example.yaml")
	if e != nil {
		t.Fatal(e)
	}
	data, e := Generate(c, nil)
	if e != nil {
		t.Fatal(e)
	}
	again, e := Generate(c, data)
	if e != nil || !bytes.Equal(data, again) {
		t.Fatal("credentials changed", e)
	}
	var out struct {
		Log       M
		Inbounds  []M
		Outbounds []M
		Endpoints []M
		Route     struct {
			Final string
			Rules []struct {
				Inbound  []string
				Outbound string
			}
		}
	}
	if json.Unmarshal(data, &out) != nil || len(out.Inbounds) != 5 || len(out.Outbounds) != 1 || len(out.Endpoints) != 1 || out.Outbounds[0]["bind_interface"] != c.Tailscale.Interface || out.Route.Final != Out || len(out.Route.Rules[0].Inbound) != 5 || out.Route.Rules[0].Outbound != Out {
		t.Fatal("routing")
	}
	if out.Log["disabled"] != false || out.Log["level"] != "info" || out.Log["timestamp"] != true {
		t.Fatal("unexpected log defaults")
	}
	if _, e = Generate(c, []byte("{}")); e == nil {
		t.Fatal("foreign output")
	}
	for _, k := range Names {
		one := c
		one.Protocols = map[string]Protocol{k: c.Protocols[k]}
		b, e := Generate(one, nil)
		if e != nil || bytes.Count(b, []byte("sbts-")) != 2 {
			t.Fatal(k, e)
		}
	}
}
func TestInvalid(t *testing.T) {
	data, _ := os.ReadFile("../../configs/example.yaml")
	file := filepath.Join(t.TempDir(), "input.yaml")
	for _, pair := range [][2]string{{"33447", "2082"}, {"schema_version", "unknown"}, {"tskey-auth-test-only", "''"}, {"100.64.0.1", "''"}, {"1280", "100"}} {
		if e := os.WriteFile(file, bytes.ReplaceAll(data, []byte(pair[0]), []byte(pair[1])), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := Load(file); e == nil {
			t.Fatal(pair[0])
		}
	}
}
