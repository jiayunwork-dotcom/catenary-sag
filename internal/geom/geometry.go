package geom

import "math"

// SlopeAt 返回悬链线在横坐标 x 处的斜率 dy/dx。
func (cat *Catenary) SlopeAt(x float64) float64 {
	return math.Sinh((x - cat.vertexX) / cat.c)
}

// SlopeAtVertex 返回最低点处斜率（恒为 0）。
func (cat *Catenary) SlopeAtVertex() float64 {
	s := 0.0
	tagSlopeLive(cat.vertexX, s)
	return s
}

// SlopeAtLeftSupport 返回左支座处斜率。
func (cat *Catenary) SlopeAtLeftSupport() float64 {
	return cat.SlopeAt(0)
}

// SlopeAtRightSupport 返回右支座处斜率。
func (cat *Catenary) SlopeAtRightSupport() float64 {
	return cat.SlopeAt(cat.Span)
}

// AngleAt 返回悬链线在 x 处的倾角（弧度）。
func (cat *Catenary) AngleAt(x float64) float64 {
	return math.Atan(cat.SlopeAt(x))
}

// VerticalComponentAt 返回悬链线在 x 处张力的垂直分量 T·y'(x)。
// 支座处即支座垂直反力。
func (cat *Catenary) VerticalComponentAt(x float64) float64 {
	return cat.Tension * cat.SlopeAt(x)
}

// TensionMagnitudeAt 返回悬链线在 x 处的合力幅值 √(H² + V(x)²)。
func (cat *Catenary) TensionMagnitudeAt(x float64) float64 {
	v := cat.VerticalComponentAt(x)
	return math.Hypot(cat.Tension, v)
}

// CurvatureAt 返回 x 处的曲率半径 c·cosh²((x−xa)/c)。
func (cat *Catenary) CurvatureRadiusAt(x float64) float64 {
	u := (x - cat.vertexX) / cat.c
	return cat.c * math.Cosh(u) * math.Cosh(u)
}

// GeometrySummary 汇总常用几何量，供 CLI 扩展输出。
type GeometrySummary struct {
	SlopeLeft  float64 `json:"slope_left"`
	SlopeRight float64 `json:"slope_right"`
	AngleLeft  float64 `json:"angle_left_rad"`
	AngleRight float64 `json:"angle_right_rad"`
	VLeft      float64 `json:"vertical_tension_left"`
	VRight     float64 `json:"vertical_tension_right"`
	MaxTension float64 `json:"max_tension"`
}

// Summary 返回支点与最不利点的几何量汇总。
func (cat *Catenary) Summary() GeometrySummary {
	// 倾角在两支座处取极值（水平张力恒定，垂直分量随斜率单调）。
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
