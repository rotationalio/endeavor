package mock

import (
	"fmt"
	"reflect"
)

// MockScanner is a tiny tidal.Scanner test double for deterministic Scan tests.
type MockScanner struct {
	values []any
}

// NewScanner constructs a MockScanner with row values in scan order.
func NewScanner(values ...any) *MockScanner {
	return &MockScanner{values: values}
}

// Scan copies preset values into destinations in order.
func (s *MockScanner) Scan(dest ...any) error {
	if len(dest) != len(s.values) {
		return fmt.Errorf("mock scanner: expected %d destinations, got %d", len(s.values), len(dest))
	}

	for i, out := range dest {
		if scanner, ok := out.(interface{ Scan(any) error }); ok {
			if err := scanner.Scan(s.values[i]); err != nil {
				return fmt.Errorf("mock scanner: destination %d scan: %w", i, err)
			}
			continue
		}

		dv := reflect.ValueOf(out)
		if dv.Kind() != reflect.Pointer || dv.IsNil() {
			return fmt.Errorf("mock scanner: destination %d must be non-nil pointer", i)
		}

		target := dv.Elem()
		value := reflect.ValueOf(s.values[i])
		if !value.IsValid() {
			target.SetZero()
			continue
		}

		if value.Type().AssignableTo(target.Type()) {
			target.Set(value)
			continue
		}

		if value.Type().ConvertibleTo(target.Type()) {
			target.Set(value.Convert(target.Type()))
			continue
		}

		return fmt.Errorf("mock scanner: cannot assign %T to destination %d", s.values[i], i)
	}

	return nil
}
