package pptx

import (
	"fmt"
	"math"
)

// Stable: PtRect 是 pt 单位的矩形输入（左上角 X0/Y0，右下角 X1/Y1）。
//
// 坐标按半开区间 [X0, X1) / [Y0, Y1) 理解，EMU 转换遵循 UNIT-01 契约：
//   - 先取整边界，再由边界推导尺寸（W = X1 - X0）；
//   - 使用 math.RoundToEven 至 1 EMU；
//   - NaN/Inf/溢出/反向矩形显式报错。
//
// 该类型是新增的 pt 输入路径；既有 EMUFromPoints / EMUFromInches 保持
// legacy 的 math.Round 行为，不在本类型内部复用。
type PtRect struct {
	X0, Y0, X1, Y1 float64
}

// EMU 把 pt 矩形转换为 EMU 矩形。
//
// 错误：NaN/Inf 或反向矩形返回 ErrInvalidArgument；超出 int64 EMU 范围
// 返回 ErrLimitExceeded。
func (r PtRect) EMU() (Rect, error) {
	x0, err := ptToEMU(r.X0, "X0")
	if err != nil {
		return Rect{}, err
	}
	y0, err := ptToEMU(r.Y0, "Y0")
	if err != nil {
		return Rect{}, err
	}
	x1, err := ptToEMU(r.X1, "X1")
	if err != nil {
		return Rect{}, err
	}
	y1, err := ptToEMU(r.Y1, "Y1")
	if err != nil {
		return Rect{}, err
	}
	if x1 < x0 || y1 < y0 {
		return Rect{}, &OperationError{
			Op:      "PtRect.EMU",
			Message: fmt.Sprintf("reversed rectangle: x0=%d x1=%d y0=%d y1=%d", x0, x1, y0, y1),
			Err:     ErrInvalidArgument,
		}
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, nil
}

// 2^63：float64 可以表示，但 int64 不能。用于在取整前后做溢出边界检查。
const ptEMUFloatLimit = 9223372036854775808.0

func ptToEMU(v float64, field string) (EMU, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, &OperationError{
			Op:      "PtRect.EMU",
			Message: field + " is not finite",
			Err:     ErrInvalidArgument,
		}
	}
	scaled := v * float64(EMUPerPoint)
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) ||
		scaled >= ptEMUFloatLimit || scaled < -ptEMUFloatLimit {
		return 0, &OperationError{
			Op:      "PtRect.EMU",
			Message: field + " overflows EMU",
			Err:     ErrLimitExceeded,
		}
	}
	rounded := math.RoundToEven(scaled)
	if rounded >= ptEMUFloatLimit || rounded < -ptEMUFloatLimit {
		return 0, &OperationError{
			Op:      "PtRect.EMU",
			Message: field + " overflows EMU",
			Err:     ErrLimitExceeded,
		}
	}
	return EMU(int64(rounded)), nil
}
