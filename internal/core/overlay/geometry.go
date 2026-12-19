package overlay

// Clamp returns r moved and shrunk so it lies fully inside one of
// workAreas. It picks the area with the largest intersection; if none
// intersects, the area whose centre is nearest to r's centre (ties go to
// the first). With no work areas, or a zero-size r (the caller's "no
// bounds" marker), r is returned unchanged.
func Clamp(r Rect, workAreas []Rect) Rect {
	if len(workAreas) == 0 || r.W <= 0 || r.H <= 0 {
		return r
	}
	area := pickArea(r, workAreas)
	r.W = min(r.W, area.W)
	r.H = min(r.H, area.H)
	r.X = max(area.X, min(r.X, area.X+area.W-r.W))
	r.Y = max(area.Y, min(r.Y, area.Y+area.H-r.H))
	return r
}

func pickArea(r Rect, areas []Rect) Rect {
	best, bestOverlap := areas[0], 0
	for _, a := range areas {
		if o := intersectionArea(r, a); o > bestOverlap {
			best, bestOverlap = a, o
		}
	}
	if bestOverlap > 0 {
		return best
	}
	best, bestDist := areas[0], centreDist2(r, areas[0])
	for _, a := range areas[1:] {
		if d := centreDist2(r, a); d < bestDist {
			best, bestDist = a, d
		}
	}
	return best
}

func intersectionArea(a, b Rect) int {
	w := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	h := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

// centreDist2 is the squared distance between the rects' centres. Doubled
// coordinates keep it integer-exact.
func centreDist2(a, b Rect) int {
	dx := (2*a.X + a.W) - (2*b.X + b.W)
	dy := (2*a.Y + a.H) - (2*b.Y + b.H)
	return dx*dx + dy*dy
}
