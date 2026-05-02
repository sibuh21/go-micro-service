package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port           string        `mapstructure:"port"`
		ReadTimeout    time.Duration `mapstructure:"read_timeout"`
		WriteTimeout   time.Duration `mapstructure:"write_timeout"`
		IdleTimeout    time.Duration `mapstructure:"idle_timeout"`
		RequestTimeout time.Duration `mapstructure:"request_timeout"`
	} `mapstructure:"server"`
	CORS struct {
		AllowedOrigins   []string `mapstructure:"allowed_origins"`
		AllowedMethods   []string `mapstructure:"allowed_methods"`
		AllowedHeaders   []string `mapstructure:"allowed_headers"`
		AllowCredentials bool     `mapstructure:"allow_credentials"`
	} `mapstructure:"cors"`
	Token struct {
		Secret string `mapstructure:"secret"`
	} `mapstructure:"token"`
	Services []struct {
		Name   string `mapstructure:"name"`
		Prefix string `mapstructure:"prefix"`
		URL    string `mapstructure:"url"`
	} `mapstructure:"services"`
	Enforcer *Enforcer
}

func LoadConfig(path, fileName string) (Config, error) {
	var config Config

	viper.AddConfigPath(path)     // folder where config.yaml is located
	viper.SetConfigName(fileName) // name of file (without extension)
	viper.SetConfigType("yaml")   // type of file
	viper.AutomaticEnv()          // read from environment variables too

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return config, fmt.Errorf("error reading config file: %w", err)
		}
	}

	if err := viper.Unmarshal(&config); err != nil {
		return config, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	return config, nil
}
