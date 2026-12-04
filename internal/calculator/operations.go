package calculator

import (
	"fmt"
	"math"
)

var binaryOperations = map[string]binaryOperation{
	"^": {precedence: 40, right: true, apply: func(a, b float64) (float64, error) { return math.Pow(a, b), nil }},
	"%": {precedence: 20, apply: func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, fmt.Errorf("остаток от деления на ноль")
		}
		return math.Mod(a, b), nil
	}},
	"/": {precedence: 20, apply: func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, fmt.Errorf("деление на ноль")
		}
		return a / b, nil
	}},
	"*": {precedence: 20, apply: func(a, b float64) (float64, error) { return a * b, nil }},
	"+": {precedence: 10, apply: func(a, b float64) (float64, error) { return a + b, nil }},
	"-": {precedence: 10, apply: func(a, b float64) (float64, error) { return a - b, nil }},
}

var functions = map[string]function{
	"sqrt": func(value float64, _ EvaluateOptions) (float64, error) {
		if value < 0 {
			return 0, fmt.Errorf("корень из отрицательного числа")
		}
		return math.Sqrt(value), nil
	},
}
