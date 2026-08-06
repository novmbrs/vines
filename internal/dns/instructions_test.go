package dns

import (
	"net"
	"slices"
	"testing"

	"github.com/novmbrs/vines/internal/config"
)

func TestDetectPublicAddresses(t *testing.T) {
	addresses := detect([]net.Addr{
		&net.IPNet{IP: net.ParseIP("127.0.0.1"), Mask: net.CIDRMask(8, 32)},
		&net.IPNet{IP: net.ParseIP("10.0.0.1"), Mask: net.CIDRMask(8, 32)},
		&net.IPNet{IP: net.ParseIP("1.1.1.1"), Mask: net.CIDRMask(24, 32)},
		&net.IPNet{IP: net.ParseIP("2606:4700:4700::1111"), Mask: net.CIDRMask(64, 128)},
	})
	if addresses.IPv4 != "1.1.1.1" || addresses.IPv6 != "2606:4700:4700::1111" {
		t.Fatalf("unexpected addresses: %#v", addresses)
	}
}

func TestInstructions(t *testing.T) {
	cfg := config.DNS{CNAME: "edge.example.net", IPv4: "1.1.1.1", IPv6: "2606:4700:4700::1111"}
	if got := Instructions("go.example.com", cfg); !slices.Equal(got, []string{"CNAME  go.example.com  edge.example.net."}) {
		t.Fatalf("unexpected CNAME instructions: %v", got)
	}
	want := []string{"A      @  1.1.1.1", "AAAA   @  2606:4700:4700::1111"}
	if got := Instructions("example.com", cfg); !slices.Equal(got, want) {
		t.Fatalf("unexpected apex instructions: %v", got)
	}
}

func TestCanonicalHostnameDoesNotPointToItself(t *testing.T) {
	cfg := config.DNS{CNAME: "redirects.example.com", IPv4: "1.1.1.1"}
	want := []string{"A      redirects.example.com  1.1.1.1"}
	if got := Instructions("redirects.example.com", cfg); !slices.Equal(got, want) {
		t.Fatalf("unexpected canonical hostname instructions: %v", got)
	}
}
