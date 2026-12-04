package calculator

import "testing"

func TestFloor(t *testing.T) {
	checkExpressions(t, map[string]float64{"floor(1.9)": 1, "floor(-1.1)": -2, "floor(2)": 2, "floor(0)": 0}, EvaluateOptions{})
}

func TestCeil(t *testing.T) {
	checkExpressions(t, map[string]float64{"ceil(1.1)": 2, "ceil(-1.9)": -1, "ceil(2)": 2, "ceil(0)": 0, "ceil(floor(1.5)+0.5)": 2}, EvaluateOptions{})
}

func TestRoundingAroundIntegers(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"floor(2.0001)":     2,
		"floor(1.9999)":     1,
		"floor(-2.0001)":    -3,
		"floor(-1.9999)":    -2,
		"ceil(2.0001)":      3,
		"ceil(1.9999)":      2,
		"ceil(-2.0001)":     -2,
		"ceil(-1.9999)":     -1,
		"floor(1e-15)":      0,
		"floor(-1e-15)":     -1,
		"ceil(1e-15)":       1,
		"ceil(-1e-15)":      0,
		"floor(-0)":         0,
		"ceil(-0)":          0,
		"floor(ceil(-1.2))": -1,
	}, EvaluateOptions{})
	checkErrors(t, "floor(1/0)", "ceil(sqrt(-1))")
}
