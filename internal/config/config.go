package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Interval time.Duration `yaml:"interval"`
	Listen   string        `yaml:"listen"`
	DBPath   string        `yaml:"db_path"`
	Targets  []Target      `yaml:"targets"`
}

type Target struct {
	Name   string   `yaml:"name"`
	Host   string   `yaml:"host"`
	Type   string   `yaml:"type"`
	Expect []string `yaml:"expect"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if c.Interval == 0 {
		c.Interval = 60 * time.Second
	}
	if c.Listen == "" {
		c.Listen = ":8080"
	}
	if c.DBPath == "" {
		c.DBPath = "dns-monitor.db"
	}
	return &c, nil
}
