package geom

import "math"

type LowPoint struct {
	X float64
	Y float64
}

func (cat *Catenary) LowPointInfo() LowPoint {
	return LowPoint{
		X: cat.vertexX,
		Y: cat.lowY,
	}
}

func (cat *Catenary) IsLowPointAtMidSpan(tol float64) bool {
	return math.Abs(cat.vertexX-cat.Span/2) <= tol
}

func (cat *Catenary) LowPointOffset() float64 {
	return cat.vertexX - cat.Span/2
}

func LowPointMovesTowardLowEnd(lower, higher *Catenary) bool {
	return higher.vertexX < lower.vertexX
}

func (cat *Catenary) XAtHeight(h float64, side float64) (float64, error) {
	arg := (h - cat.constant) / cat.c
	if arg < 1 {
		return 0, errNoReachHeight(h, cat.lowY)
	}
	return cat.vertexX + side*cat.c*math.Acosh(arg), nil
}
