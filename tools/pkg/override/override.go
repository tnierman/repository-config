package override

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Entry struct {
	Spec        string   `yaml:"spec"`
	Files       []string `yaml:"files"`
	Reason      string   `yaml:"reason"`
	ApprovedBy  string   `yaml:"approved-by"`
	ApprovedDate string  `yaml:"approved-date"`
}

type Config struct {
	Version   int     `yaml:"version"`
	Overrides []Entry `yaml:"overrides"`
}

func Load(repoPath string) (*Config, error) {
	path := filepath.Join(repoPath, ".repository-config.yaml")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Config{Version: 1}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading override file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing override file: %w", err)
	}

	if cfg.Version != 1 {
		return nil, fmt.Errorf("unsupported override schema version: %d", cfg.Version)
	}

	return &cfg, nil
}

func (c *Config) OverriddenSpecs() map[string]Entry {
	result := make(map[string]Entry)
	for _, o := range c.Overrides {
		result[o.Spec] = o
	}
	return result
}

func (c *Config) OverriddenFiles() map[string]string {
	result := make(map[string]string)
	for _, o := range c.Overrides {
		for _, f := range o.Files {
			result[f] = o.Reason
		}
	}
	return result
}
