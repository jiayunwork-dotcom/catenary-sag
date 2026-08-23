package geom

import "math"

// Sag 一次核算的弧垂结果。
type Sag struct {
	// Value 是悬链线相对两支座连线（弦线）的最大垂直落差。
	// 两端等高时退化为跨中弧垂 c·(cosh(ℓ/(2c))−1)。
	Value float64
	// X 是最大落差发生处的横坐标。两端等高时为跨中 ℓ/2。
	X float64
	// Y 是悬链线在 X 处的高度。
	Y float64
	// ChordY 是弦线在 X 处的高度。
	ChordY float64
}

// Sag 计算悬链线相对弦线的最大垂直落差。
//
// 落差函数 D(x) = (Δh/ℓ)·x − y(x) 的驻点满足
//
//	sinh((x−xa)/c) = Δh/ℓ
//
// 由此得到 x* = xa + c·asinh(Δh/ℓ)，D(x*) 即最大弧垂。
func (cat *Catenary) Sag() Sag {
	r := cat.HeightDiff / cat.Span
	xStar := cat.vertexX + cat.c*math.Asinh(r)
	yStar := cat.Y(xStar)
	chordStar := r * xStar
	return Sag{
		Value:   chordStar - yStar,
		X:       xStar,
		Y:       yStar,
		ChordY:  chordStar,
	}
}

// MidSpanSag 返回跨中处的弧垂（相对弦线），用于与经典公式对照。
func (cat *Catenary) MidSpanSag() float64 {
	mid := cat.Span / 2
	return cat.chordYAt(mid) - cat.Y(mid)
}

// chordYAt 返回弦线在 x 处的高度（左支座高度为 0）。
func (cat *Catenary) chordYAt(x float64) float64 {
	return cat.HeightDiff * x / cat.Span
}

// SagRatio 返回弧垂与档距之比。工程上该比值小时抛物线近似才成立。
func (cat *Catenary) SagRatio() float64 {
	return cat.Sag().Value / cat.Span
}

// SagRegime 按弧垂/档距比值划分小垂度 / 中垂度 / 大垂度三个区段。
// 抛物线近似 wℓ²/(8H) 只在“小垂度”区段可用。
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

// ParabolaUsable 判断抛物线近似在当前算例下是否可用。
// 返回说明文字，空串表示可用。
func (cat *Catenary) ParabolaUsable() string {
	s := cat.Sag()
	regime := SagRegime(s.Value, cat.Span)
	if regime != "small-sag" {
		return "parabolic approximation w*l^2/(8H) is only valid for small sag/span; using hyperbolic catenary"
	}
	return ""
}
