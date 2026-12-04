package tui

import (
	"strings"
	"testing"

	"github.com/lord-laminat/Lordulator/internal/calculator"
)

// Unit tests construct widgets only: no screen, application Run, or event loop.
func unitPress(t *testing.T, u *ui, label string) {
	t.Helper()
	for _, spec := range allButtons() {
		if spec.label == label {
			u.press(spec)
			return
		}
	}
	t.Fatalf("unknown keypad button %q", label)
}

func TestUnitKeypadCalculations(t *testing.T) {
	cases := []struct {
		name    string
		buttons []string
		want    string
	}{
		{"addition", []string{"1", "2", "+", "3", "="}, "= 15"},
		{"subtraction", []string{"7", "-", "9", "="}, "= -2"},
		{"multiplication", []string{"1", ".", "5", "*", "2", "="}, "= 3"},
		{"division", []string{"7", "/", "2", "="}, "= 3.5"},
		{"remainder", []string{"-", "7", "%", "3", "="}, "= -1"},
		{"power", []string{"2", "^", "3", "="}, "= 8"},
		{"square-root", []string{"sqrt", "9", ")", "="}, "= 3"},
		{"sine", []string{"sin", "pi", "/", "2", ")", "="}, "= 1"},
		{"cosine", []string{"cos", "0", ")", "="}, "= 1"},
		{"floor", []string{"floor", "-", "1", ".", "2", ")", "="}, "= -2"},
		{"ceil", []string{"ceil", "-", "1", ".", "2", ")", "="}, "= -1"},
		{"parentheses", []string{"(", "2", "+", "3", ")", "*", "4", "="}, "= 20"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUI()
			for _, label := range tc.buttons {
				unitPress(t, u, label)
			}
			if got := u.result.GetText(false); got != tc.want {
				t.Fatalf("result = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnitCalculateFormatting(t *testing.T) {
	for expression, want := range map[string]string{"-0": "= 0", "1/8": "= 0.125", "1e100": "= 1e+100"} {
		t.Run(expression, func(t *testing.T) {
			u := newUI()
			u.input.SetText(expression)
			u.calculate()
			if got := u.result.GetText(false); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
			if u.input.GetText() != expression {
				t.Fatal("calculation changed the input")
			}
		})
	}
}

func TestUnitCalculateErrorRecovery(t *testing.T) {
	for _, expression := range []string{"1/0", "sqrt(-1)", "2+", "1e308*10"} {
		t.Run(expression, func(t *testing.T) {
			u := newUI()
			u.input.SetText("2+3")
			unitPress(t, u, "=")
			u.input.SetText(expression)
			if got := u.result.GetText(false); got != "" {
				t.Fatalf("old result remained after edit: %q", got)
			}
			unitPress(t, u, "=")
			if got := u.result.GetText(false); !strings.HasPrefix(got, "Ошибка: ") || len(got) <= len("Ошибка: ") {
				t.Fatalf("missing error message: %q", got)
			}
			if u.input.GetText() != expression {
				t.Fatal("error changed the input")
			}
			u.input.SetText("7-2")
			unitPress(t, u, "=")
			if got := u.result.GetText(false); got != "= 5" {
				t.Fatalf("did not recover: %q", got)
			}
		})
	}
}

func TestUnitAngleModeButton(t *testing.T) {
	u := newUI()
	if u.options.AngleMode != calculator.Radians || !strings.Contains(u.status.GetText(false), "RAD") {
		t.Fatal("default mode must be RAD")
	}
	u.input.SetText("2")
	unitPress(t, u, "MS")
	u.input.SetText("sin(90)")
	unitPress(t, u, "RAD/DEG")
	if u.options.AngleMode != calculator.Degrees || !strings.Contains(u.status.GetText(false), "DEG") {
		t.Fatal("mode did not switch to DEG")
	}
	if u.result.GetText(false) != "" || u.input.GetText() != "sin(90)" {
		t.Fatal("mode switch should clear result and preserve input")
	}
	unitPress(t, u, "=")
	if got := u.result.GetText(false); got != "= 1" {
		t.Fatalf("DEG result: %q", got)
	}
	unitPress(t, u, "RAD/DEG")
	if u.options.AngleMode != calculator.Radians || !strings.Contains(u.status.GetText(false), "RAD") {
		t.Fatal("mode did not switch back to RAD")
	}
	if u.result.GetText(false) != "" {
		t.Fatal("old result remained after mode switch")
	}
	if value, stored := u.memory.Value(); value != 2 || !stored {
		t.Fatal("mode switch changed memory")
	}
	u.input.SetText("sin(pi/2)")
	unitPress(t, u, "=")
	if got := u.result.GetText(false); got != "= 1" {
		t.Fatalf("RAD result: %q", got)
	}
}

func TestUnitMemoryButtonsAndIndicator(t *testing.T) {
	u := newUI()
	steps := []struct {
		expression, button string
		want               float64
		indicator          string
	}{
		{"2", "MS", 2, "2"}, {"3", "M+", 5, "5"}, {"1", "M-", 4, "4"}, {"0", "MS", 0, "0"},
	}
	for _, step := range steps {
		u.input.SetText(step.expression)
		unitPress(t, u, step.button)
		if value, stored := u.memory.Value(); value != step.want || !stored {
			t.Fatalf("%s: memory = (%g,%t)", step.button, value, stored)
		}
		if !strings.Contains(u.status.GetText(false), "Память: "+step.indicator) {
			t.Fatalf("wrong indicator: %q", u.status.GetText(false))
		}
	}
	unitPress(t, u, "C")
	unitPress(t, u, "MR")
	if got := u.input.GetText(); got != "(0)" {
		t.Fatalf("stored zero recall: %q", got)
	}
	unitPress(t, u, "MC")
	if _, stored := u.memory.Value(); stored {
		t.Fatal("MC did not clear memory")
	}
	if !strings.Contains(u.status.GetText(false), "Память: —") {
		t.Fatal("empty memory indicator missing")
	}
}

func TestUnitMemoryButtonsUseAngleMode(t *testing.T) {
	u := newUI()
	unitPress(t, u, "RAD/DEG")
	u.input.SetText("sin(90)")
	for _, label := range []string{"MS", "M+", "M-"} {
		unitPress(t, u, label)
	}
	if value, stored := u.memory.Value(); value != 1 || !stored {
		t.Fatalf("memory ignored DEG: (%g,%t)", value, stored)
	}
}

func TestUnitMemoryButtonErrors(t *testing.T) {
	for _, label := range []string{"MS", "M+", "M-"} {
		t.Run(label, func(t *testing.T) {
			u := newUI()
			u.input.SetText("5")
			unitPress(t, u, "MS")
			u.input.SetText("1/0")
			unitPress(t, u, label)
			if value, stored := u.memory.Value(); value != 5 || !stored {
				t.Fatal("error changed memory")
			}
			if got := u.result.GetText(false); !strings.HasPrefix(got, "Ошибка: ") {
				t.Fatalf("missing error: %q", got)
			}
			if !strings.Contains(u.status.GetText(false), "Память: 5") {
				t.Fatal("error changed indicator")
			}
		})
	}
}
