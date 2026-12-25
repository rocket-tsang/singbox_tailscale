package subscription

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"go.yaml.in/yaml/v3"
	"image/png"
	"os"
	"path/filepath"
	"sbts/internal/config"
	"testing"
)

func TestBundle(t *testing.T) {
	c, e := config.Load("../../configs/example.yaml")
	if e != nil {
		t.Fatal(e)
	}
	source, e := config.Generate(c, nil)
	if e != nil {
		t.Fatal(e)
	}
	var old config.Previous
	if json.Unmarshal(source, &old) != nil {
		t.Fatal("source")
	}
	nodes, e := Parse(source, "2001:db8::1", "测试")
	if e != nil || len(nodes) != 5 {
		t.Fatal(e)
	}
	for _, bad := range []string{"", "https://example.org", "::", "host:443"} {
		if _, e = Parse(source, bad, ""); e == nil {
			t.Fatal("invalid server")
		}
	}
	dir := filepath.Join(t.TempDir(), "bundle")
	if e = Export(dir, nodes); e != nil {
		t.Fatal(e)
	}
	if Export(dir, nodes) == nil {
		t.Fatal("overwrite")
	}
	read := func(name string) []byte {
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		for _, secret := range []string{c.Tailscale.Auth, old.Inbounds[0].TLS.Reality.Private, "PRIVATE KEY"} {
			if bytes.Contains(data, []byte(secret)) {
				t.Fatal("leak", name)
			}
		}
		return data
	}
	var buf bytes.Buffer
	if Print(&buf, nodes, false) != nil || !bytes.Equal(read("nodes.txt"), buf.Bytes()) {
		t.Fatal("links")
	}
	b, e := base64.StdEncoding.DecodeString(string(read("base64.txt")))
	if e != nil || !bytes.Equal(b, bytes.TrimSpace(buf.Bytes())) {
		t.Fatal("base64")
	}
	var m struct{ Proxies []obj }
	if yaml.Unmarshal(read("mihomo.yaml"), &m) != nil || len(m.Proxies) != 5 {
		t.Fatal("yaml")
	}
	if !json.Valid(read("sing-box.json")) {
		t.Fatal("json")
	}
	for _, n := range nodes {
		if _, e = png.DecodeConfig(bytes.NewReader(read("qrcode/" + n.box["type"].(string) + ".png"))); e != nil {
			t.Fatal(e)
		}
	}
	if Print(&buf, nodes, true) != nil {
		t.Fatal("qr")
	}
}
