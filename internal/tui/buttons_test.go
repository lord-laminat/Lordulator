package tui

import "testing"

func TestScientificButtonsAfterMerge(t *testing.T) {
	u := newUI()
	for _, label := range []string{"sin", "cos", "RAD/DEG", "floor", "ceil"} {
		if _, ok := u.buttons[label]; !ok {
			t.Fatalf("missing button %s", label)
		}
	}
	u.input.SetText("floor(sin(pi/2))+ceil(cos(0))")
	u.calculate()
	if got := u.result.GetText(false); got != "= 2" {
		t.Fatalf("got %q", got)
	}
}

func TestMemoryButtons(t *testing.T) {
	u := newUI()
	u.input.SetText("-2-3")
	u.press(buttonSpec{label: "MS"})
	u.press(buttonSpec{label: "C"})
	u.press(buttonSpec{label: "MR"})
	if got := u.input.GetText(); got != "(-5)" {
		t.Fatalf("got %q", got)
	}
	u.calculate()
	if got := u.result.GetText(false); got != "= -5" {
		t.Fatalf("got %q", got)
	}
	u.input.SetText("1/0")
	u.press(buttonSpec{label: "M+"})
	if value, _ := u.memory.Value(); value != -5 {
		t.Fatal("failed operation changed memory")
	}
	u.press(buttonSpec{label: "MC"})
	if _, stored := u.memory.Value(); stored {
		t.Fatal("MC failed")
	}
}
