package calculator

import "testing"

func TestMultiplication(t *testing.T) {
	checkExpressions(t, map[string]float64{"2+3*4": 14, "(2+3)*4": 20, "-2*3": -6, "1.5*2": 3}, EvaluateOptions{})
	checkErrors(t, "1e308*10")
}

func TestDivision(t *testing.T) {
	checkExpressions(t, map[string]float64{"8/2/2": 2, "2+9/3": 5, "-9/2": -4.5, "12/(1+2)": 4}, EvaluateOptions{})
	checkErrors(t, "1/0", "0/0", "1/(2-2)")
}
