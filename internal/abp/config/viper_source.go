package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

type ViperSource struct {
	configPath     string
	configName     string
	configType     string
	envPrefix      string
	envKeyReplacer *strings.Replacer
}

func NewViperSource(configPath, configName, configType, envPrefix string) *ViperSource {
	return &ViperSource{
		configPath: configPath,
		configName: configName,
		configType: configType,
		envPrefix:  envPrefix,
	}
}

func (s *ViperSource) Load(v *viper.Viper) error {
	if s.envPrefix != "" {
		v.SetEnvPrefix(s.envPrefix)
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
		v.AutomaticEnv()
	}

	if s.configName != "" {
		v.SetConfigName(s.configName)
		if s.configType != "" {
			v.SetConfigType(s.configType)
		}
		if s.configPath != "" {
			v.AddConfigPath(s.configPath)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil
		}
		return err
	}

	return nil
}

func (s *ViperSource) Priority() int {
	return 0
}

type EnvSource struct {
	prefix string
}

func NewEnvSource(prefix string) *EnvSource {
	return &EnvSource{prefix: prefix}
}

func (s *EnvSource) Load(v *viper.Viper) error {
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		val := parts[1]

		if s.prefix != "" && !strings.HasPrefix(key, s.prefix) {
			continue
		}

		normalizedKey := strings.ToLower(key)
		if s.prefix != "" {
			normalizedKey = strings.TrimPrefix(normalizedKey, s.prefix+"_")
			normalizedKey = strings.ReplaceAll(normalizedKey, "_", ".")
		}

		v.Set(normalizedKey, val)
	}
	return nil
}

func (s *EnvSource) Priority() int {
	return 10
}
