package domain

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound indicates that a requested mapping does not exist.
var ErrNotFound = errors.New("domain mapping not found")

// Mapping describes one exact hostname-to-destination redirect.
type Mapping struct {
	Hostname    string
	Destination string
	StatusCode  int
	Enabled     bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NormalizeHostname canonicalizes and validates an ASCII DNS hostname.
func NormalizeHostname(value string) (string, error) {
	hostname := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(value), "."))
	if hostname == "" {
		return "", errors.New("hostname is required")
	}
	if len(hostname) > 253 || net.ParseIP(hostname) != nil {
		return "", fmt.Errorf("invalid hostname %q", value)
	}

	for _, label := range strings.Split(hostname, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", fmt.Errorf("invalid hostname %q", value)
		}
		for _, char := range label {
			if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-' {
				return "", fmt.Errorf("invalid hostname %q", value)
			}
		}
	}

	return hostname, nil
}

// ValidateDestination validates and canonicalizes an absolute HTTP(S) URL.
func ValidateDestination(value string) (string, error) {
	destination := strings.TrimSpace(value)
	parsed, err := url.Parse(destination)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("destination must be an absolute http or https URL")
	}
	if strings.ContainsAny(destination, "\r\n") {
		return "", errors.New("destination contains invalid control characters")
	}
	return parsed.String(), nil
}

// ValidateStatusCode accepts the permanent and temporary redirect codes Vines supports.
func ValidateStatusCode(code int) error {
	if code != 301 && code != 302 {
		return errors.New("status code must be 301 or 302")
	}
	return nil
}
