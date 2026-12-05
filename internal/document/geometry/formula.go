package geometry

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const angleUnit = 10800000.0

// EvalFormula 求值 DrawingML a:gd@fmla 前缀公式。
// 支持 val/abs/at2/cat2/cos/max/min/mod/pin/sat2/sin/sqrt/tan 及
// */、+-、+/、?:、ifelse；变量从 scope 读取。
func EvalFormula(fmla string, scope map[string]float64) (float64, error) {
	tokens := strings.Fields(fmla)
	if len(tokens) == 0 {
		return 0, fmt.Errorf("empty formula")
	}
	if len(tokens) > 4 {
		return 0, fmt.Errorf("too many formula tokens: %d", len(tokens))
	}
	cmd := tokens[0]
	args := make([]float64, 0, len(tokens)-1)
	for _, tok := range tokens[1:] {
		if v, err := strconv.ParseFloat(tok, 64); err == nil {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return 0, fmt.Errorf("non-finite literal %q", tok)
			}
			args = append(args, v)
			continue
		}
		v, ok := scope[tok]
		if !ok {
			return 0, fmt.Errorf("unknown guide %q", tok)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("non-finite guide %q", tok)
		}
		args = append(args, v)
	}
	if err := checkArity(cmd, len(args)); err != nil {
		return 0, err
	}
	switch cmd {
	case "*/":
		if args[2] == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return args[0] * args[1] / args[2], nil
	case "+-":
		return args[0] + args[1] - args[2], nil
	case "+/":
		if args[2] == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return (args[0] + args[1]) / args[2], nil
	case "?:", "ifelse":
		if args[0] != 0 {
			return args[1], nil
		}
		return args[2], nil
	case "abs":
		return math.Abs(args[0]), nil
	case "at2":
		return angleUnit * math.Atan2(args[1], args[0]) / math.Pi, nil
	case "cat2":
		return args[0] * math.Cos(math.Atan2(args[2], args[1])), nil
	case "cos":
		return args[0] * math.Cos(math.Pi*args[1]/angleUnit), nil
	case "max":
		return math.Max(args[0], args[1]), nil
	case "min":
		return math.Min(args[0], args[1]), nil
	case "mod":
		return math.Sqrt(args[0]*args[0] + args[1]*args[1] + args[2]*args[2]), nil
	case "pin":
		lo, hi := args[0], args[2]
		if lo > hi {
			lo, hi = hi, lo
		}
		if args[1] < lo {
			return lo, nil
		}
		if args[1] > hi {
			return hi, nil
		}
		return args[1], nil
	case "sat2":
		return args[0] * math.Sin(math.Atan2(args[2], args[1])), nil
	case "sin":
		return args[0] * math.Sin(math.Pi*args[1]/angleUnit), nil
	case "sqrt":
		if args[0] < 0 {
			return 0, fmt.Errorf("sqrt of negative value")
		}
		return math.Sqrt(args[0]), nil
	case "tan":
		c := math.Cos(math.Pi * args[1] / angleUnit)
		if math.Abs(c) < 1e-15 {
			return 0, fmt.Errorf("tan undefined")
		}
		return args[0] * math.Sin(math.Pi*args[1]/angleUnit) / c, nil
	case "val":
		return args[0], nil
	}
	return 0, fmt.Errorf("unknown formula command %q", cmd)
}

var formulaArity = map[string]int{
	"*/": 3, "+-": 3, "+/": 3, "?:": 3, "ifelse": 3,
	"abs": 1, "at2": 2, "cat2": 3, "cos": 2, "max": 2, "min": 2,
	"mod": 3, "pin": 3, "sat2": 3, "sin": 2, "sqrt": 1, "tan": 2, "val": 1,
}

func checkArity(cmd string, n int) error {
	want := formulaArity[cmd]
	if want == 0 {
		return fmt.Errorf("unknown formula command %q", cmd)
	}
	if n != want {
		return fmt.Errorf("%s expects %d args, got %d", cmd, want, n)
	}
	return nil
}
