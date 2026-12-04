package calculator

import (
	"math"
	"testing"
)

func TestSine(t *testing.T) {
	checkExpressions(t, map[string]float64{"sin(pi/2)": 1, "sin(0)": 0, "sin(-pi/2)": -1}, EvaluateOptions{})
	checkExpressions(t, map[string]float64{"sin(90)": 1, "sin(-90)": -1, "sin(450)": 1}, EvaluateOptions{AngleMode: Degrees})
}

func TestCosine(t *testing.T) {
	checkExpressions(t, map[string]float64{"cos(0)": 1, "cos(pi)": -1, "sin(pi/2)+cos(0)": 2}, EvaluateOptions{})
	checkExpressions(t, map[string]float64{"cos(180)": -1, "cos(360)": 1, "cos(-180)": -1}, EvaluateOptions{AngleMode: Degrees})
	checkErrors(t, "cos()", "sin(1/0)")
}

func TestTrigonometricSpecialAngles(t *testing.T) {
	checkExpressions(t, map[string]float64{
		"sin(pi)":          0,
		"sin(pi/6)":        0.5,
		"sin(-pi/6)":       -0.5,
		"cos(pi/3)":        0.5,
		"cos(-pi/3)":       0.5,
		"sin(cos(0)*pi/2)": 1,
		"SIN(pi/2)":        1,
	}, EvaluateOptions{AngleMode: Radians})
	checkExpressions(t, map[string]float64{
		"sin(30)":        0.5,
		"sin(150)":       0.5,
		"sin(360)":       0,
		"sin(-450)":      -1,
		"cos(60)":        0.5,
		"cos(270)":       0,
		"cos(720)":       1,
		"sin(360000090)": 1,
		"sin(cos(0)*90)": 1,
	}, EvaluateOptions{AngleMode: Degrees})
}

func TestEvaluationOptionsAreIndependent(t *testing.T) {
	for i := 0; i < 20; i++ {
		checkExpressions(t, map[string]float64{"sin(90)": 1}, EvaluateOptions{AngleMode: Degrees})
		checkExpressions(t, map[string]float64{"sin(90)": 0.8939966636005579}, EvaluateOptions{})
	}
}

func TestEvaluationOptionsInParallel(t *testing.T) {
	cases := []struct {
		name    string
		options EvaluateOptions
		want    float64
	}{
		{"default-radians", EvaluateOptions{}, 0.8939966636005579},
		{"explicit-radians", EvaluateOptions{AngleMode: Radians}, 0.8939966636005579},
		{"degrees", EvaluateOptions{AngleMode: Degrees}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			for i := 0; i < 100; i++ {
				got, err := Evaluate("sin(90)", tc.options)
				if err != nil {
					t.Fatal(err)
				}
				if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-tc.want) > 1e-12 {
					t.Fatalf("got %g, want %g", got, tc.want)
				}
			}
		})
	}
}

func TestInvalidAngleModes(t *testing.T) {
	for _, mode := range []AngleMode{2, 99, 255} {
		if _, err := Evaluate("sin(0)", EvaluateOptions{AngleMode: mode}); err == nil {
			t.Errorf("invalid mode %d accepted", mode)
		}
	}
}
