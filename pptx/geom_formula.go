package pptx

import "github.com/F31/go-pptx/v2/internal/document/geometry"

// EvalGeomFormula 求值 DrawingML a:gd@fmla 公式；scope 提供 guide 变量。
// 支持 val/abs/at2/cat2/cos/max/min/mod/pin/sat2/sin/sqrt/tan 与 */、+-、+/、?:
// 指令；角度参数单位为 1/60000 度。未知指令/变量、参数个数错误返回 ErrInvalidArgument。
func EvalGeomFormula(fmla string, scope map[string]float64) (float64, error) {
	v, err := geometry.EvalFormula(fmla, scope)
	if err != nil {
		return 0, &OperationError{Op: "EvalGeomFormula", Message: err.Error(), Err: ErrInvalidArgument}
	}
	return v, nil
}
