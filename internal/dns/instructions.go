package dns

import (
	"fmt"
	"net"
	"strings"

	"github.com/novmbrs/vines/internal/config"
	"golang.org/x/net/publicsuffix"
)

// Addresses contains public IP addresses that can be published in DNS.
type Addresses struct {
	IPv4 string
	IPv6 string
}

// Detect returns the first globally routable IPv4 and IPv6 interface addresses.
func Detect() (Addresses, error) {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return Addresses{}, fmt.Errorf("inspect network interfaces: %w", err)
	}
	return detect(addresses), nil
}

// Instructions returns the DNS records needed for hostname.
func Instructions(hostname string, cfg config.DNS) []string {
	cname := strings.TrimSuffix(strings.ToLower(cfg.CNAME), ".")
	if isSubdomain(hostname) && cname != "" && cname != hostname {
		return []string{fmt.Sprintf("CNAME  %s  %s", hostname, cname+".")}
	}

	addresses := Addresses{IPv4: cfg.IPv4, IPv6: cfg.IPv6}
	if cfg.AutoDetect && (addresses.IPv4 == "" || addresses.IPv6 == "") {
		if detected, err := Detect(); err == nil {
			if addresses.IPv4 == "" {
				addresses.IPv4 = detected.IPv4
			}
			if addresses.IPv6 == "" {
				addresses.IPv6 = detected.IPv6
			}
		}
	}

	name := hostname
	if !isSubdomain(hostname) {
		name = "@"
	}
	var instructions []string
	if addresses.IPv4 != "" {
		instructions = append(instructions, fmt.Sprintf("A      %s  %s", name, addresses.IPv4))
	}
	if addresses.IPv6 != "" {
		instructions = append(instructions, fmt.Sprintf("AAAA   %s  %s", name, addresses.IPv6))
	}
	return instructions
}

func detect(addresses []net.Addr) Addresses {
	var found Addresses
	for _, address := range addresses {
		ip, _, err := net.ParseCIDR(address.String())
		if err != nil || !public(ip) {
			continue
		}
		if ip.To4() != nil && found.IPv4 == "" {
			found.IPv4 = ip.String()
		} else if ip.To4() == nil && found.IPv6 == "" {
			found.IPv6 = ip.String()
		}
	}
	return found
}

func public(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast()
}

func isSubdomain(hostname string) bool {
	apex, err := publicsuffix.EffectiveTLDPlusOne(hostname)
	return err == nil && hostname != apex
}
