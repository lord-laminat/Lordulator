package calculator

import "testing"

func TestFloor(t *testing.T) {
	checkExpressions(t, map[string]float64{"floor(1.9)": 1, "floor(-1.1)": -2, "floor(2)": 2, "floor(0)": 0}, EvaluateOptions{})
}
