package config

import "testing"

func TestSubscriptionAccess(t *testing.T) {
	s := Subscription{Enabled: true, Listen: "0.0.0.0", Port: 18080, Server: "entry.example.org", PublicHost: "203.0.113.10"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Network() != "tcp4" || s.LocalAddress() != "127.0.0.1:18080" || s.BaseURL() != "http://203.0.113.10:18080" {
		t.Fatal("incorrect public IPv4 mapping")
	}
	for _, host := range []string{"", "0.0.0.0", "127.0.0.1", "192.168.0.1", "10.0.0.1", "100.64.0.1", "169.254.0.1", "224.0.0.1", "::1", "::ffff:203.0.113.10", "example.org", "203.0.113.10:80"} {
		bad := s
		bad.PublicHost = host
		if bad.Validate() == nil {
			t.Fatal(host)
		}
	}
	s.Domain = "sub.example.org"
	if s.Validate() == nil {
		t.Fatal("ambiguous public mode")
	}
	s.Listen = "127.0.0.1"
	if s.Validate() == nil {
		t.Fatal("unexpected public_host")
	}
	s.PublicHost = ""
	if s.Validate() != nil || s.BaseURL() != "https://sub.example.org" {
		t.Fatal("https")
	}
	s.Domain = ""
	s.Listen = "::1"
	if s.Validate() != nil || s.BaseURL() != "http://[::1]:18080" {
		t.Fatal("legacy IPv6")
	}
}
