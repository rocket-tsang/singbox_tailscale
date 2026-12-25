package subscription

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sbts/internal/config"
	"testing"
)

func TestOnline(t *testing.T) {
	dir := t.TempDir()
	file, source := filepath.Join(dir, "config.yaml"), filepath.Join(dir, "sing-box.json")
	data, e := os.ReadFile("../../configs/example.yaml")
	if e != nil {
		t.Fatal(e)
	}
	write := func(p string, b []byte) {
		t.Helper()
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(file, data)
	if _, e = Settings(file); e == nil {
		t.Fatal("enabled by default")
	}
	data = append(data, []byte("\nsubscription:\n  enabled: true\n  server: entry.example.org\n")...)
	write(file, data)
	c, e := config.Load(file)
	if e != nil {
		t.Fatal(e)
	}
	generate := func() {
		raw, e := config.Generate(c, nil)
		if e != nil {
			t.Fatal(e)
		}
		write(source, raw)
	}
	generate()
	h, e := Handler(file, source)
	if e != nil {
		t.Fatal(e)
	}
	token := func() string {
		s, e := Settings(file)
		if e != nil || len(s.Token) != 43 {
			t.Fatal("token")
		}
		return "/sub/" + s.Token
	}
	get := func(url, ua string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", ua)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" || bytes.Contains(w.Body.Bytes(), []byte(c.Tailscale.Auth)) {
			t.Fatal("response", w.Code)
		}
		return w.Body.Bytes()
	}
	path := token()
	get("/sub/wrong/mihomo", "", 404)
	get(path+"/sing-box.json", "", 404)
	for kind, ua := range map[string]string{"mihomo": "Clash Verge", "singbox": "sing-box", "base64": "custom"} {
		a := get(path+"/"+kind, "", 200)
		if len(a) == 0 || !bytes.Equal(a, get(path, ua, 200)) {
			t.Fatal(kind)
		}
	}
	delete(c.Protocols, "vmess_ws")
	generate()
	if bytes.Contains(get(path+"/singbox", "", 200), []byte("vmess")) {
		t.Fatal("stale")
	}
	if e = config.SetToken(file); e != nil {
		t.Fatal(e)
	}
	get(path, "", 404)
	get(token(), "", 200)
	write(source, []byte("{}"))
	get(token(), "", 503)
	write(file, bytes.Replace(data, []byte("server: entry.example.org"), []byte("listen: 0.0.0.0\n  server: entry.example.org"), 1))
	if _, e = Settings(file); e == nil {
		t.Fatal("public listen")
	}
}
