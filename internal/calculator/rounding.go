package calculator

import "math"

func init() {
	functions["ceil"] = func(value float64, _ EvaluateOptions) (float64, error) { return math.Ceil(value), nil }
	functions["floor"] = func(value float64, _ EvaluateOptions) (float64, error) { return math.Floor(value), nil }
}
