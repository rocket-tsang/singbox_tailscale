package deploy

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"

	"sbts/internal/config"
)

type binding struct{ name, network, address string }

func bindings(c config.Config) []binding {
	var result []binding
	for _, name := range config.Names {
		p := c.Protocols[name]
		if !p.Enabled {
			continue
		}
		network := "tcp"
		if name == "tuic" || name == "hysteria2" {
			network = "udp"
		}
		result = append(result, binding{name, network, net.JoinHostPort(c.Server.Listen, strconv.Itoa(p.Port))})
	}
	if c.Subscription.Enabled {
		result = append(result, binding{"subscription", c.Subscription.Network(), c.Subscription.Address()})
	}
	return result
}

func probe(out io.Writer, c config.Config, running ...config.Config) error {
	var failures []error
	for _, b := range bindings(c) {
		if len(running) > 0 && existingBinding(b, running[0]) {
			fmt.Fprintf(out, "  %-16s %s %s 与运行配置相同，跳过探测\n", b.name, b.network, b.address)
			continue
		}
		var listener io.Closer
		var err error
		if b.network == "udp" {
			listener, err = net.ListenPacket("udp", b.address)
		} else {
			listener, err = net.Listen(b.network, b.address)
		}
		status := "可绑定"
		if err != nil {
			status = "绑定失败"
			failures = append(failures, fmt.Errorf("%s %s %s：%w", b.name, b.network, b.address, err))
		} else {
			listener.Close()
		}
		fmt.Fprintf(out, "  %-16s %s %s %s\n", b.name, b.network, b.address, status)
	}
	return errors.Join(failures...)
}

func existingBinding(b binding, previous config.Config) bool {
	for _, old := range bindings(previous) {
		// 同端口切换 IPv4 回环与通配监听时，旧订阅会先停止。
		if old.name == "subscription" && b.name == "subscription" && (old.network == "tcp4" || b.network == "tcp4") {
			_, oldPort, _ := net.SplitHostPort(old.address)
			_, newPort, _ := net.SplitHostPort(b.address)
			if oldPort == newPort {
				return true
			}
		}
		if (old.name == "subscription") == (b.name == "subscription") && old.network == b.network && old.address == b.address {
			return true
		}
	}
	return false
}
