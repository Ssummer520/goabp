package domain

import "reflect"

type ValueObject interface {
	Equals(other any) bool
}

type ValueObjectBase struct{}

func (v *ValueObjectBase) Equals(other any) bool {
	if other == nil {
		return false
	}
	return reflect.ValueOf(v).Pointer() == reflect.ValueOf(other).Pointer()
}
