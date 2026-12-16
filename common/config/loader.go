package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func Load(path, prodPath, envPrefix string) (*viper.Viper, Server, error) {
	v := viper.New()
	v.SetEnvPrefix(strings.TrimSuffix(envPrefix, "_"))
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		return nil, Server{}, fmt.Errorf("read config %q: %w", path, err)
	}

	if prodPath != "" {
		v.SetConfigFile(prodPath)
		v.SetConfigType("yaml")
		if err := v.MergeInConfig(); err != nil && !errors.Is(err, viper.ConfigFileNotFoundError{}) {
			return nil, Server{}, fmt.Errorf("merge config %q: %w", prodPath, err)
		}
	}

	var cfg Server
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, Server{}, fmt.Errorf("decode config: %w", err)
	}
	return v, cfg, nil
}
