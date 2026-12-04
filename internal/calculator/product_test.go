package calculator

import "testing"

func TestMultiplication(t *testing.T) {
	checkExpressions(t, map[string]float64{"2+3*4": 14, "(2+3)*4": 20, "-2*3": -6, "1.5*2": 3}, EvaluateOptions{})
	checkErrors(t, "1e308*10")
}
