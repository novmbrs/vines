package domain

import "testing"

func TestNormalizeHostname(t *testing.T) {
	hostname, err := NormalizeHostname(" Example.COM. ")
	if err != nil {
		t.Fatal(err)
	}
	if hostname != "example.com" {
		t.Fatalf("got %q", hostname)
	}

	for _, invalid := range []string{"", "https://example.com", "-example.com", "example..com", "127.0.0.1"} {
		if _, err := NormalizeHostname(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
}

func TestValidateDestination(t *testing.T) {
	if got, err := ValidateDestination("https://example.com/watch?v=1"); err != nil || got != "https://example.com/watch?v=1" {
		t.Fatalf("got %q, %v", got, err)
	}

	for _, invalid := range []string{"example.com", "ftp://example.com", "https:///missing-host", "https://example.com\r\nX-Test: true"} {
		if _, err := ValidateDestination(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
}
