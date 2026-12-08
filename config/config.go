package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	HTTPAddr          string         `yaml:"http_addr"`
	GRPCAddr          string         `yaml:"grpc_addr"`
	CatalogGRPCAddr   string         `yaml:"catalog_grpc_addr"`
	RedisAddr         string         `yaml:"redis_addr"`
	KafkaBroker       string         `yaml:"kafka_broker"`
	DatabaseURL       string         `yaml:"-"`
	BookingTTLSeconds int            `yaml:"booking_ttl_seconds"`
	Database          DatabaseConfig `yaml:"database"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	for key, field := range map[string]*string{
		"HTTP_ADDR":         &cfg.HTTPAddr,
		"GRPC_ADDR":         &cfg.GRPCAddr,
		"CATALOG_GRPC_ADDR": &cfg.CatalogGRPCAddr,
		"REDIS_ADDR":        &cfg.RedisAddr,
		"KAFKA_BROKER":      &cfg.KafkaBroker,
		"DATABASE_URL":      &cfg.DatabaseURL,
	} {
		if value, ok := os.LookupEnv(key); ok {
			*field = value
		}
	}
	return &cfg, nil
}
