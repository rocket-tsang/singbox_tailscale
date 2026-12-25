package subscription

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"sbts/internal/config"
	"strings"
)

func Settings(file string) (config.Subscription, error) {
	c, e := config.Load(file)
	if e != nil {
		return config.Subscription{}, e
	}
	if !c.Subscription.Enabled {
		return config.Subscription{}, errors.New("请先启用 subscription.enabled")
	}
	return c.Subscription, nil
}
func bundle(s config.Subscription, source string) (map[string][]byte, error) {
	raw, e := os.ReadFile(source)
	if e != nil {
		return nil, e
	}
	nodes, e := Parse(raw, s.Server, s.Name)
	if e != nil {
		return nil, e
	}
	return render(nodes)
}
func Handler(file, source string) (http.Handler, error) {
	s, e := Settings(file)
	if e != nil {
		return nil, e
	}
	if _, e = bundle(s, source); e != nil {
		return nil, e
	}
	if s.Token == "" {
		if e = config.SetToken(file); e != nil {
			return nil, e
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		parts := strings.Split(r.URL.Path, "/")
		if (len(parts) != 3 && len(parts) != 4) || parts[1] != "sub" || r.Method != "GET" && r.Method != "HEAD" {
			http.NotFound(w, r)
			return
		}
		current, e := Settings(file)
		if e != nil || current.Address() != s.Address() || current.Token == "" || subtle.ConstantTimeCompare([]byte(current.Token), []byte(parts[2])) != 1 {
			http.NotFound(w, r)
			return
		}
		kind := "base64"
		if len(parts) == 4 {
			kind = parts[3]
		} else {
			ua := strings.ToLower(r.UserAgent())
			switch {
			case strings.Contains(ua, "mihomo") || strings.Contains(ua, "clash"):
				kind = "mihomo"
			case strings.Contains(ua, "sing-box") || strings.Contains(ua, "singbox"):
				kind = "singbox"
			}
		}
		name, mime := "", ""
		switch kind {
		case "base64":
			name, mime = "base64.txt", "text/plain; charset=utf-8"
		case "mihomo":
			name, mime = "mihomo.yaml", "application/yaml"
		case "singbox":
			name, mime = "sing-box.json", "application/json"
		default:
			http.NotFound(w, r)
			return
		}
		files, e := bundle(current, source)
		if e != nil {
			http.Error(w, "subscription unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", mime)
		if r.Method == "GET" {
			w.Write(files[name])
		}
	}), nil
}
