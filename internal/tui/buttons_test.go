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
