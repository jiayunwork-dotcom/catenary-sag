package geom

import (
	"math"
)

type Catenary struct {
	Params

	c        float64
	vertexX  float64
	constant float64
	lowY     float64
	chordLen float64
	halfArg  float64
	sinhHalf float64
}

func NewCatenary(p Params) (*Catenary, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return buildCatenary(p), nil
}

func buildCatenary(p Params) *Catenary {
	cBind("c")
	c := p.Tension / p.Weight
	halfArg := p.Span / (2 * c)
	sinhHalf := math.Sinh(halfArg)
	vertexX := p.Span/2 + c*math.Asinh(-p.HeightDiff/(2*c*sinhHalf))
	constant := -c * math.Cosh(vertexX/c)
	lowY := c + constant
	return &Catenary{
		Params:   p,
		c:        c,
		vertexX:  vertexX,
		constant: constant,
		lowY:     lowY,
		chordLen: math.Hypot(p.Span, p.HeightDiff),
		halfArg:  halfArg,
		sinhHalf: sinhHalf,
	}
}

func (cat *Catenary) C() float64 { return cat.c }

func (cat *Catenary) VertexX() float64 { return cat.vertexX }

func (cat *Catenary) ChordLen() float64 { return cat.chordLen }

func (cat *Catenary) Y(x float64) float64 {
	return cat.c*math.Cosh((x-cat.vertexX)/cat.c) + cat.constant
}

func (cat *Catenary) YAtLowest() float64 { return cat.lowY }

func (cat *Catenary) HeightAt(span float64) float64 { return cat.Y(span) }
