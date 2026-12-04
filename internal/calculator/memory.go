package calculator

import "strconv"

// Memory retains one finite number for the lifetime of the calculator.
// A stored zero is distinct from a cleared memory slot.
type Memory struct {
	value  float64
	stored bool
}

func (m *Memory) Value() (float64, bool) { return m.value, m.stored }
func (m *Memory) Clear()                 { *m = Memory{} }

// Recall returns a parenthesized literal safe to insert into an expression.
func (m *Memory) Recall() string {
	return "(" + strconv.FormatFloat(m.value, 'g', -1, 64) + ")"
}

func (m *Memory) Store(expression string, options EvaluateOptions) error {
	return m.update(expression, options, func(_, value float64) float64 { return value })
}

func (m *Memory) Add(expression string, options EvaluateOptions) error {
	return m.update(expression, options, func(current, value float64) float64 { return current + value })
}

func (m *Memory) Subtract(expression string, options EvaluateOptions) error {
	return m.update(expression, options, func(current, value float64) float64 { return current - value })
}

func (m *Memory) update(expression string, options EvaluateOptions, combine func(float64, float64) float64) error {
	value, err := Evaluate(expression, options)
	if err != nil {
		return err
	}
	value, err = finite(combine(m.value, value))
	if err != nil {
		return err
	}
	m.value, m.stored = value, true
	return nil
}
