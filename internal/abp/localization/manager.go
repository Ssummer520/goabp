package localization

import (
	"fmt"
	"regexp"
	"strings"
)

type LocalizationManager struct {
	defaultLang string
	sources     map[string]LocalizationSource
}

func NewLocalizationManager(defaultLang string) *LocalizationManager {
	return &LocalizationManager{
		defaultLang: defaultLang,
		sources:     make(map[string]LocalizationSource),
	}
}

func (m *LocalizationManager) AddSource(src LocalizationSource) {
	m.sources[src.Name()] = src
}

func (m *LocalizationManager) GetString(source, key, lang string) string {
	if src, ok := m.sources[source]; ok {
		return src.GetString(key, lang)
	}
	return key
}

func (m *LocalizationManager) GetStringOrDefault(lang, default_ string) string {
	parts := strings.SplitN(default_, ":", 2)
	if len(parts) != 2 {
		return default_
	}
	return m.GetString(parts[0], parts[1], lang)
}

func (m *LocalizationManager) Format(source, key, lang string, args ...any) string {
	tmpl := m.GetString(source, key, lang)
	if len(args) == 0 || tmpl == key {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

func (m *LocalizationManager) FormatDefault(lang, tmpl string, args ...any) string {
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

func (m *LocalizationManager) GetAllStrings(lang string) map[string]string {
	result := make(map[string]string)
	for _, src := range m.sources {
		for k, v := range src.GetStrings(lang) {
			result[k] = v
		}
	}
	return result
}

func (m *LocalizationManager) DefaultLanguage() string {
	return m.defaultLang
}

func Interpolate(template string, params map[string]string) string {
	re := regexp.MustCompile(`\{(\w+)\}`)
	return re.ReplaceAllStringFunc(template, func(match string) string {
		key := match[1 : len(match)-1]
		if v, ok := params[key]; ok {
			return v
		}
		return match
	})
}
