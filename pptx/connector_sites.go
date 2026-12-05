package pptx

import (
	"math"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

type connectorRouteOpts struct {
	startSite, endSite uint32
	useSites           bool
	overrideID         ShapeID
	override           Rect
}

type connectorRouteResult struct {
	X, Y, W, H int64
	FlipH      bool
	FlipV      bool
	Start, End Point
}

func connectorRoute(doc *xmlstore.XMLDocument, tree *xmlstore.NodeRecord, startID, endID ShapeID, opts connectorRouteOpts) (connectorRouteResult, error) {
	sp, ep, err := connectorAnchors(doc, tree, startID, endID, opts)
	if err != nil {
		return connectorRouteResult{}, err
	}
	minX, maxX := sp.X, ep.X
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := sp.Y, ep.Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	w, h := maxX-minX, maxY-minY
	if w == 0 && h == 0 {
		w, h = 1, 1
	}
	return connectorRouteResult{
		X: int64(minX), Y: int64(minY), W: int64(w), H: int64(h),
		FlipH: sp.X > ep.X, FlipV: sp.Y > ep.Y, Start: sp, End: ep,
	}, nil
}

func connectorAnchors(doc *xmlstore.XMLDocument, tree *xmlstore.NodeRecord, startID, endID ShapeID, opts connectorRouteOpts) (Point, Point, error) {
	startEl := connectorTargetNode(doc, tree, int64(startID))
	endEl := connectorTargetNode(doc, tree, int64(endID))
	if startEl == nil || endEl == nil {
		return Point{}, Point{}, &OperationError{Op: "connector route", Message: "target shape not found", Err: ErrNotFound}
	}
	sx, err := shapeXfrmOf(doc, startEl)
	if err != nil {
		return Point{}, Point{}, err
	}
	ex, err := shapeXfrmOf(doc, endEl)
	if err != nil {
		return Point{}, Point{}, err
	}
	sr, er := sx.bounds(), ex.bounds()
	if startID == opts.overrideID {
		sr = opts.override
	}
	if endID == opts.overrideID {
		er = opts.override
	}
	sc := Point{X: sr.X + sr.W/2, Y: sr.Y + sr.H/2}
	ec := Point{X: er.X + er.W/2, Y: er.Y + er.H/2}
	sp := shapeAnchor(doc, startEl, sr, opts.startSite, opts.useSites, ec)
	ep := shapeAnchor(doc, endEl, er, opts.endSite, opts.useSites, sc)
	return sp, ep, nil
}

func shapeAnchor(doc *xmlstore.XMLDocument, el *xmlstore.NodeRecord, r Rect, site uint32, useSite bool, toward Point) Point {
	if useSite {
		if p, ok := presetSitePoint(shapePreset(doc, el), r, site); ok {
			return p
		}
	}
	return rectAnchor(r, toward)
}

func shapePreset(doc *xmlstore.XMLDocument, el *xmlstore.NodeRecord) string {
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil {
		return ""
	}
	pg := childOfKind(doc, sp, nsDrawingML, "prstGeom", 0)
	if pg == nil {
		return ""
	}
	v, _ := pg.Attr("", "prst")
	return v
}

func presetSitePoint(preset string, r Rect, site uint32) (Point, bool) {
	switch preset {
	case "rect", "roundRect":
		switch site {
		case 0:
			return Point{X: r.X + r.W/2, Y: r.Y}, true
		case 1:
			return Point{X: r.X, Y: r.Y + r.H/2}, true
		case 2:
			return Point{X: r.X + r.W/2, Y: r.Y + r.H}, true
		case 3:
			return Point{X: r.X + r.W, Y: r.Y + r.H/2}, true
		}
	case "ellipse":
		const k = 0.3535533905932738
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		dx := EMU(float64(r.W) * k)
		dy := EMU(float64(r.H) * k)
		pts := [...]Point{
			{X: cx, Y: r.Y}, {X: cx - dx, Y: cy - dy}, {X: r.X, Y: cy}, {X: cx - dx, Y: cy + dy},
			{X: cx, Y: r.Y + r.H}, {X: cx + dx, Y: cy + dy}, {X: r.X + r.W, Y: cy}, {X: cx + dx, Y: cy - dy},
		}
		if int(site) < len(pts) {
			return pts[site], true
		}
	}
	return Point{}, false
}

func rectAnchor(r Rect, toward Point) Point {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	dx, dy := toward.X-cx, toward.Y-cy
	if dx == 0 && dy == 0 {
		return Point{X: cx, Y: cy}
	}
	t := float64(1 << 60)
	if dx > 0 {
		t = math.Min(t, float64(r.Right()-cx)/float64(dx))
	} else if dx < 0 {
		t = math.Min(t, float64(r.X-cx)/float64(dx))
	}
	if dy > 0 {
		t = math.Min(t, float64(r.Bottom()-cy)/float64(dy))
	} else if dy < 0 {
		t = math.Min(t, float64(r.Y-cy)/float64(dy))
	}
	return Point{X: cx + EMU(float64(dx)*t), Y: cy + EMU(float64(dy)*t)}
}
