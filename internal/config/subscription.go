package config

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"go.yaml.in/yaml/v3"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Subscription struct {
	Enabled                             bool
	Name, Server, Listen, Domain, Token string
	PublicHost                          string `yaml:"public_host" json:"public_host"`
	Port                                int
}

func (s Subscription) Address() string  { return net.JoinHostPort(s.Listen, strconv.Itoa(s.Port)) }
func (s Subscription) PublicIPv4() bool { return s.Listen == "0.0.0.0" }
func (s Subscription) Network() string {
	if s.PublicIPv4() {
		return "tcp4"
	}
	return "tcp"
}
func (s Subscription) LocalAddress() string {
	if s.PublicIPv4() {
		return net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port))
	}
	return s.Address()
}
func (s Subscription) BaseURL() string {
	if s.PublicIPv4() {
		return "http://" + net.JoinHostPort(s.PublicHost, strconv.Itoa(s.Port))
	}
	if s.Domain != "" {
		host := s.Domain
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		return "https://" + host
	}
	return "http://" + s.Address()
}
func (s Subscription) Validate() error {
	if s.Port < 1 || s.Port > 65535 {
		return errors.New("订阅端口需为 1–65535")
	}
	if s.PublicIPv4() {
		ip, err := netip.ParseAddr(s.PublicHost)
		if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.As4()[0] == 0 || ip.As4()[0] >= 240 || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
			return errors.New("公网 IPv4 模式需要 public_host 填写公网 IPv4 地址，不含协议或端口")
		}
		if s.Domain != "" {
			return errors.New("公网 IPv4 模式不能同时配置 HTTPS 域名")
		}
	} else if !net.ParseIP(s.Listen).IsLoopback() || s.PublicHost != "" {
		return errors.New("本机及 HTTPS 模式仅允许回环监听且 public_host 必须留空")
	}
	host := regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")
	for index, v := range []string{s.Server, s.Domain} {
		if index == 1 && v == "" {
			continue
		}
		if ip := net.ParseIP(v); ip != nil {
			if ip.IsUnspecified() {
				return errors.New("不能使用未指定地址作为入口或订阅域名")
			}
			continue
		}
		if len(v) > 253 {
			return errors.New("域名过长")
		}
		for _, label := range strings.Split(v, ".") {
			if !host.MatchString(label) {
				return errors.New("入口或订阅域名无效，请勿包含协议或端口")
			}
		}
	}
	if s.Token != "" && !regexp.MustCompile("^[a-zA-Z0-9_-]{32,128}$").MatchString(s.Token) {
		return errors.New("订阅 Token 需为 32–128 位字母、数字、下划线或短横线")
	}
	return nil
}

// Persist the token in the user config, never in the sing-box runtime JSON.
func SetToken(file string) error {
	info, e := os.Lstat(file)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return errors.New("仅支持普通配置文件")
	}
	raw, e := os.ReadFile(file)
	if e != nil {
		return e
	}
	token := NewToken()
	data, e := WithToken(raw, token)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(file), ".sbts-config-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	c, e := Load(f.Name())
	if e != nil || c.Subscription.Token != token {
		return errors.New("Token 写入校验失败")
	}
	current, e := os.ReadFile(file)
	if e != nil || !bytes.Equal(current, raw) {
		return errors.New("配置已变更，请重试")
	}
	return os.Rename(f.Name(), file)
}

func NewToken() string { return base64.RawURLEncoding.EncodeToString(random(32)) }

// WithToken updates the subscription in memory without changing the input file.
func WithToken(raw []byte, token string) ([]byte, error) {
	var e error
	var data []byte
	if json.Valid(raw) {
		var doc map[string]any
		if json.Unmarshal(raw, &doc) != nil {
			return nil, errors.New("JSON 无效")
		}
		sub, ok := doc["subscription"].(map[string]any)
		if !ok {
			return nil, errors.New("缺少 subscription")
		}
		sub["token"] = token
		data, e = json.MarshalIndent(doc, "", "  ")
	} else {
		var doc yaml.Node
		if yaml.Unmarshal(raw, &doc) != nil || len(doc.Content) != 1 {
			return nil, errors.New("YAML 无效")
		}
		root := doc.Content[0]
		var sub *yaml.Node
		for j := 0; j < len(root.Content); j += 2 {
			if root.Content[j].Value == "subscription" {
				sub = root.Content[j+1]
			}
		}
		if sub == nil || sub.Kind != yaml.MappingNode {
			return nil, errors.New("缺少 subscription")
		}
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "token"}
		val := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: token, Style: yaml.DoubleQuotedStyle}
		found := false
		for j := 0; j < len(sub.Content); j += 2 {
			if sub.Content[j].Value == "token" {
				sub.Content[j+1] = val
				found = true
			}
		}
		if !found {
			sub.Content = append(sub.Content, key, val)
		}
		data, e = yaml.Marshal(&doc)
	}
	if e != nil {
		return nil, e
	}
	return data, nil
}
