package calculator

import "testing"

func TestSine(t *testing.T) {
	checkExpressions(t, map[string]float64{"sin(pi/2)": 1, "sin(0)": 0, "sin(-pi/2)": -1}, EvaluateOptions{})
	checkExpressions(t, map[string]float64{"sin(90)": 1, "sin(-90)": -1, "sin(450)": 1}, EvaluateOptions{AngleMode: Degrees})
}

func TestCosine(t *testing.T) {
	checkExpressions(t, map[string]float64{"cos(0)": 1, "cos(pi)": -1, "sin(pi/2)+cos(0)": 2}, EvaluateOptions{})
	checkExpressions(t, map[string]float64{"cos(180)": -1, "cos(360)": 1, "cos(-180)": -1}, EvaluateOptions{AngleMode: Degrees})
	checkErrors(t, "cos()", "sin(1/0)")
}
