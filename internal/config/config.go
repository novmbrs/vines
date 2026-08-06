package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/novmbrs/vines/internal/domain"
	"gopkg.in/yaml.v3"
)

const envConfigPath = "VINES_CONFIG"

type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	DNS      DNS      `yaml:"dns"`
	Logging  Logging  `yaml:"logging"`
}

type Server struct {
	Listen      string `yaml:"listen"`
	CaddyListen string `yaml:"caddy_listen"`
}

type Database struct {
	Path string `yaml:"path"`
}

type DNS struct {
	CNAME      string `yaml:"cname"`
	IPv4       string `yaml:"ipv4,omitempty"`
	IPv6       string `yaml:"ipv6,omitempty"`
	AutoDetect bool   `yaml:"auto_detect"`
}

type Logging struct {
	Level string `yaml:"level"`
}

func Default() Config {
	return Config{
		Server:   Server{Listen: ":8080", CaddyListen: "127.0.0.1:8081"},
		Database: Database{Path: "data/vines.db"},
		DNS:      DNS{AutoDetect: true},
		Logging:  Logging{Level: "info"},
	}
}

func DefaultPath() (string, error) {
	if path := os.Getenv(envConfigPath); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(dir, "vines", "config.yaml"), nil
}

func Load(path string) (Config, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	cfg := Default()
	decoder := yaml.NewDecoder(strings.NewReader(string(contents)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := applyEnvironment(&cfg); err != nil {
		return Config{}, err
	}
	if cfg.DNS.CNAME != "" {
		cfg.DNS.CNAME, err = domain.NormalizeHostname(cfg.DNS.CNAME)
		if err != nil {
			return Config{}, fmt.Errorf("dns.cname: %w", err)
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	cfg.Database.Path = resolveRelativeTo(path, cfg.Database.Path)
	return cfg, nil
}

func applyEnvironment(cfg *Config) error {
	overrides := []struct {
		name  string
		value *string
	}{
		{"VINES_LISTEN", &cfg.Server.Listen},
		{"VINES_CADDY_LISTEN", &cfg.Server.CaddyListen},
		{"VINES_DATABASE_PATH", &cfg.Database.Path},
		{"VINES_DNS_CNAME", &cfg.DNS.CNAME},
		{"VINES_DNS_IPV4", &cfg.DNS.IPv4},
		{"VINES_DNS_IPV6", &cfg.DNS.IPv6},
		{"VINES_LOG_LEVEL", &cfg.Logging.Level},
	}
	for _, override := range overrides {
		if value, ok := os.LookupEnv(override.name); ok {
			*override.value = value
		}
	}
	if value, ok := os.LookupEnv("VINES_DNS_AUTO_DETECT"); ok {
		autoDetect, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("VINES_DNS_AUTO_DETECT: %w", err)
		}
		cfg.DNS.AutoDetect = autoDetect
	}
	return nil
}

func Write(path string, cfg Config, overwrite bool) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if !overwrite {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("config already exists at %s", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check config: %w", err)
		}
	}

	contents, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func (cfg Config) Validate() error {
	if cfg.Server.Listen == "" {
		return errors.New("server.listen is required")
	}
	if cfg.Server.CaddyListen == "" {
		return errors.New("server.caddy_listen is required")
	}
	if cfg.Database.Path == "" {
		return errors.New("database.path is required")
	}
	if cfg.DNS.IPv4 != "" {
		ip := net.ParseIP(cfg.DNS.IPv4)
		if ip == nil || ip.To4() == nil {
			return errors.New("dns.ipv4 must be an IPv4 address")
		}
	}
	if cfg.DNS.IPv6 != "" {
		ip := net.ParseIP(cfg.DNS.IPv6)
		if ip == nil || ip.To4() != nil {
			return errors.New("dns.ipv6 must be an IPv6 address")
		}
	}
	switch strings.ToLower(cfg.Logging.Level) {
	case "debug", "info", "warn", "error":
	default:
		return errors.New("logging.level must be debug, info, warn, or error")
	}
	return nil
}

func resolveRelativeTo(configPath, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(configPath), path)
}
