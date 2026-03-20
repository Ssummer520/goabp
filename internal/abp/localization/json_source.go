package localization

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type LocalizationSource interface {
	Name() string
	GetString(key, lang string) string
	GetStrings(lang string) map[string]string
}

type JSONSource struct {
	name  string
	langs map[string]map[string]string
	mu    sync.RWMutex
}

func NewJSONSource(name, basePath string) (*JSONSource, error) {
	src := &JSONSource{name: name, langs: make(map[string]map[string]string)}

	files, err := os.ReadDir(basePath)
	if err != nil {
		return src, nil
	}

	for _, f := range files {
		if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		lang := trimExt(f.Name())
		if err := src.loadFile(filepath.Join(basePath, f.Name()), lang); err != nil {
			return nil, err
		}
	}

	return src, nil
}

func (s *JSONSource) loadFile(path, lang string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	s.languages()[lang] = m
	return nil
}

func (s *JSONSource) languages() map[string]map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.langs
}

func (s *JSONSource) Name() string { return s.name }

func (s *JSONSource) GetString(key, lang string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if langs, ok := s.langs[lang]; ok {
		if v, ok := langs[key]; ok {
			return v
		}
	}
	if langs, ok := s.langs["en-US"]; ok {
		if v, ok := langs[key]; ok {
			return v
		}
	}
	return key
}

func (s *JSONSource) GetStrings(lang string) map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if m, ok := s.langs[lang]; ok {
		return m
	}
	if m, ok := s.langs["en-US"]; ok {
		return m
	}
	return make(map[string]string)
}

func trimExt(name string) string {
	for i := len(name) - 1; i >= 0 && name[i] != '.'; i-- {
		if name[i] == '.' {
			return name[:i]
		}
	}
	return name
}
