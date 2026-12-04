package calculator

import "testing"

func TestRemainder(t *testing.T) {
	checkExpressions(t, map[string]float64{"8%3": 2, "-8%3": -2, "8%-3": 2, "5.5%2": 1.5, "2+8%3*4": 10}, EvaluateOptions{})
	checkErrors(t, "8%0", "0%0")
}
