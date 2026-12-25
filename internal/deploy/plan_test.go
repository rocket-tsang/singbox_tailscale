package deploy

import (
	"io"
	"net"
	"sbts/internal/config"
	"testing"
)

func TestProbe(t *testing.T) {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	var c config.Config
	c.Server.Listen = "127.0.0.1"
	c.Protocols = map[string]config.Protocol{"vless_reality": {Enabled: true, Port: tcp.Addr().(*net.TCPAddr).Port}, "tuic": {Enabled: true, Port: udp.LocalAddr().(*net.UDPAddr).Port}, "anytls": {}}
	if len(bindings(c)) != 2 || probe(io.Discard, c) == nil {
		t.Fatal("TCP/UDP 冲突未检出")
	}
	tcp.Close()
	if probe(io.Discard, c) == nil {
		t.Fatal("UDP 冲突未检出")
	}
	udp.Close()
	if err = probe(io.Discard, c); err != nil {
		t.Fatal(err)
	}
	c.Subscription = config.Subscription{Enabled: true, Listen: "127.0.0.1", Port: 18080}
	if b := bindings(c); len(b) != 3 || b[2].address != "127.0.0.1:18080" {
		t.Fatal(b)
	}
}
