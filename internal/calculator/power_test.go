package calculator

import "testing"

func TestPower(t *testing.T) {
	checkExpressions(t, map[string]float64{"2^3^2": 512, "-2^2": -4, "(-2)^2": 4, "2^-2": 0.25, "2*3^2": 18, "9^0.5": 3, "0^0": 1}, EvaluateOptions{})
	checkErrors(t, "(-1)^0.5", "0^-1", "10^999")
}
