package calculator

import "testing"

func TestMemoryLifecycle(t *testing.T) {
	var m Memory
	options := EvaluateOptions{}
	if value, stored := m.Value(); value != 0 || stored || m.Recall() != "(0)" {
		t.Fatal("memory must start clear")
	}
	if err := m.Store("2+3", options); err != nil {
		t.Fatal(err)
	}
	if err := m.Add("7", options); err != nil {
		t.Fatal(err)
	}
	if err := m.Subtract("20", options); err != nil {
		t.Fatal(err)
	}
	if got := m.Recall(); got != "(-8)" {
		t.Fatalf("got %s", got)
	}
	checkExpressions(t, map[string]float64{"2*" + m.Recall(): -16}, options)
	if err := m.Store("0", options); err != nil {
		t.Fatal(err)
	}
	if value, stored := m.Value(); value != 0 || !stored {
		t.Fatal("stored zero lost")
	}
	m.Clear()
	if _, stored := m.Value(); stored {
		t.Fatal("MC did not clear")
	}
	if err := m.Add("sin(90)", EvaluateOptions{AngleMode: Degrees}); err != nil {
		t.Fatal(err)
	}
	if value, _ := m.Value(); value != 1 {
		t.Fatal("memory ignored angle mode")
	}
}

func TestMemoryErrorsPreserveValue(t *testing.T) {
	var m Memory
	options := EvaluateOptions{}
	if err := m.Store("1e308", options); err != nil {
		t.Fatal(err)
	}
	for _, operation := range []func(string, EvaluateOptions) error{m.Store, m.Add, m.Subtract} {
		if err := operation("1/0", options); err == nil {
			t.Fatal("invalid expression accepted")
		}
		if value, stored := m.Value(); value != 1e308 || !stored {
			t.Fatal("memory changed after failure")
		}
	}
	if err := m.Add("1e308", options); err == nil {
		t.Fatal("memory overflow accepted")
	}
	if value, _ := m.Value(); value != 1e308 {
		t.Fatal("overflow changed memory")
	}
}
