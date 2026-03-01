package config

import (
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DisabledRules  []string `yaml:"disabled_rules"`
	CustomPatterns []string `yaml:"custom_patterns"`
}

func Default() *Config {
	return &Config{}
}

func Load(path string) *Config {
	if path == "" {
		return Default()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Default()
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Default()
	}
	for i, r := range cfg.DisabledRules {
		cfg.DisabledRules[i] = strings.ToLower(strings.TrimSpace(r))
	}
	return &cfg
}

func (c *Config) IsRuleEnabled(name string) bool {
	return !slices.Contains(c.DisabledRules, strings.ToLower(name))
}
