package domain

import "time"

type Participant struct {
	Entity
	Name   string
	Role   string
	Active bool
}

func NewParticipant(id, name, role string, now time.Time) (*Participant, error) {
	if id == "" || name == "" {
		return nil, ErrInvalidArgument
	}
	return &Participant{
		Entity: Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		Name:   name,
		Role:   role,
		Active: true,
	}, nil
}

func (p *Participant) Deactivate(now time.Time) {
	if p == nil {
		return
	}
	p.Active = false
	p.UpdatedAt = now
	p.Version++
}

func (p *Participant) DeepCopy() *Participant {
	if p == nil {
		return nil
	}
	cp := *p
	return &cp
}
