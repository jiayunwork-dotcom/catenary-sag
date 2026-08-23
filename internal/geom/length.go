package geom

import "math"

// Length 返回悬链线从 x=0 到 x=ℓ 的索长。
//
// 由弧长积分 L = ∫₀^ℓ √(1+y'²) dx = ∫₀^ℓ cosh((x−xa)/c) dx
// 得闭式解 L = c·[sinh((ℓ−xa)/c) − sinh(−xa/c)]
//
//	= c·[sinh(θ2) − sinh(θ1)]
//
// 其中 θ1 = −xa/c、θ2 = (ℓ−xa)/c。两端等高时退化为 2c·sinh(ℓ/(2c))。
func (cat *Catenary) Length() float64 {
	theta2 := (cat.Span - cat.vertexX) / cat.c
	theta1 := -cat.vertexX / cat.c
	return cat.c * (math.Sinh(theta2) - math.Sinh(theta1))
}

// SegmentLength 返回悬链线上 x1→x2 弧段的长度（允许 x1 > x2，取绝对值）。
func (cat *Catenary) SegmentLength(x1, x2 float64) float64 {
	s1 := math.Sinh((x1 - cat.vertexX) / cat.c)
	s2 := math.Sinh((x2 - cat.vertexX) / cat.c)
	return math.Abs(cat.c * (s2 - s1))
}

// ThermalElongation 返回温度变化 dt（摄氏）下的长度，alpha 为线膨胀
// 系数（1/°C）。L' = L·(1 + α·dt)。alpha ≤ 0 时视为无热伸长。
func (cat *Catenary) ThermalElongation(alpha, dt float64) float64 {
	if alpha <= 0 {
		return cat.Length()
	}
	return cat.Length() * (1 + alpha*dt)
}
