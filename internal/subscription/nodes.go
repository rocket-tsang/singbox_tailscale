package subscription

import (
	"crypto/ecdh"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type obj = map[string]any
type inbound struct {
	Type, Tag string
	Port      int `json:"listen_port"`
	Users     []struct{ UUID, Password, Flow string }
	Transport struct{ Type, Path string }
	TLS       struct {
		Enabled     bool
		SNI         string `json:"server_name"`
		Certificate string
		Reality     struct {
			Enabled bool
			Private string   `json:"private_key"`
			IDs     []string `json:"short_id"`
		}
	}
}
type Node struct {
	Name, Link  string
	box, mihomo obj
}

var invalid = errors.New("需要 SBTS 生成的单用户服务端配置，请检查协议、认证和证书")

func ValidateServer(server string) error {
	if ip, e := netip.ParseAddr(server); e == nil {
		if ip.IsUnspecified() || ip.Zone() != "" {
			return errors.New("入口 IP 无效")
		}
	} else {
		if len(server) > 253 {
			return errors.New("入口域名过长")
		}
		for _, label := range strings.Split(server, ".") {
			if !regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$").MatchString(label) {
				return errors.New("请用 --server 指定入口 IP 或域名，不含协议和端口")
			}
		}
	}
	return nil
}

func Parse(data []byte, server, prefix string) ([]Node, error) {
	if err := ValidateServer(server); err != nil {
		return nil, err
	}
	if strings.ContainsAny(prefix, "\r\n\x1b") {
		return nil, errors.New("节点名称不能包含控制符")
	}
	var cfg struct{ Inbounds []inbound }
	if json.Unmarshal(data, &cfg) != nil || len(cfg.Inbounds) == 0 {
		return nil, invalid
	}
	var nodes []Node
	for _, in := range cfg.Inbounds {
		if len(in.Users) != 1 || in.Port < 1 || in.Port > 65535 {
			return nil, invalid
		}
		title := map[string]string{"vless": "VLESS Reality", "vmess": "VMess WS", "hysteria2": "Hysteria2", "tuic": "TUIC", "anytls": "AnyTLS"}[in.Type]
		if title == "" {
			return nil, invalid
		}
		name := strings.TrimSpace(prefix + " " + title)
		for _, n := range nodes {
			if n.Name == name {
				return nil, invalid
			}
		}
		n, e := in.build(server, name)
		if e != nil {
			return nil, e
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (i inbound) build(server, name string) (Node, error) {
	var zero Node
	u := i.Users[0]
	b := obj{"type": i.Type, "tag": name, "server": server, "server_port": i.Port}
	m := obj{"type": i.Type, "name": name, "server": server, "port": i.Port, "udp": true}
	link := url.URL{Scheme: i.Type, Host: net.JoinHostPort(server, strconv.Itoa(i.Port)), Fragment: name}
	q := url.Values{}
	if i.Type == "vless" || i.Type == "vmess" || i.Type == "tuic" {
		if u.UUID == "" {
			return zero, invalid
		}
		b["uuid"] = u.UUID
		m["uuid"] = u.UUID
	}
	switch i.Type {
	case "vmess":
		if i.Transport.Type != "ws" || i.TLS.Enabled {
			return zero, invalid
		}
		b["security"] = "auto"
		b["transport"] = obj{"type": "ws", "path": i.Transport.Path}
		m["alterId"] = 0
		m["cipher"] = "auto"
		m["network"] = "ws"
		m["ws-opts"] = obj{"path": i.Transport.Path}
		raw, _ := json.Marshal(obj{"v": "2", "ps": name, "add": server, "port": strconv.Itoa(i.Port), "id": u.UUID, "aid": "0", "scy": "auto", "net": "ws", "type": "none", "host": "", "path": i.Transport.Path, "tls": ""})
		return Node{name, "vmess://" + base64.StdEncoding.EncodeToString(raw), b, m}, nil
	case "vless":
		r := i.TLS.Reality
		raw, e := base64.RawURLEncoding.DecodeString(r.Private)
		if e != nil || !r.Enabled || !i.TLS.Enabled || len(r.IDs) == 0 || i.TLS.SNI == "" {
			return zero, invalid
		}
		key, e := ecdh.X25519().NewPrivateKey(raw)
		if e != nil {
			return zero, invalid
		}
		pub := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
		sid := r.IDs[0]
		b["flow"] = u.Flow
		b["tls"] = obj{"enabled": true, "server_name": i.TLS.SNI, "utls": obj{"enabled": true, "fingerprint": "chrome"}, "reality": obj{"enabled": true, "public_key": pub, "short_id": sid}}
		m["tls"] = true
		m["servername"] = i.TLS.SNI
		m["flow"] = u.Flow
		m["client-fingerprint"] = "chrome"
		m["reality-opts"] = obj{"public-key": pub, "short-id": sid}
		link.User = url.User(u.UUID)
		q = url.Values{"encryption": {"none"}, "flow": {u.Flow}, "type": {"tcp"}, "security": {"reality"}, "sni": {i.TLS.SNI}, "fp": {"chrome"}, "pbk": {pub}, "sid": {sid}}
	default:
		block, _ := pem.Decode([]byte(i.TLS.Certificate))
		if u.Password == "" || !i.TLS.Enabled || block == nil || block.Type != "CERTIFICATE" {
			return zero, invalid
		}
		cert, e := x509.ParseCertificate(block.Bytes)
		if e != nil {
			return zero, invalid
		}
		sni := i.TLS.SNI
		if sni == "" && len(cert.DNSNames) > 0 {
			sni = cert.DNSNames[0]
		}
		if sni == "" && len(cert.IPAddresses) > 0 {
			sni = cert.IPAddresses[0].String()
		}
		if cert.VerifyHostname(sni) != nil {
			return zero, invalid
		}
		pin := fmt.Sprintf("%x", sha256.Sum256(cert.Raw))
		tls := obj{"enabled": true, "server_name": sni, "certificate": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))}
		b["tls"] = tls
		b["password"] = u.Password
		m["password"] = u.Password
		m["sni"] = sni
		m["fingerprint"] = pin
		link.User = url.User(u.Password)
		q.Set("sni", sni)
		if i.Type != "anytls" {
			tls["alpn"] = []string{"h3"}
			m["alpn"] = []string{"h3"}
			q.Set("alpn", "h3")
		}
		switch i.Type {
		case "tuic":
			link.User = url.UserPassword(u.UUID, u.Password)
			b["congestion_control"] = "bbr"
			m["congestion-controller"] = "bbr"
			q.Set("congestion_control", "bbr")
		case "hysteria2":
			q.Set("pinSHA256", pin)
		case "anytls":
			q.Set("security", "tls")
		}
	}
	link.RawQuery = q.Encode()
	return Node{name, link.String(), b, m}, nil
}

func (n Node) Protocol() string { return n.box["type"].(string) }
func (n Node) Port() int        { return n.box["server_port"].(int) }
