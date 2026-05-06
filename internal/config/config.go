package config

import (
    "fmt"
    "github.com/spf13/viper"
)

type Config struct {
    ServerPort string `mapstructure:"SERVER_PORT"`
    DBHost     string `mapstructure:"DB_HOST"`
    DBPort     string `mapstructure:"DB_PORT"`
    DBUser     string `mapstructure:"DB_USER"`
    DBPassword string `mapstructure:"DB_PASSWORD"`
    DBName     string `mapstructure:"DB_NAME"`
    DBSSLMode  string `mapstructure:"DB_SSLMODE"`
}

func Load() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")
    viper.AutomaticEnv()

    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, fmt.Errorf("read config: %w", err)
        }
    }

    cfg := &Config{}
    if err := viper.Unmarshal(cfg); err != nil {
        return nil, fmt.Errorf("unmarshal config: %w", err)
    }

    if cfg.ServerPort == "" {
        cfg.ServerPort = "8080"
    }
    if cfg.DBHost == "" {
        cfg.DBHost = "localhost"
    }
    if cfg.DBPort == "" {
        cfg.DBPort = "5432"
    }
    if cfg.DBUser == "" {
        cfg.DBUser = "postgres"
    }
    if cfg.DBName == "" {
        cfg.DBName = "subscriptions"
    }
    if cfg.DBSSLMode == "" {
        cfg.DBSSLMode = "disable"
    }

    return cfg, nil
}

func (c *Config) DSN() string {
    return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
        c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}