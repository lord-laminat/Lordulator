package calculator

import "testing"

func TestFloor(t *testing.T) {
	checkExpressions(t, map[string]float64{"floor(1.9)": 1, "floor(-1.1)": -2, "floor(2)": 2, "floor(0)": 0}, EvaluateOptions{})
}

func TestCeil(t *testing.T) {
	checkExpressions(t, map[string]float64{"ceil(1.1)": 2, "ceil(-1.9)": -1, "ceil(2)": 2, "ceil(0)": 0, "ceil(floor(1.5)+0.5)": 2}, EvaluateOptions{})
}
