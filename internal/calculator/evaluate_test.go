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
			tolerance := 1e-12 * math.Abs(want)
			if want == 0 {
				tolerance = 1e-12
			}
			if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tolerance {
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

func TestArithmeticEdgeCases(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"0+0":           0,
		"0-5":           -5,
		"-2.5+-1.25":    -3.75,
		"0.1+0.2":       0.3,
		"-3-(-5)":       2,
		"3*-2":          -6,
		"-0*123":        0,
		"-9/-2":         4.5,
		"0/(-2)":        0,
		"1/8":           0.125,
		"0%3":           0,
		"-5.5%-2":       -1.5,
		"6%3":           0,
		"1e100*1e-100":  1,
		"1e-100/2":      5e-101,
		"1e-308+1e-308": 2e-308,
		"1e308-1e308":   0,
	}, EvaluateOptions{})
}

func TestExpressionGrammar(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"\t( 2 +\n3 ) *\r4 ": 20,
		"((2+3)*(4-(1+1)))":  10,
		"20-6-4":             10,
		"24/3*2":             16,
		"24/(3*2)":           4,
		"20%6*2":             4,
		"20/2%3":             1,
		"+2":                 2,
		"--2":                2,
		"1+-+2":              -1,
		"-(+2-(-3))":         -5,
		"2*-(-3+1)":          4,
		"2.5E+2 + 5e-1":      250.5,
		"1.":                 1,
	}, EvaluateOptions{})
}

func TestMalformedExpressions(t *testing.T) {
	checkErrors(t,
		".", "1e", "1e+", "1e-", "1e2.3", "2**3", "2^^3", "2//3",
		"2(3)", "(2)3", "sqrt(4)2", "sin", "cos 0", "sqrt(1,2)", "sin(0,1)",
		"sqrt(4))", "cos((0)", "2+*3", "1;2", "1=1", "2+unknown", ")1(",
	)
}

func TestNonfiniteArithmetic(t *testing.T) {
	checkErrors(t,
		"1e308+1e308", "-1e308-1e308", "1e308/1e-308",
		"1e308*10-1e308", "(1e308+1e308)/2",
		"1/-0", "1%(3-3)", "0%-0",
	)
}

func TestExpressionLimitsAcceptValidInput(t *testing.T) {
	checkExpressions(t, map[string]float64{
		strings.Repeat("1+", 4095) + "1":                          4096,
		strings.Repeat("(", 128) + "1" + strings.Repeat(")", 128): 1,
	}, EvaluateOptions{})
}
