package config

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Protocol struct {
	Enabled              bool
	Port                 int `yaml:"listen_port"`
	UUID, Password, Path string
	Name                 string `yaml:"server_name"`
	Host                 string `yaml:"handshake_server"`
	Key                  string `yaml:"private_key"`
	ID                   string `yaml:"short_id"`
}
type Endpoint struct {
	Tag       string   `json:"tag"`
	Hostname  string   `json:"hostname"`
	Auth      string   `yaml:"auth_key" json:"auth_key"`
	State     string   `yaml:"state_directory" json:"state_directory"`
	Exit      string   `yaml:"exit_node" json:"exit_node"`
	LAN       bool     `yaml:"exit_node_allow_lan_access" json:"exit_node_allow_lan_access"`
	Accept    bool     `yaml:"accept_routes" json:"accept_routes"`
	Routes    []string `yaml:"advertise_routes" json:"advertise_routes,omitempty"`
	Ephemeral bool     `json:"ephemeral"`
	System    bool     `yaml:"system_interface" json:"system_interface"`
	Interface string   `yaml:"system_interface_name" json:"system_interface_name"`
	MTU       int      `yaml:"system_interface_mtu" json:"system_interface_mtu"`
}
type Config struct {
	Subscription Subscription
	Schema       int    `yaml:"schema_version"`
	Version      string `yaml:"sing_box_version"`
	Server       struct {
		Listen string
		IPv6   bool `yaml:"enable_ipv6"`
	}
	TLS struct {
		Mode string
		Name string `yaml:"server_name"`
	}
	Tailscale Endpoint
	Protocols map[string]Protocol
}

var Names = []string{"vless_reality", "vmess_ws", "hysteria2", "tuic", "anytls"}

const Out = "direct-via-tailscale"

func Load(file string) (c Config, err error) {
	c, _, err = LoadSource(file)
	return c, err
}

// LoadSource 返回参与校验的同一份输入，部署时无需再次读取源文件。
func LoadSource(file string) (c Config, raw []byte, err error) {
	f, e := os.Open(file)
	if e != nil {
		return c, nil, e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, 500001))
	if e != nil {
		return c, nil, e
	}
	if strings.HasSuffix(file, ".json") && !json.Valid(data) {
		return c, nil, errors.New("文件过大或 JSON 格式无效")
	}
	c, err = ParseSource(data)
	return c, data, err
}

// ParseSource 在写盘前对部署副本执行与文件导入相同的严格校验。
func ParseSource(data []byte) (c Config, err error) {
	if len(data) > 500000 {
		return c, errors.New("文件过大或 JSON 格式无效")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	c.Subscription = Subscription{Listen: "127.0.0.1", Port: 18080}
	dec.KnownFields(true)
	if dec.Decode(&c) != nil || dec.Decode(new(any)) != io.EOF {
		return c, errors.New("无法解析 SBTS v1，检查字段名、重复键和类型")
	}
	return c, c.check()
}

var uuid = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

func (c *Config) check() error {
	if c.Schema != 1 || c.TLS.Mode != "self_signed" || strings.TrimSpace(c.TLS.Name) == "" {
		return errors.New("需要 schema_version 1 和 self_signed 证书名称")
	}
	ip, e := netip.ParseAddr(c.Server.Listen)
	if e != nil {
		return errors.New("监听地址无效")
	}
	if !c.Server.IPv6 && ip.Is6() {
		if !ip.IsUnspecified() {
			return errors.New("IPv6 已禁用，请使用 IPv4 监听地址")
		}
		c.Server.Listen = "0.0.0.0"
	}
	t := c.Tailscale
	if !t.System || !regexp.MustCompile("^[a-zA-Z0-9_.-]{1,15}$").MatchString(t.Interface) || t.MTU < 1280 || t.MTU > 65535 {
		return errors.New("检查 system_interface、接口名和 MTU")
	}
	if t.Tag == "" || t.Tag == Out || !path.IsAbs(t.State) || strings.TrimSpace(t.Hostname) == "" || t.Auth == "" || t.Exit == "" || strings.ContainsAny(t.Exit+t.Auth, " <>\n\r\t") {
		return errors.New("检查 Tailscale 标签、状态目录、主机名、Auth Key 和出口节点")
	}
	for _, r := range t.Routes {
		if _, err := netip.ParsePrefix(r); err != nil {
			return errors.New("advertise_routes 需要 CIDR")
		}
	}
	ports := map[int]bool{}
	for k, p := range c.Protocols {
		switch k {
		case "vless_reality", "vmess_ws", "hysteria2", "tuic", "anytls":
		default:
			return errors.New("未知协议")
		}
		if !p.Enabled {
			continue
		}
		if p.Port < 1 || p.Port > 65535 || ports[p.Port] {
			return fmt.Errorf("%s 端口无效或重复", k)
		}
		ports[p.Port] = true
		if p.UUID != "" && !uuid.MatchString(p.UUID) {
			return fmt.Errorf("%s UUID 无效", k)
		}
		if p.Key != "" {
			if b, e := base64.RawURLEncoding.DecodeString(p.Key); e != nil || len(b) != 32 {
				return errors.New("Reality 私钥格式无效")
			}
		}
		if b, e := hex.DecodeString(p.ID); e != nil || len(b) > 8 {
			return errors.New("Reality short_id 需要最多 8 字节十六进制")
		}
	}
	if len(ports) == 0 {
		return errors.New("至少启用一个协议")
	}
	if c.Subscription.Enabled {
		if ports[c.Subscription.Port] {
			return errors.New("订阅端口与入站冲突")
		}
		return c.Subscription.Validate()
	}
	return nil
}
