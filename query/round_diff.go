package query

import (
	"fmt"
	"reflect"

	"hwj-macgo-0021/domain"
)

type RoundDiffEntry struct {
	Field    string
	OldValue string
	NewValue string
}

func DiffRounds(base, next *domain.Round) []RoundDiffEntry {
	if base == nil || next == nil {
		return nil
	}
	bv := reflect.ValueOf(*base)
	nv := reflect.ValueOf(*next)
	tt := bv.Type()
	out := make([]RoundDiffEntry, 0, tt.NumField())
	for i := 0; i < tt.NumField(); i++ {
		sf := tt.Field(i)
		if !sf.IsExported() {
			continue
		}
		if sf.Name == "Decisions" {
			continue
		}
		bField := bv.Field(i)
		nField := nv.Field(i)
		if !bField.CanInterface() || !nField.CanInterface() {
			continue
		}
		bVal := bField.Interface()
		nVal := nField.Interface()
		if !reflect.DeepEqual(bVal, nVal) {
			out = append(out, RoundDiffEntry{
				Field:    sf.Name,
				OldValue: fmt.Sprintf("%v", bVal),
				NewValue: fmt.Sprintf("%v", nVal),
			})
		}
	}
	return out
}
