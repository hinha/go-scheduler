package configs

// Config represents the application configuration
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Postgres      PostgresConfig      `mapstructure:"postgres"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Workers       WorkersConfig       `mapstructure:"workers"`
	Security      SecurityConfig      `mapstructure:"security"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	HTTPAddr string `mapstructure:"http_addr"`
}

// PostgresConfig holds PostgreSQL configuration
type PostgresConfig struct {
	DSN string `mapstructure:"dsn"`
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Addr string `mapstructure:"addr"`
	DB   int    `mapstructure:"db"`
}

// WorkersConfig holds worker-related configuration
type WorkersConfig struct {
	Concurrency int      `mapstructure:"concurrency"`
	Queues      []string `mapstructure:"queues"`
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	HMACKeyEnv     string   `mapstructure:"hmac_key_env"`
	AllowlistHosts []string `mapstructure:"allowlist_hosts"`
}

// ObservabilityConfig holds observability configuration
type ObservabilityConfig struct {
	PrometheusAddr  string `mapstructure:"prometheus_addr"`
	AsynqmonEnabled bool   `mapstructure:"asynqmon_enabled"`
}
