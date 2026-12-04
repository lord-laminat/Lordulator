package calculator

import "testing"

func TestSine(t *testing.T) {
	checkExpressions(t, map[string]float64{"sin(pi/2)": 1, "sin(0)": 0, "sin(-pi/2)": -1}, EvaluateOptions{})
	checkExpressions(t, map[string]float64{"sin(90)": 1, "sin(-90)": -1, "sin(450)": 1}, EvaluateOptions{AngleMode: Degrees})
}
