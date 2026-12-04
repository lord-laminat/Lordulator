package calculator

import (
	"strings"
	"testing"
)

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

func requireMemory(t *testing.T, m *Memory, want float64, stored bool) {
	t.Helper()
	value, gotStored := m.Value()
	if value != want || gotStored != stored {
		t.Fatalf("memory = (%g, %t), want (%g, %t)", value, gotStored, want, stored)
	}
}

func TestMemoryAccumulatesFromEmpty(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		var m Memory
		if err := m.Add("3.5", EvaluateOptions{}); err != nil {
			t.Fatal(err)
		}
		requireMemory(t, &m, 3.5, true)
	})
	t.Run("subtract", func(t *testing.T) {
		var m Memory
		if err := m.Subtract("2.5", EvaluateOptions{}); err != nil {
			t.Fatal(err)
		}
		requireMemory(t, &m, -2.5, true)
	})
}

func TestMemoryReplacementAndRepeatedClear(t *testing.T) {
	var m Memory
	for _, expression := range []string{"17", "0"} {
		if err := m.Store(expression, EvaluateOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	requireMemory(t, &m, 0, true)
	m.Clear()
	m.Clear()
	requireMemory(t, &m, 0, false)
	if m.Recall() != "(0)" {
		t.Fatalf("cleared recall = %q", m.Recall())
	}
	if err := m.Add("2", EvaluateOptions{}); err != nil {
		t.Fatal(err)
	}
	requireMemory(t, &m, 2, true)
}

func TestMemoryInstancesAreIndependent(t *testing.T) {
	var first, second Memory
	if err := first.Store("2", EvaluateOptions{}); err != nil {
		t.Fatal(err)
	}
	requireMemory(t, &second, 0, false)
	if err := second.Store("7", EvaluateOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := first.Add("3", EvaluateOptions{}); err != nil {
		t.Fatal(err)
	}
	requireMemory(t, &second, 7, true)
	second.Clear()
	requireMemory(t, &first, 5, true)
}

func TestMemoryRecallInExpressions(t *testing.T) {
	cases := []struct {
		expression string
		doubled    float64
	}{
		{"-7.5", -15}, {"0.125", 0.25}, {"1e100", 2e100}, {"-1e-100", -2e-100},
	}
	for _, tc := range cases {
		t.Run(tc.expression, func(t *testing.T) {
			var m Memory
			if err := m.Store(tc.expression, EvaluateOptions{}); err != nil {
				t.Fatal(err)
			}
			value, _ := m.Value()
			recalled := m.Recall()
			if !strings.HasPrefix(recalled, "(") || !strings.HasSuffix(recalled, ")") {
				t.Fatalf("recall must be parenthesized: %q", recalled)
			}
			got, err := Evaluate(recalled, EvaluateOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if got != value {
				t.Fatalf("recall changed value: %g != %g", got, value)
			}
			checkExpressions(t, map[string]float64{"2*" + recalled: tc.doubled}, EvaluateOptions{})
			requireMemory(t, &m, value, true)
		})
	}
}

func TestMemoryFailuresPreserveState(t *testing.T) {
	states := []struct {
		name, expression string
		value            float64
		stored           bool
	}{
		{"empty", "", 0, false}, {"stored-zero", "0", 0, true}, {"negative", "-4.5", -4.5, true},
	}
	failures := []struct {
		name, expression string
		options          EvaluateOptions
	}{
		{"division-by-zero", "1/0", EvaluateOptions{}},
		{"domain", "sqrt(-1)", EvaluateOptions{}},
		{"syntax", "(2+", EvaluateOptions{}},
		{"unknown-function", "unknown(1)", EvaluateOptions{}},
		{"overflow", "1e308*10", EvaluateOptions{}},
		{"invalid-mode", "1", EvaluateOptions{AngleMode: 255}},
	}
	for _, state := range states {
		for _, operation := range []string{"store", "add", "subtract"} {
			for _, failure := range failures {
				t.Run(state.name+"/"+operation+"/"+failure.name, func(t *testing.T) {
					var m Memory
					if state.stored {
						if err := m.Store(state.expression, EvaluateOptions{}); err != nil {
							t.Fatal(err)
						}
					}
					before := m.Recall()
					methods := map[string]func(string, EvaluateOptions) error{"store": m.Store, "add": m.Add, "subtract": m.Subtract}
					if err := methods[operation](failure.expression, failure.options); err == nil {
						t.Fatal("invalid update succeeded")
					}
					requireMemory(t, &m, state.value, state.stored)
					if got := m.Recall(); got != before {
						t.Fatalf("recall changed after failure: %q != %q", got, before)
					}
				})
			}
		}
	}
}

func TestMemoryAccumulationOverflowAndRecovery(t *testing.T) {
	cases := []struct {
		name, initial string
		value         float64
		subtract      bool
	}{
		{"positive-overflow", "1e308", 1e308, false},
		{"negative-overflow", "-1e308", -1e308, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m Memory
			if err := m.Store(tc.initial, EvaluateOptions{}); err != nil {
				t.Fatal(err)
			}
			operation := m.Add
			if tc.subtract {
				operation = m.Subtract
			}
			if err := operation("1e308", EvaluateOptions{}); err == nil {
				t.Fatal("overflow accepted")
			}
			requireMemory(t, &m, tc.value, true)
			if err := m.Store("7", EvaluateOptions{}); err != nil {
				t.Fatal(err)
			}
			requireMemory(t, &m, 7, true)
		})
	}
}
