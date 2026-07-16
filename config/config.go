package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server          ServerConfig   `yaml:"server"`
	EurekaInstances []EurekaConfig `yaml:"eureka_instances"`
}

type ServerConfig struct {
	ListenAddr string `yaml:"listen_addr"`
}

type EurekaConfig struct {
	Name         string        `yaml:"name"`
	URL          string        `yaml:"url"`
	PollInterval time.Duration `yaml:"poll_interval"`
	Timeout      time.Duration `yaml:"timeout"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			ListenAddr: ":9080",
		},
		EurekaInstances: []EurekaConfig{
			{
				Name:         "default",
				URL:          "http://localhost:8761/eureka",
				PollInterval: 30 * time.Second,
				Timeout:      10 * time.Second,
			},
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}

func ApplyEnv(cfg *Config) {
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		cfg.Server.ListenAddr = v
	}

	url := os.Getenv("EUREKA_URL")
	interval := os.Getenv("EUREKA_POLL_INTERVAL")
	timeout := os.Getenv("EUREKA_TIMEOUT")

	if url != "" || interval != "" || timeout != "" {
		if len(cfg.EurekaInstances) == 0 {
			cfg.EurekaInstances = append(cfg.EurekaInstances, EurekaConfig{Name: "default"})
		}
		inst := &cfg.EurekaInstances[0]
		if url != "" {
			inst.URL = url
		}
		if interval != "" {
			if d, err := time.ParseDuration(interval); err == nil {
				inst.PollInterval = d
			}
		}
		if timeout != "" {
			if d, err := time.ParseDuration(timeout); err == nil {
				inst.Timeout = d
			}
		}
	}
}

func ApplyFlags(cfg *Config) {
	flag.StringVar(&cfg.Server.ListenAddr, "listen.addr", cfg.Server.ListenAddr, "HTTP server listen address")
	flag.Parse()
}
