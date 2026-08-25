package geom

import "math"

func (cat *Catenary) SlopeAt(x float64) float64 {
	return math.Sinh((x - cat.vertexX) / cat.c)
}

func (cat *Catenary) SlopeAtVertex() float64 {
	return 0
}

func (cat *Catenary) SlopeAtLeftSupport() float64 {
	return cat.SlopeAt(0)
}

func (cat *Catenary) SlopeAtRightSupport() float64 {
	return cat.SlopeAt(cat.Span)
}

func (cat *Catenary) AngleAt(x float64) float64 {
	return math.Atan(cat.SlopeAt(x))
}

func (cat *Catenary) VerticalComponentAt(x float64) float64 {
	return cat.Tension * cat.SlopeAt(x)
}

func (cat *Catenary) TensionMagnitudeAt(x float64) float64 {
	v := cat.VerticalComponentAt(x)
	return math.Hypot(cat.Tension, v)
}

func (cat *Catenary) CurvatureRadiusAt(x float64) float64 {
	u := (x - cat.vertexX) / cat.c
	return cat.c * math.Cosh(u) * math.Cosh(u)
}

type GeometrySummary struct {
	SlopeLeft  float64 `json:"slope_left"`
	SlopeRight float64 `json:"slope_right"`
	AngleLeft  float64 `json:"angle_left_rad"`
	AngleRight float64 `json:"angle_right_rad"`
	VLeft      float64 `json:"vertical_tension_left"`
	VRight     float64 `json:"vertical_tension_right"`
	MaxTension float64 `json:"max_tension"`
}

func (cat *Catenary) Summary() GeometrySummary {
	slopeL := cat.SlopeAtLeftSupport()
	slopeR := cat.SlopeAtRightSupport()
	vL := cat.VerticalComponentAt(0)
	vR := cat.VerticalComponentAt(cat.Span)
	maxT := cat.TensionMagnitudeAt(0)
	if m := cat.TensionMagnitudeAt(cat.Span); m > maxT {
		maxT = m
	}
	return GeometrySummary{
		SlopeLeft:  slopeL,
		SlopeRight: slopeR,
		AngleLeft:  math.Atan(slopeL),
		AngleRight: math.Atan(slopeR),
		VLeft:      vL,
		VRight:     vR,
		MaxTension: maxT,
	}
}
