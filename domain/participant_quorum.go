package domain

import (
	"reflect"
)

func (r *Round) participantWeightField(elem reflect.Value) int {
	weightField := elem.FieldByName("Weight")
	if !weightField.IsValid() || !weightField.CanInt() {
		weightField = elem.FieldByName("QuorumWeight")
	}
	if weightField.IsValid() && weightField.CanInt() {
		return int(weightField.Int())
	}
	return 0
}

func (r *Round) TotalParticipantWeight() int {
	if r == nil {
		return 0
	}
	v := reflect.ValueOf(r).Elem()
	f := v.FieldByName("Participants")
	if !f.IsValid() || (f.Kind() != reflect.Slice && f.Kind() != reflect.Array) {
		return 0
	}
	total := 0
	for i := 0; i < f.Len(); i++ {
		elem := f.Index(i)
		if elem.Kind() == reflect.Ptr {
			if elem.IsNil() {
				continue
			}
			elem = elem.Elem()
		}
		if elem.Kind() != reflect.Struct {
			continue
		}
		total += r.participantWeightField(elem)
	}
	return total
}

func (r *Round) ParticipantWeight(participantID string) int {
	if r == nil || participantID == "" {
		return 0
	}
	v := reflect.ValueOf(r).Elem()
	f := v.FieldByName("Participants")
	if !f.IsValid() || (f.Kind() != reflect.Slice && f.Kind() != reflect.Array) {
		return 0
	}
	for i := 0; i < f.Len(); i++ {
		elem := f.Index(i)
		if elem.Kind() == reflect.Ptr {
			if elem.IsNil() {
				continue
			}
			elem = elem.Elem()
		}
		if elem.Kind() != reflect.Struct {
			continue
		}
		idField := elem.FieldByName("ParticipantID")
		if idField.IsValid() && idField.Kind() == reflect.String && idField.String() == participantID {
			return r.participantWeightField(elem)
		}
	}
	return 0
}

func (r *Round) QuorumRequirement() int {
	total := r.TotalParticipantWeight()
	if total <= 0 {
		return 0
	}
	return total/2 + 1
}

func (r *Round) HasQuorum(approvedWeight int) bool {
	requirement := r.QuorumRequirement()
	if requirement <= 0 {
		return false
	}
	return approvedWeight >= requirement
}
