package mapping

import (
	"github.com/mitchellh/mapstructure"
)

type ObjectMapper interface {
	Map(src, dst any) error
	MapSimple(src any, dstType any) (any, error)
}

type MapStructMapper struct {
	config *mapstructure.DecoderConfig
}

func NewMapStructMapper(tagName string) *MapStructMapper {
	return &MapStructMapper{
		config: &mapstructure.DecoderConfig{
			TagName: tagName,
		},
	}
}

func (m *MapStructMapper) Map(src, dst any) error {
	cfg := &mapstructure.DecoderConfig{
		Result:  dst,
		TagName: "json",
	}
	decoder, err := mapstructure.NewDecoder(cfg)
	if err != nil {
		return err
	}
	return decoder.Decode(src)
}

func (m *MapStructMapper) MapSimple(src any, dstType any) (any, error) {
	data, err := toMap(src)
	if err != nil {
		return nil, err
	}

	cfg := &mapstructure.DecoderConfig{
		Result:  dstType,
		TagName: "json",
	}
	decoder, err := mapstructure.NewDecoder(cfg)
	if err != nil {
		return nil, err
	}
	if err := decoder.Decode(data); err != nil {
		return nil, err
	}
	return dstType, nil
}

func toMap(src any) (map[string]any, error) {
	switch v := src.(type) {
	case map[string]any:
		return v, nil
	default:
		return nil, nil
	}
}

func Map[T any](src any) (T, error) {
	var zero T
	mapper := NewMapStructMapper("json")
	out := new(T)
	if err := mapper.Map(src, out); err != nil {
		return zero, err
	}
	return *out, nil
}
