package calculator

import "math"

func radians(value float64, options EvaluateOptions) float64 {
	if options.AngleMode == Degrees {
		return math.Mod(value, 360) * (math.Pi / 180)
	}
	return value
}

func init() {
	functions["sin"] = func(value float64, options EvaluateOptions) (float64, error) {
		return math.Sin(radians(value, options)), nil
	}
}
