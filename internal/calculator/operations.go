package calculator

var binaryOperations = map[string]binaryOperation{
	"*": {precedence: 20, apply: func(a, b float64) (float64, error) { return a * b, nil }},
	"+": {precedence: 10, apply: func(a, b float64) (float64, error) { return a + b, nil }},
	"-": {precedence: 10, apply: func(a, b float64) (float64, error) { return a - b, nil }},
}

var functions = map[string]function{}
