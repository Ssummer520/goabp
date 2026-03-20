package domain

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
)

type ChangeLogEntry struct {
	PropertyName string      `json:"propertyName"`
	OldValue     interface{} `json:"oldValue"`
	NewValue     interface{} `json:"newValue"`
}

type ObjectComparator struct{}

func NewObjectComparator() *ObjectComparator {
	return &ObjectComparator{}
}

func (c *ObjectComparator) Compare(a, b any) []ChangeLogEntry {
	var changes []ChangeLogEntry
	va := reflect.ValueOf(a).Elem()
	vb := reflect.ValueOf(b).Elem()

	if va.Type() != vb.Type() {
		return nil
	}

	for i := 0; i < va.NumField(); i++ {
		field := va.Type().Field(i)
		if field.PkgPath != "" {
			continue
		}

		fieldA := va.Field(i)
		fieldB := vb.Field(i)

		if !reflect.DeepEqual(fieldA.Interface(), fieldB.Interface()) {
			changes = append(changes, ChangeLogEntry{
				PropertyName: field.Name,
				OldValue:     fieldA.Interface(),
				NewValue:     fieldB.Interface(),
			})
		}
	}

	return changes
}

func (c *ObjectComparator) HasChanges(a, b any) bool {
	return len(c.Compare(a, b)) > 0
}

func FormatChanges(changes []ChangeLogEntry) string {
	if len(changes) == 0 {
		return ""
	}
	var buf bytes.Buffer
	for _, ch := range changes {
		buf.WriteString(fmt.Sprintf("[%s] %v -> %v; ", ch.PropertyName, ch.OldValue, ch.NewValue))
	}
	return strings.TrimSpace(buf.String())
}
