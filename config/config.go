package config

import (
	"log"

	"github.com/spf13/viper"
)

type APIKey struct {
	Key  string `mapstructure:"key"`
	Name string `mapstructure:"name"`
}

type AuthConfig struct {
	Enabled bool     `mapstructure:"enabled"`
	Header  string   `mapstructure:"header"`
	Keys    []APIKey `mapstructure:"keys"`
}

type ServerConfig struct {
	Port     int    `mapstructure:"port"`
	BasePath string `mapstructure:"base_path"`
	Mode     string `mapstructure:"mode"`
}

type SwaggerConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Title    string `mapstructure:"title"`
	Version  string `mapstructure:"version"`
	Host     string `mapstructure:"host"`
	BasePath string `mapstructure:"base_path"`
}

type DatabaseConfig struct {
	Path        string `mapstructure:"path"`
	SeedOnEmpty bool   `mapstructure:"seed_on_empty"`
	SeedDir     string `mapstructure:"seed_dir"`
}

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Swagger  SwaggerConfig  `mapstructure:"swagger"`
	Database DatabaseConfig `mapstructure:"database"`
}

var Cfg Config

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("[hotel-api] Failed to read config: %v", err)
	}

	if err := viper.Unmarshal(&Cfg); err != nil {
		log.Fatalf("[hotel-api] Failed to unmarshal config: %v", err)
	}

	return &Cfg
}
