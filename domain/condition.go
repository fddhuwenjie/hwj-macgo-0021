package domain

type Condition struct {
	ID       string
	Text     string
	Required bool
}

func NewCondition(id, text string, required bool) Condition {
	return Condition{ID: id, Text: text, Required: required}
}

func (c Condition) Valid() bool {
	return c.ID != "" && c.Text != ""
}

func CloneConditions(in []Condition) []Condition {
	out := make([]Condition, len(in))
	copy(out, in)
	return out
}
