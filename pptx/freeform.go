package pptx

import "math"

// FreeformSpec 是页面坐标折线 freeform 的写侧规格。
type FreeformSpec struct {
	// Points 是页面 EMU 坐标；至少 2 个点，且包围盒宽高 > 0。
	Points []Point
	Close  bool
	Smooth bool
	// Tension 控制平滑强度：0=标准 Catmull-Rom，1=接近直线；范围 [0,1]。
	Tension float64
	// SimplifyTolerance >0 时写路径前用 RDP 简化点序列（EMU）。
	SimplifyTolerance EMU
	// LeastSquares 对打开点序列做分段三次贝塞尔最小二乘拟合；优先于 Smooth。
	LeastSquares bool
	Name         string
	Text         string
	AltText      string
	IsDecorative bool
}

// AddFreeform 把页面坐标点序列写成自定义几何折线形状。
func (s *Slide) AddFreeform(spec FreeformSpec) (*AutoShape, error) {
	const op = "Slide.AddFreeform"
	if len(spec.Points) < 2 {
		return nil, &OperationError{Op: op, Message: "at least two points are required", Err: ErrInvalidArgument}
	}
	minX, minY := spec.Points[0].X, spec.Points[0].Y
	maxX, maxY := minX, minY
	for _, p := range spec.Points[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	w, h := maxX-minX, maxY-minY
	if w <= 0 || h <= 0 {
		return nil, &OperationError{Op: op, Message: "freeform bounds must have positive width/height", Err: ErrInvalidArgument}
	}
	if math.IsNaN(spec.Tension) || math.IsInf(spec.Tension, 0) || spec.Tension < 0 || spec.Tension > 1 {
		return nil, &OperationError{Op: op, Message: "tension must be finite in [0,1]", Err: ErrInvalidArgument}
	}
	if spec.SimplifyTolerance < 0 {
		return nil, &OperationError{Op: op, Message: "simplify tolerance must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.LeastSquares && spec.Close {
		return nil, &OperationError{Op: op, Message: "LeastSquares does not support Close", Err: ErrInvalidArgument}
	}
	local := make([]Point, len(spec.Points))
	for i, p := range spec.Points {
		local[i] = Point{X: p.X - minX, Y: p.Y - minY}
	}
	if spec.SimplifyTolerance > 0 {
		local = simplifyPoints(local, float64(spec.SimplifyTolerance))
	}
	var cmds []PathCommand
	if spec.LeastSquares {
		cmds = leastSquaresCommands(local)
	} else if spec.Smooth {
		cmds = smoothCommands(local, spec.Close, spec.Tension)
	} else {
		cmds = make([]PathCommand, 0, len(local)+1)
		for i, p := range local {
			kind := "lnTo"
			if i == 0 {
				kind = "moveTo"
			}
			cmds = append(cmds, PathCommand{Kind: kind, Points: []Point{p}})
		}
		if spec.Close {
			cmds = append(cmds, PathCommand{Kind: "close"})
		}
	}
	return s.AddCustomShape(CustomShapeSpec{
		X: int64(minX), Y: int64(minY), Width: int64(w), Height: int64(h),
		Paths:   []GeomPath{{Width: w, Height: h, Commands: cmds}},
		Name:    spec.Name,
		Text:    spec.Text,
		AltText: spec.AltText, IsDecorative: spec.IsDecorative,
	})
}

func leastSquaresCommands(points []Point) []PathCommand {
	n := len(points)
	cmds := []PathCommand{{Kind: "moveTo", Points: []Point{points[0]}}}
	for start := 0; start < n-1; {
		end := start + 3
		if end > n-1 {
			end = n - 1
		}
		if end-start < 2 {
			cmds = append(cmds, PathCommand{Kind: "lnTo", Points: []Point{points[end]}})
		} else if c1, c2, ok := fitCubic(points[start : end+1]); ok {
			cmds = append(cmds, PathCommand{Kind: "cubicBezTo", Points: []Point{c1, c2, points[end]}})
		} else {
			p0 := points[maxInt(start-1, 0)]
			p1 := points[start]
			p2 := points[end]
			p3 := points[minInt(end+1, n-1)]
			c1, c2 := catmullRomControls(p0, p1, p2, p3, 0)
			cmds = append(cmds, PathCommand{Kind: "cubicBezTo", Points: []Point{c1, c2, p2}})
		}
		start = end
	}
	return cmds
}

func fitCubic(points []Point) (Point, Point, bool) {
	n := len(points)
	if n < 3 {
		return Point{}, Point{}, false
	}
	ts := make([]float64, n)
	var total float64
	for i := 1; i < n; i++ {
		total += math.Hypot(float64(points[i].X-points[i-1].X), float64(points[i].Y-points[i-1].Y))
		ts[i] = total
	}
	if total == 0 {
		return Point{}, Point{}, false
	}
	for i := 1; i < n; i++ {
		ts[i] /= total
	}
	p0, p3 := points[0], points[n-1]
	var a11, a12, a22, bx1, bx2, by1, by2 float64
	for i := 1; i < n-1; i++ {
		t := ts[i]
		mt := 1 - t
		b0 := mt * mt * mt
		b1 := 3 * mt * mt * t
		b2 := 3 * mt * t * t
		b3 := t * t * t
		rx := float64(points[i].X) - (b0*float64(p0.X) + b3*float64(p3.X))
		ry := float64(points[i].Y) - (b0*float64(p0.Y) + b3*float64(p3.Y))
		a11 += b1 * b1
		a12 += b1 * b2
		a22 += b2 * b2
		bx1 += b1 * rx
		bx2 += b2 * rx
		by1 += b1 * ry
		by2 += b2 * ry
	}
	det := a11*a22 - a12*a12
	if math.Abs(det) < 1e-12 {
		return Point{}, Point{}, false
	}
	x1 := (bx1*a22 - bx2*a12) / det
	x2 := (a11*bx2 - a12*bx1) / det
	y1 := (by1*a22 - by2*a12) / det
	y2 := (a11*by2 - a12*by1) / det
	if math.IsNaN(x1) || math.IsInf(x1, 0) || math.IsNaN(x2) || math.IsInf(x2, 0) ||
		math.IsNaN(y1) || math.IsInf(y1, 0) || math.IsNaN(y2) || math.IsInf(y2, 0) {
		return Point{}, Point{}, false
	}
	return Point{X: EMU(math.Round(x1)), Y: EMU(math.Round(y1))},
		Point{X: EMU(math.Round(x2)), Y: EMU(math.Round(y2))}, true
}

func smoothCommands(points []Point, closed bool, tension float64) []PathCommand {
	n := len(points)
	cmds := []PathCommand{{Kind: "moveTo", Points: []Point{points[0]}}}
	if closed {
		for i := 0; i < n; i++ {
			p0 := points[(i-1+n)%n]
			p1 := points[i]
			p2 := points[(i+1)%n]
			p3 := points[(i+2)%n]
			c1, c2 := catmullRomControls(p0, p1, p2, p3, tension)
			cmds = append(cmds, PathCommand{Kind: "cubicBezTo", Points: []Point{c1, c2, p2}})
		}
		cmds = append(cmds, PathCommand{Kind: "close"})
		return cmds
	}
	for i := 0; i < n-1; i++ {
		p0 := points[maxInt(i-1, 0)]
		p1 := points[i]
		p2 := points[i+1]
		p3 := points[minInt(i+2, n-1)]
		c1, c2 := catmullRomControls(p0, p1, p2, p3, tension)
		cmds = append(cmds, PathCommand{Kind: "cubicBezTo", Points: []Point{c1, c2, p2}})
	}
	return cmds
}

func catmullRomControls(p0, p1, p2, p3 Point, tension float64) (Point, Point) {
	scale := (1 - tension) / 6
	c1 := Point{
		X: EMU(math.Round(float64(p1.X) + (float64(p2.X)-float64(p0.X))*scale)),
		Y: EMU(math.Round(float64(p1.Y) + (float64(p2.Y)-float64(p0.Y))*scale)),
	}
	c2 := Point{
		X: EMU(math.Round(float64(p2.X) - (float64(p3.X)-float64(p1.X))*scale)),
		Y: EMU(math.Round(float64(p2.Y) - (float64(p3.Y)-float64(p1.Y))*scale)),
	}
	return c1, c2
}

func simplifyPoints(points []Point, tolerance float64) []Point {
	if len(points) <= 2 {
		return points
	}
	keep := make([]bool, len(points))
	keep[0], keep[len(points)-1] = true, true
	rdp(points, 0, len(points)-1, tolerance, keep)
	out := make([]Point, 0, len(points))
	for i, p := range points {
		if keep[i] {
			out = append(out, p)
		}
	}
	if len(out) < 2 {
		return points[:2]
	}
	return out
}

func rdp(points []Point, start, end int, tol float64, keep []bool) {
	if end <= start+1 {
		return
	}
	maxDist, idx := 0.0, -1
	for i := start + 1; i < end; i++ {
		d := pointLineDistance(points[i], points[start], points[end])
		if d > maxDist {
			maxDist, idx = d, i
		}
	}
	if idx >= 0 && maxDist > tol {
		keep[idx] = true
		rdp(points, start, idx, tol, keep)
		rdp(points, idx, end, tol, keep)
	}
}

func pointLineDistance(p, a, b Point) float64 {
	dx := float64(b.X - a.X)
	dy := float64(b.Y - a.Y)
	if dx == 0 && dy == 0 {
		return math.Hypot(float64(p.X-a.X), float64(p.Y-a.Y))
	}
	t := (float64(p.X-a.X)*dx + float64(p.Y-a.Y)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	x := float64(a.X) + t*dx
	y := float64(a.Y) + t*dy
	return math.Hypot(float64(p.X)-x, float64(p.Y)-y)
}
