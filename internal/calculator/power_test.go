package calculator

import "testing"

func TestPower(t *testing.T) {
	checkExpressions(t, map[string]float64{"2^3^2": 512, "-2^2": -4, "(-2)^2": 4, "2^-2": 0.25, "2*3^2": 18, "9^0.5": 3, "0^0": 1}, EvaluateOptions{})
	checkErrors(t, "(-1)^0.5", "0^-1", "10^999")
}

func TestSquareRoot(t *testing.T) {
	checkExpressions(t, map[string]float64{"sqrt(9)": 3, "sqrt(0)": 0, "sqrt(4+5)": 3, "sqrt(sqrt(81))": 3, "2+sqrt(16)*3": 14}, EvaluateOptions{})
	checkErrors(t, "sqrt(-1)", "sqrt 9", "sqrt()", "sqrt(1,2)")
}

func TestPowerBoundaries(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"0^2":     0,
		"7^0":     1,
		"(-2)^3":  -8,
		"(-2)^-3": -0.125,
		"-2^-2":   -0.25,
		"2^-2^2":  0.0625,
		"(2^3)^2": 64,
		"4^(1/2)": 2,
	}, EvaluateOptions{})
	checkErrors(t, "0^(-2)", "(-4)^0.5", "(-10)^999")
}

func TestSquareRootBoundaries(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"sqrt(-0)":      0,
		"sqrt(0.25)":    0.5,
		"sqrt(1e-300)":  1e-150,
		"sqrt(1e300)":   1e150,
		"sqrt((3-7)^2)": 4,
		"SQRT(16)":      4,
	}, EvaluateOptions{})
	checkErrors(t, "sqrt(-1e-300)", "sqrt(1e308*10)")
}
