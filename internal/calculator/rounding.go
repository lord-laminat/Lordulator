package calculator

import "math"

func init() {
	functions["floor"] = func(value float64, _ EvaluateOptions) (float64, error) { return math.Floor(value), nil }
}
