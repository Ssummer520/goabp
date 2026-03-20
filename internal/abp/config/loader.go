package config

import "github.com/spf13/viper"

type ConfigSource interface {
	Load(v *viper.Viper) error
	Priority() int
}

type Loader struct {
	sources []ConfigSource
}

func NewLoader() *Loader {
	return &Loader{}
}

func (l *Loader) AddSource(source ConfigSource) {
	l.sources = append(l.sources, source)
}

func (l *Loader) Load(config *AppConfig) error {
	v := viper.New()

	for _, s := range l.sources {
		if err := s.Load(v); err != nil {
			return err
		}
	}

	return v.Unmarshal(config)
}

func (l *Loader) LoadFromFile(config *AppConfig, path, name, ext string) error {
	v := viper.New()
	v.SetConfigFile(path + "/" + name + "." + ext)
	v.SetConfigType(ext)
	return v.Unmarshal(config)
}
