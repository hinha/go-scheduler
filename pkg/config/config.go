package config

import (
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

var AppCfg *Config

// Config holds the application configuration
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Postgres      PostgresConfig      `mapstructure:"postgres"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Workers       WorkersConfig       `mapstructure:"workers"`
	Security      SecurityConfig      `mapstructure:"security"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

// ServerConfig holds the HTTP server configuration
type ServerConfig struct {
	HTTPAddr string `mapstructure:"http_addr"`
	Mode     string `mapstructure:"mode"`
	Logging  struct {
		Encoding string `mapstructure:"encoding"`
		Level    string `mapstructure:"level"`
	} `mapstructure:"logging"`
}

// PostgresConfig holds the PostgreSQL configuration
type PostgresConfig struct {
	DSN    string `mapstructure:"dsn"`
	Schema string `mapstructure:"schema"`
	Debug  bool   `mapstructure:"debug"`
}

// RedisConfig holds the Redis configuration
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// WorkersConfig holds the worker configuration
type WorkersConfig struct {
	Concurrency          int           `mapstructure:"concurrency"`
	PartitionsID         []string      `mapstructure:"partitionsId"`
	Timeout              time.Duration `mapstructure:"timeout"`
	ThresholdPending     int           `mapstructure:"threshold_pending"`
	ThresholdLatency     time.Duration `mapstructure:"threshold_latency"`
	ThresholdUtilization float64       `mapstructure:"threshold_utilization"`
}

// SecurityConfig holds the security configuration
type SecurityConfig struct {
	HMACKeyEnv       string   `mapstructure:"hmac_key_env"`
	AllowlistHosts   []string `mapstructure:"allowlist_hosts"`
	LogEncryptionKey string   `mapstructure:"log_encryption_key"`
	EnableLogEncrypt bool     `mapstructure:"enable_log_encrypt"`
}

// ObservabilityConfig holds the observability configuration
type ObservabilityConfig struct {
	PrometheusAddr  string `mapstructure:"prometheus_addr"`
	AsynqmonEnabled bool   `mapstructure:"asynqmon_enabled"`
}

// LoadConfig loads the configuration from a YAML file using Viper
func LoadConfig(configPath string) (*Config, error) {
	var config Config

	// Set up Viper
	viper.SetConfigName("app") // name of config file (without extension)
	viper.SetConfigType("yaml")

	// Add the path where Viper should look for the config file
	if configPath != "" {
		viper.AddConfigPath(filepath.Dir(configPath))
	} else {
		viper.AddConfigPath(".")
		viper.AddConfigPath("configs")
	}

	// Set default values
	setDefaults()

	// Read the configuration file
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	// Unmarshal the configuration into the Config struct
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// LoadConfigWithDefaults loads the configuration and provides safe defaults
func LoadConfigWithDefaults(configPath string) *Config {
	config, err := LoadConfig(configPath)
	if err != nil {
		log.Printf("Error loading config: %v. Using default config.", err)
		return DefaultConfig()
	}
	AppCfg = config
	return config
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPAddr: ":8080",
		},
		Postgres: PostgresConfig{
			DSN: "postgres://postgres:password@localhost:5432/scheduler?sslmode=disable",
		},
		Redis: RedisConfig{
			Addr: "localhost:6379",
			DB:   0,
		},
		Workers: WorkersConfig{
			Concurrency:          20,
			PartitionsID:         []string{"1"},
			ThresholdPending:     1000,
			ThresholdLatency:     30 * time.Second,
			ThresholdUtilization: 0.95,
			Timeout:              60 * time.Second,
		},
		Security: SecurityConfig{
			HMACKeyEnv: "SCHEDULER_HMAC_KEY",
			AllowlistHosts: []string{
				"api.example.com",
				"hooks.example.com",
			},
		},
		Observability: ObservabilityConfig{
			PrometheusAddr:  ":9090",
			AsynqmonEnabled: true,
		},
	}
}

// setDefaults sets default values for the configuration
func setDefaults() {
	// Server
	viper.SetDefault("server.http_addr", ":8080")

	// Postgres
	viper.SetDefault("postgres.dsn", "postgres://postgres:password@localhost:5432/scheduler?sslmode=disable")

	// Redis
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)

	// Workers
	viper.SetDefault("workers.concurrency", 20)
	viper.SetDefault("workers.timeout", 60*time.Second)
	viper.SetDefault("workers.queues", []string{
		"default:10",
		"acme:default=10",
		"beta:default=10",
	})

	// Security
	viper.SetDefault("security.hmac_key_env", "SCHEDULER_HMAC_KEY")
	viper.SetDefault("security.allowlist_hosts", []string{
		"api.example.com",
		"hooks.example.com",
	})

	// Observability
	viper.SetDefault("observability.prometheus_addr", ":9090")
	viper.SetDefault("observability.asynqmon_enabled", true)
}
