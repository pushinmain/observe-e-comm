package config

import (
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Name       string        `mapstructure:"name"`
	TokenTTL   time.Duration `mapstructure:"token_ttl"`
	HTTPConfig HTTPConfig    `mapstructure:"http"`
	DBConfig   DBConfig      `mapstructure:"db"`
	logger     *zap.Logger
}

type HTTPConfig struct {
	Port    string `mapstructure:"port"`
	Timeout string `mapstructure:"timeout"`
}

type DBConfig struct {
	URL      string `mapstructure:"url"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

type CacheConfig struct {
	Port string `mapstructure:"port"`
}

func SetupConfig() *Config {
	v := viper.New()

	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	// default options
	v.SetDefault("app.name", "auth-default")
	v.SetDefault("app.token_ttl", "1h")
	v.SetDefault("app.http.port", ":8080")
	v.SetDefault("app.http.timeout", "30s")
	v.SetDefault("app.db.url", "postgresql://localhost:5432/users-db")
	v.SetDefault("app.db.user", "postgres")
	v.SetDefault("app.db.password", "postgres")

	cfg := &Config{}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			cfg.logger.Warn("failed to read config file")
		}
	}

	if err := v.Unmarshal(cfg); err != nil {
		cfg.logger.Fatal("Failed to unmarshal config: %v")
	}

	if cfg.Name == "" {
		cfg.logger.Warn("Warning: App name not set (empty after defaults/env)")
	}

	cfg.logger.Debug("Loaded config: App=%s, HTTP Port=%s", zap.String(cfg.Name, cfg.HTTPConfig.Port))

	return cfg
}
