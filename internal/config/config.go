package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

// Config represents the application configuration
type Config struct {
	Server ServerConfig `yaml:"server"`
	API    APIConfig    `yaml:"api"`
	Coupon CouponConfig `yaml:"coupon"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
}

// APIConfig represents API configuration
type APIConfig struct {
	Key string `yaml:"key"`
}

// CouponConfig represents coupon configuration
type CouponConfig struct {
	Directory string `yaml:"directory"`
}

// Load loads configuration from a YAML file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Override with environment variables if set
	if apiKey := os.Getenv("API_KEY"); apiKey != "" {
		cfg.API.Key = apiKey
	}
	if port := os.Getenv("PORT"); port != "" {
		cfg.Server.Port = port
	}
	if host := os.Getenv("HOST"); host != "" {
		cfg.Server.Host = host
	}

	return &cfg, nil
}
