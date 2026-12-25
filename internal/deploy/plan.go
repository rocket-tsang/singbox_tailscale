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
		result = append(result, binding{"subscription", "tcp", c.Subscription.Address()})
	}
	return result
}

func probe(out io.Writer, c config.Config) error {
	var failures []error
	for _, b := range bindings(c) {
		var listener io.Closer
		var err error
		if b.network == "udp" {
			listener, err = net.ListenPacket("udp", b.address)
		} else {
			listener, err = net.Listen("tcp", b.address)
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
