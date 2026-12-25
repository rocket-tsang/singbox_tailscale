package deploy

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"sbts/internal/config"
)

func TestDryRun(t *testing.T) {
	var c config.Config
	c.Server.Listen = "127.0.0.1"
	c.Protocols = map[string]config.Protocol{"hysteria2": {Enabled: true}}
	c.Tailscale.Interface = "lo"
	c.Tailscale.State = t.TempDir()
	c.Tailscale.Auth = "tskey-auth-test-only"
	var out bytes.Buffer
	err := Run(context.Background(), &out, c, nil, true)
	if err == nil || !strings.Contains(err.Error(), "接口已存在") || !strings.Contains(err.Error(), c.Tailscale.State) {
		t.Fatalf("expected conflicts: %v", err)
	}
	if !strings.Contains(out.String(), "udp 127.0.0.1:0") || strings.Contains(out.String()+err.Error(), c.Tailscale.Auth) {
		t.Fatal(out.String())
	}
}
