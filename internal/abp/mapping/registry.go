package mapping

import (
	"reflect"
	"sync"
)

type MapperRegistry struct {
	mappers map[string]MappingFunc
	mu      sync.RWMutex
}

type MappingFunc func(src, dst any) error

func NewMapperRegistry() *MapperRegistry {
	return &MapperRegistry{
		mappers: make(map[string]MappingFunc),
	}
}

func (r *MapperRegistry) Register(srcType, dstType reflect.Type, fn MappingFunc) {
	key := typeKey(srcType, dstType)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mappers[key] = fn
}

func (r *MapperRegistry) RegisterSimple(srcTypeName, dstTypeName string, fn MappingFunc) {
	key := srcTypeName + "->" + dstTypeName
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mappers[key] = fn
}

func (r *MapperRegistry) Get(srcType, dstType reflect.Type) (MappingFunc, bool) {
	key := typeKey(srcType, dstType)
	r.mu.RLock()
	defer r.mu.RUnlock()
	fn, ok := r.mappers[key]
	return fn, ok
}

func (r *MapperRegistry) AutoRegister() {
	r.mu.Lock()
	defer r.mu.Unlock()
}

func typeKey(src, dst reflect.Type) string {
	return src.String() + "->" + dst.String()
}
