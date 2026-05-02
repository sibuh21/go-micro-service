package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func LoadConfig[T any](path, fileName string) (T, *viper.Viper, error) {
	var config T
	v := viper.New()

	v.AddConfigPath(path)
	v.SetConfigName(fileName)
	v.SetConfigType("yaml")

	// Map env vars like DATABASE_PASSWORD to Database.Password
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		// It's okay if config file is missing, we might rely on env vars
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return config, v, fmt.Errorf("error reading config file: %w", err)
		}
	}

	if err := v.Unmarshal(&config); err != nil {
		return config, v, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	return config, v, nil
}
