package config

import (
	"cmp"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"
)

type M = map[string]any
type Previous struct {
	Inbounds []struct {
		Tag   string
		Users []struct{ UUID, Password string }
		TLS   struct {
			Certificate, Key string
			Reality          struct {
				Private string   `json:"private_key"`
				IDs     []string `json:"short_id"`
			}
		}
	}
}

func certificate(name, cert, key string) (string, string, error) {
	if cert != "" || key != "" {
		pair, e := tls.X509KeyPair([]byte(cert), []byte(key))
		if e != nil {
			return "", "", errors.New("已有 TLS 凭据损坏")
		}
		leaf, e := x509.ParseCertificate(pair.Certificate[0])
		if e != nil {
			return "", "", e
		}
		if leaf.VerifyHostname(name) == nil && time.Now().Before(leaf.NotAfter) {
			return cert, key, nil
		}
	}
	priv, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return "", "", e
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if e != nil {
		return "", "", e
	}
	now := time.Now()
	tmpl := &x509.Certificate{SerialNumber: serial, NotBefore: now.Add(-5 * time.Minute), NotAfter: now.AddDate(1, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	if ip := net.ParseIP(name); ip != nil {
		tmpl.IPAddresses = []net.IP{ip}
	} else {
		tmpl.DNSNames = []string{name}
	}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if e != nil {
		return "", "", e
	}
	raw, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		return "", "", e
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw})), nil
}
func random(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func newUUID() string {
	b := random(16)
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func Generate(c Config, old []byte) ([]byte, error) {
	var prev Previous
	if old != nil && (json.Unmarshal(old, &prev) != nil || len(prev.Inbounds) == 0) {
		return nil, errors.New("目标不是可复用的配置，请选择新路径")
	}
	var cert, key string
	prior := map[string]Protocol{}
	for _, in := range prev.Inbounds {
		if !strings.HasPrefix(in.Tag, "sbts-") || len(in.Users) != 1 {
			return nil, errors.New("拒绝覆盖非 SBTS 配置")
		}
		r := in.TLS.Reality
		p := Protocol{UUID: in.Users[0].UUID, Password: in.Users[0].Password, Key: r.Private}
		if len(r.IDs) > 0 {
			p.ID = r.IDs[0]
		}
		prior[in.Tag] = p
		if in.TLS.Certificate != "" {
			cert, key = in.TLS.Certificate, in.TLS.Key
		}
	}
	var ins []M
	var tags []string
	for _, name := range Names {
		p := c.Protocols[name]
		if !p.Enabled {
			continue
		}
		tag := "sbts-" + name
		tags = append(tags, tag)
		last := prior[tag]
		typ := strings.Split(name, "_")[0]
		user := M{}
		in := M{"tag": tag, "type": typ, "listen": c.Server.Listen, "listen_port": p.Port, "users": []M{user}}
		if typ == "vless" || typ == "vmess" || typ == "tuic" {
			user["uuid"] = cmp.Or(p.UUID, last.UUID, newUUID())
		}
		switch typ {
		case "vless":
			private := cmp.Or(p.Key, last.Key)
			if private == "" {
				k, e := ecdh.X25519().GenerateKey(rand.Reader)
				if e != nil {
					return nil, e
				}
				private = base64.RawURLEncoding.EncodeToString(k.Bytes())
			}
			sni := cmp.Or(p.Name, p.Host, c.TLS.Name)
			user["flow"] = "xtls-rprx-vision"
			in["tls"] = M{"enabled": true, "server_name": sni, "reality": M{"enabled": true, "handshake": M{"server": cmp.Or(p.Host, sni), "server_port": 443}, "private_key": private, "short_id": []string{cmp.Or(p.ID, last.ID, hex.EncodeToString(random(4)))}}}
		case "vmess":
			in["transport"] = M{"type": "ws", "path": cmp.Or(p.Path, "/vmess")}
		default:
			var e error
			cert, key, e = certificate(c.TLS.Name, cert, key)
			if e != nil {
				return nil, e
			}
			user["password"] = cmp.Or(p.Password, last.Password, base64.RawURLEncoding.EncodeToString(random(24)))
			settings := M{"enabled": true, "certificate": cert, "key": key}
			if typ != "anytls" {
				settings["alpn"] = []string{"h3"}
			}
			if typ == "tuic" {
				in["congestion_control"] = "bbr"
			}
			in["tls"] = settings
		}
		ins = append(ins, in)
	}
	strategy := "prefer_ipv4"
	if !c.Server.IPv6 {
		strategy = "ipv4_only"
	}
	// 控制面必须能在 Tailscale 接口就绪前解析登录域名。
	const bootstrap, proxyDNS = "bootstrap", "via-ts"
	return json.MarshalIndent(M{
		"log":      M{"disabled": false, "level": "info", "timestamp": true},
		"inbounds": ins,
		"endpoints": []any{struct {
			Type           string `json:"type"`
			DomainResolver string `json:"domain_resolver"`
			Endpoint
		}{Type: "tailscale", DomainResolver: bootstrap, Endpoint: c.Tailscale}},
		"outbounds": []M{{"type": "direct", "tag": Out, "bind_interface": c.Tailscale.Interface}},
		"dns": M{
			"servers": []M{
				{"type": "udp", "tag": proxyDNS, "server": "1.1.1.1", "detour": Out},
				{"type": "local", "tag": bootstrap},
			},
			"strategy": strategy,
			"final":    proxyDNS,
		},
		"route": M{"default_domain_resolver": proxyDNS, "rules": []M{{"inbound": tags, "action": "route", "outbound": Out}}, "final": Out},
	}, "", "  ")
}
