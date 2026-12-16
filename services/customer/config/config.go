package config

import (
	commonconfig "talabat/common/config"

	"github.com/spf13/viper"
)

func Load(path, prodPath string) (*viper.Viper, commonconfig.Server, error) {
	return commonconfig.Load(path, prodPath, "TALABAT_")
}
