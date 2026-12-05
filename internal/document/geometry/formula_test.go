package geometry

import (
	"math"
	"testing"
)

func TestEvalFormula(t *testing.T) {
	scope := map[string]float64{"w": 100, "h": 40}
	cases := []struct {
		f    string
		want float64
	}{
		{"val 42", 42}, {"*/ w 3 2", 150}, {"+- 10 4 1", 13}, {"+/ 10 2 4", 3},
		{"?: 1 10 20", 10}, {"?: 0 10 20", 20}, {"ifelse 1 5 9", 5},
		{"abs -5", 5}, {"at2 0 1", 5400000}, {"cat2 10 0 1", 0},
		{"cos 10 0", 10}, {"cos 10 10800000", -10}, {"max 3 7", 7}, {"min 3 7", 3},
		{"mod 3 4 0", 5}, {"pin 0 5 10", 5}, {"pin 0 15 10", 10}, {"pin 10 5 0", 5},
		{"sat2 10 0 1", 10}, {"sin 10 0", 0}, {"sqrt 9", 3}, {"tan 10 0", 0},
		{"*/ h 2 1", 80},
	}
	for _, c := range cases {
		got, err := EvalFormula(c.f, scope)
		if err != nil {
			t.Fatalf("%q: %v", c.f, err)
		}
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%q = %v, want %v", c.f, got, c.want)
		}
	}
}

func TestEvalFormulaErrors(t *testing.T) {
	scope := map[string]float64{"w": 100, "nan": math.NaN()}
	for _, f := range []string{"", "a b c d e", "nope 1", "val", "val 1 2", "*/ 1 2 0", "+/ 1 2 0", "sqrt -1", "val x", "val NaN", "val nan", "tan 1 5400000"} {
		if _, err := EvalFormula(f, scope); err == nil {
			t.Errorf("%q: expected error", f)
		}
	}
	if _, err := EvalFormula("val 1", nil); err != nil {
		t.Errorf("nil scope: %v", err)
	}
}
