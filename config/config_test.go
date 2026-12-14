package config

import "testing"

func TestValidate(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*EurekaConfig){
		"blank name":   func(c *EurekaConfig) { c.Name = " " },
		"missing host": func(c *EurekaConfig) { c.URL = "https://" },
		"scheme":       func(c *EurekaConfig) { c.URL = "file:///example" },
		"query":        func(c *EurekaConfig) { c.URL = "https://example.org/?key=value" },
		"timeout":      func(c *EurekaConfig) { c.Timeout = 0 },
		"interval":     func(c *EurekaConfig) { c.PollInterval = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := Default()
			change(&cfg.EurekaInstances[0])
			if cfg.Validate() == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
	cfg := Default()
	cfg.EurekaInstances = append(cfg.EurekaInstances, cfg.EurekaInstances[0])
	if cfg.Validate() == nil {
		t.Fatal("duplicate name accepted")
	}
}

func TestInvalidEnvDuration(t *testing.T) {
	for _, key := range []string{"EUREKA_TIMEOUT", "EUREKA_POLL_INTERVAL"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "invalid")
			if ApplyEnv(Default()) == nil {
				t.Fatal("invalid duration accepted")
			}
		})
	}
}
