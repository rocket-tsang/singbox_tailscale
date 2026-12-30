package subscription

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/skip2/go-qrcode"
	"go.yaml.in/yaml/v3"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Print(w io.Writer, nodes []Node, qr bool) error {
	for _, n := range nodes {
		if _, e := fmt.Fprintln(w, n.Link); e != nil {
			return e
		}
		if qr {
			code, e := qrcode.New(n.Link, qrcode.Medium)
			if e != nil {
				return e
			}
			if _, e = fmt.Fprintln(w, code.ToSmallString(false)); e != nil {
				return e
			}
		}
	}
	return nil
}

// Publish only a complete bundle, never merge with an old subscription.
func Export(dir string, nodes []Node) error {
	dir = filepath.Clean(dir)
	if _, e := os.Lstat(dir); !os.IsNotExist(e) {
		return fmt.Errorf("请指定尚不存在的输出目录：%s", dir)
	}
	parent := filepath.Dir(dir)
	if e := os.MkdirAll(parent, 0700); e != nil {
		return e
	}
	tmp, e := os.MkdirTemp(parent, ".sbts-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if e = os.Mkdir(filepath.Join(tmp, "qrcode"), 0700); e != nil {
		return e
	}
	write := func(name string, data []byte) error { return os.WriteFile(filepath.Join(tmp, name), data, 0600) }
	for _, n := range nodes {
		id := n.box["type"].(string)
		png, e := qrcode.Encode(n.Link, qrcode.Medium, 768)
		if e != nil {
			return e
		}
		if e = write("qrcode/"+id+".png", png); e != nil {
			return e
		}
		if t, ok := n.box["tls"].(obj); ok {
			if cert, ok := t["certificate"].(string); ok {
				if e = write(id+".crt", []byte(cert)); e != nil {
					return e
				}
			}
		}
	}
	files, e := render(nodes)
	if e != nil {
		return e
	}
	for file, data := range files {
		if e = write(file, data); e != nil {
			return e
		}
	}
	return os.Rename(tmp, dir)
}

func render(nodes []Node) (map[string][]byte, error) {
	var names, links []string
	var proxies, boxes []obj
	for _, n := range nodes {
		names = append(names, n.Name)
		links = append(links, n.Link)
		proxies = append(proxies, n.mihomo)
		boxes = append(boxes, n.box)
	}
	list := strings.Join(links, "\n")
	boxes = append([]obj{{"type": "selector", "tag": "SBTS", "outbounds": names}}, boxes...)
	box, e := json.MarshalIndent(obj{"inbounds": []obj{{"type": "mixed", "listen": "127.0.0.1", "listen_port": 7890}}, "outbounds": boxes, "route": obj{"final": "SBTS"}}, "", "  ")
	if e != nil {
		return nil, e
	}
	const probeURL = "https://www.gstatic.com/generate_204"
	clash, e := yaml.Marshal(obj{
		"mixed-port": 7890, "allow-lan": false, "mode": "rule", "proxies": proxies,
		"proxy-groups": []obj{
			{"type": "select", "name": "SBTS", "proxies": append(names, "自动选择", "负载均衡")},
			{"type": "url-test", "name": "自动选择", "proxies": names, "url": probeURL, "interval": 300, "tolerance": 50},
			{"type": "load-balance", "name": "负载均衡", "proxies": names, "url": probeURL, "interval": 300, "strategy": "consistent-hashing"},
		},
		"rules": []string{"MATCH,SBTS"},
	})
	if e != nil {
		return nil, e
	}
	return map[string][]byte{"nodes.txt": []byte(list + "\n"), "base64.txt": []byte(base64.StdEncoding.EncodeToString([]byte(list))), "mihomo.yaml": clash, "sing-box.json": box}, nil
}
