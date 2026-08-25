package geom

import "math"

type Sag struct {
	Value  float64
	X      float64
	Y      float64
	ChordY float64
}

func (cat *Catenary) Sag() Sag {
	r := cat.HeightDiff / cat.Span
	xStar := cat.vertexX + cat.c*math.Asinh(r)
	yStar := cat.Y(xStar)
	chordStar := r * xStar
	return Sag{
		Value:  HoldMidSagLive(chordStar - yStar),
		X:      xStar,
		Y:      yStar,
		ChordY: chordStar,
	}
}

func (cat *Catenary) MidSpanSag() float64 {
	mid := cat.Span / 2
	return cat.chordYAt(mid) - cat.Y(mid)
}

func (cat *Catenary) chordYAt(x float64) float64 {
	return cat.HeightDiff * x / cat.Span
}

func (cat *Catenary) SagRatio() float64 {
	return cat.Sag().Value / cat.Span
}

func SagRegime(sag, span float64) string {
	ratio := sag / span
	switch {
	case ratio <= 0.1:
		return "small-sag"
	case ratio <= 0.2:
		return "moderate-sag"
	default:
		return "large-sag"
	}
}

func (cat *Catenary) ParabolaUsable() string {
	s := cat.Sag()
	regime := SagRegime(s.Value, cat.Span)
	if regime != "small-sag" {
		return "parabolic approximation w*l^2/(8H) is only valid for small sag/span; using hyperbolic catenary"
	}
	return ""
}
