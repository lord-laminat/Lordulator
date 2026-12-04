package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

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

// Test input capture and the focused widget directly, without layout or drawing.
func unitKey(u *ui, key tcell.Key, r rune) {
	event := u.capture(tcell.NewEventKey(key, r, tcell.ModNone))
	if event != nil {
		u.app.GetFocus().InputHandler()(event, func(p tview.Primitive) { u.app.SetFocus(p) })
	}
}

func TestUnitEditingAtCursor(t *testing.T) {
	u := newUI()
	u.input.SetText("24")
	unitKey(u, tcell.KeyLeft, 0)
	unitPress(t, u, "+")
	if got := u.input.GetText(); got != "2+4" {
		t.Fatalf("insert ignored cursor: %q", got)
	}
	unitPress(t, u, "DEL")
	if got := u.input.GetText(); got != "24" {
		t.Fatalf("DEL ignored cursor: %q", got)
	}
	unitKey(u, tcell.KeyEnd, 0)
	unitPress(t, u, "/")
	unitPress(t, u, "2")
	unitPress(t, u, "=")
	if got := u.result.GetText(false); got != "= 12" {
		t.Fatalf("got %q", got)
	}
	unitKey(u, tcell.KeyHome, 0)
	unitKey(u, tcell.KeyDelete, 0)
	if got := u.input.GetText(); got != "4/2" {
		t.Fatalf("Delete ignored cursor: %q", got)
	}
	if got := u.result.GetText(false); got != "" {
		t.Fatalf("editing retained stale result: %q", got)
	}
	unitPress(t, u, "C")
	unitPress(t, u, "DEL")
	if got := u.input.GetText(); got != "" {
		t.Fatalf("DEL changed empty input: %q", got)
	}
}

func TestUnitRecallAtCursor(t *testing.T) {
	u := newUI()
	u.input.SetText("-3")
	unitPress(t, u, "MS")
	u.input.SetText("2*+1")
	unitKey(u, tcell.KeyHome, 0)
	unitKey(u, tcell.KeyRight, 0)
	unitKey(u, tcell.KeyRight, 0)
	unitPress(t, u, "MR")
	if got := u.input.GetText(); got != "2*(-3)+1" {
		t.Fatalf("recall ignored cursor: %q", got)
	}
	unitPress(t, u, "=")
	if got := u.result.GetText(false); got != "= -5" {
		t.Fatalf("got %q", got)
	}
}

func TestUnitClearPreservesMemoryAndMode(t *testing.T) {
	u := newUI()
	u.input.SetText("9")
	unitPress(t, u, "MS")
	unitPress(t, u, "RAD/DEG")
	u.input.SetText("1+2")
	unitPress(t, u, "=")
	unitPress(t, u, "C")
	if u.input.GetText() != "" || u.result.GetText(false) != "" {
		t.Fatal("C did not clear expression and result")
	}
	if value, stored := u.memory.Value(); value != 9 || !stored {
		t.Fatal("C changed memory")
	}
	if u.options.AngleMode != calculator.Degrees {
		t.Fatal("C changed angle mode")
	}
	if status := u.status.GetText(false); !strings.Contains(status, "DEG") || !strings.Contains(status, "Память: 9") {
		t.Fatalf("C changed status: %q", status)
	}
}

func TestUnitFocusNavigation(t *testing.T) {
	cases := []struct {
		name, from, to string
		key            tcell.Key
	}{
		{"tab-from-input", "input", "MC", tcell.KeyTab},
		{"shift-tab-to-input", "MC", "input", tcell.KeyBacktab},
		{"shift-tab-wrap", "input", "EXIT", tcell.KeyBacktab},
		{"tab-wrap", "EXIT", "input", tcell.KeyTab},
		{"down-from-input", "input", "MC", tcell.KeyDown},
		{"up-from-input", "input", "EXIT", tcell.KeyUp},
		{"right", "MC", "MR", tcell.KeyRight},
		{"left", "MR", "MC", tcell.KeyLeft},
		{"down-row", "MC", "sin", tcell.KeyDown},
		{"up-row", "sin", "MC", tcell.KeyUp},
		{"left-to-input", "MC", "input", tcell.KeyLeft},
		{"right-wrap", "EXIT", "input", tcell.KeyRight},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUI()
			var from, to tview.Primitive = u.input, u.input
			if tc.from != "input" {
				from = u.buttons[tc.from]
			}
			if tc.to != "input" {
				to = u.buttons[tc.to]
			}
			u.app.SetFocus(from)
			unitKey(u, tc.key, 0)
			if u.app.GetFocus() != to {
				t.Fatalf("%s did not move %s -> %s", tc.name, tc.from, tc.to)
			}
			if u.input.GetText() != "" {
				t.Fatal("navigation changed input")
			}
		})
	}
}

func TestUnitTypingFromButtonFocus(t *testing.T) {
	cases := []struct {
		name, initial, want string
		key                 tcell.Key
		r                   rune
		home                bool
	}{
		{"type", "1", "12", tcell.KeyRune, '2', false},
		{"backspace", "12", "1", tcell.KeyBackspace, 0, false},
		{"backspace2", "12", "1", tcell.KeyBackspace2, 0, false},
		{"delete", "12", "2", tcell.KeyDelete, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUI()
			u.input.SetText(tc.initial)
			if tc.home {
				unitKey(u, tcell.KeyHome, 0)
			}
			u.app.SetFocus(u.buttons["MC"])
			unitKey(u, tc.key, tc.r)
			if u.app.GetFocus() != u.input || u.input.GetText() != tc.want {
				t.Fatalf("input = %q, want %q; input focus = %t", u.input.GetText(), tc.want, u.app.GetFocus() == u.input)
			}
		})
	}
}

func TestUnitEnterActivatesFocusedButton(t *testing.T) {
	for label, want := range map[string]string{"7": "7", "sin": "sin(", "pi": "pi", "MR": "(0)"} {
		t.Run(label, func(t *testing.T) {
			u := newUI()
			u.app.SetFocus(u.buttons[label])
			unitKey(u, tcell.KeyEnter, 0)
			if got := u.input.GetText(); got != want {
				t.Fatalf("activated wrong button: got %q, want %q", got, want)
			}
			if u.app.GetFocus() != u.input {
				t.Fatal("button activation did not return to input")
			}
		})
	}
}

func TestUnitEqualsKeyAndEnter(t *testing.T) {
	for _, fromButton := range []bool{false, true} {
		u := newUI()
		u.input.SetText("2+3")
		if fromButton {
			u.app.SetFocus(u.buttons["MC"])
		}
		unitKey(u, tcell.KeyRune, '=')
		if got := u.result.GetText(false); got != "= 5" {
			t.Fatalf("equals key: %q", got)
		}
		if u.input.GetText() != "2+3" {
			t.Fatal("equals key was inserted into expression")
		}
	}
	u := newUI()
	u.input.SetText("8/2")
	unitKey(u, tcell.KeyEnter, 0)
	if got := u.result.GetText(false); got != "= 4" {
		t.Fatalf("Enter: %q", got)
	}
}

func TestUnitEscapeAndFocusRecovery(t *testing.T) {
	u := newUI()
	u.input.SetText("4")
	unitPress(t, u, "MS")
	unitPress(t, u, "=")
	u.app.SetFocus(u.buttons["sin"])
	unitKey(u, tcell.KeyEscape, 0)
	if u.input.GetText() != "" || u.result.GetText(false) != "" || u.app.GetFocus() != u.input {
		t.Fatal("Escape did not clear and return to input")
	}
	if value, stored := u.memory.Value(); value != 4 || !stored {
		t.Fatal("Escape changed memory")
	}
	u.app.SetFocus(nil)
	unitKey(u, tcell.KeyTab, 0)
	if u.app.GetFocus() != u.input {
		t.Fatal("Tab did not recover missing focus")
	}
}
