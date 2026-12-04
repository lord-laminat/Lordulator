package calculator

import (
	"math"
	"strings"
	"testing"
)

func checkExpressions(t *testing.T, cases map[string]float64, options EvaluateOptions) {
	t.Helper()
	for expression, want := range cases {
		t.Run(expression, func(t *testing.T) {
			got, err := Evaluate(expression, options)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-want) > 1e-12*math.Max(1, math.Abs(want)) {
				t.Fatalf("got %g, want %g", got, want)
			}
		})
	}
}

func checkErrors(t *testing.T, expressions ...string) {
	t.Helper()
	for _, expression := range expressions {
		t.Run(expression, func(t *testing.T) {
			if value, err := Evaluate(expression, EvaluateOptions{}); err == nil {
				t.Fatalf("expected error, got %g", value)
			}
		})
	}
}

func TestAdditionSubtraction(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"2+3": 5, "8-3-1": 4, "-(2+3)+8": 3, "1--2": 3, " 1.5 + .25 ": 1.75, "1e-3+2E+2": 200.001, "pi": math.Pi,
	}, EvaluateOptions{})
}

func TestInvalidExpressions(t *testing.T) {
	checkErrors(t, "", " ", "1+", "(1+2", "1+2)", "1 2", "()", "1..2", "unknown(2)", "1e999", "NaN", "Inf", "1,2", strings.Repeat("(", 300)+"1"+strings.Repeat(")", 300), strings.Repeat("1", 8193))
	if _, err := Evaluate("1", EvaluateOptions{AngleMode: 99}); err == nil {
		t.Fatal("invalid angle mode accepted")
	}
}
