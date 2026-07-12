package config

import (
	"encoding/json"
	"log/slog"
	"os"
)

type Config struct {
	ListenAddr   string   `json:"listen_addr"`
	DBPath       string   `json:"db_path"`
	CacheTTL     uint32   `json:"cache_ttl"`
	RootServers  []string `json:"root_servers"`
	Upstream     string   `json:"upstream"`
	MaxDepth     int      `json:"max_depth"`
	ReadTimeout  int      `json:"read_timeout"`
	WriteTimeout int      `json:"write_timeout"`
	Verbose      bool     `json:"verbose"`
}

func Default() *Config {
	return &Config{
		ListenAddr:   ":53",
		DBPath:       "ns.db",
		CacheTTL:     3600,
		RootServers:  defaultRoots(),
		MaxDepth:     12,
		ReadTimeout:  5,
		WriteTimeout: 5,
		Verbose:      true,
	}
}

func defaultRoots() []string {
	return []string{
		"198.41.0.4",
		"170.247.170.2",
		"192.33.4.12",
		"199.7.91.13",
		"192.203.230.10",
		"192.5.5.241",
		"192.112.36.4",
		"162.159.36.1",
		"192.58.128.30",
		"193.0.14.129",
		"199.7.83.42",
		"202.12.27.33",
	}
}

func Load(path string) *Config {
	cfg := Default()
	f, err := os.Open(path)
	if err != nil {
		slog.Info("no config file found, using defaults", "path", path)
		return cfg
	}
	defer f.Close()
	if err := json.NewDecoder(f).Decode(cfg); err != nil {
		slog.Warn("invalid config file, using defaults", "error", err)
		return Default()
	}
	return cfg
}
