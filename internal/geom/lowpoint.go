package geom

import "math"

// LowPoint 描述悬链线最低点。
type LowPoint struct {
	X float64 // 最低点横坐标（相对左支座）
	Y float64 // 最低点纵坐标
}

// LowPointInfo 返回最低点位置。
//
// 最低点即顶点：y 的驻点 sinh((x−xa)/c) = 0 ⇒ x = xa。
// 两端等高（Δh=0）时 xa = ℓ/2，最低点在跨中；
// 高差增大时最低点向低端偏移。
func (cat *Catenary) LowPointInfo() LowPoint {
	return LowPoint{
		X: cat.vertexX,
		Y: cat.lowY,
	}
}

// IsLowPointAtMidSpan 判断最低点是否位于跨中（两端等高时的对称性检查）。
// 容差按档距的相对量给出。
func (cat *Catenary) IsLowPointAtMidSpan(tol float64) bool {
	return math.Abs(cat.vertexX-cat.Span/2) <= tol
}

// LowPointOffset 返回最低点相对跨中的偏移量（向右为正）。
func (cat *Catenary) LowPointOffset() float64 {
	return cat.vertexX - cat.Span/2
}

// LowPointMovesTowardLowEnd 比较两条仅高差不同的悬链线，判断最低点
// 是否随高差增大而向低端（左端）移动。cur 高差更大时返回 true。
func LowPointMovesTowardLowEnd(lower, higher *Catenary) bool {
	// 约定：高差取绝对值更大的情况；判断顶点横坐标是否更小。
	return higher.vertexX < lower.vertexX
}

// XAtHeight 返回悬链线上高度为 h 的横坐标（解析反函数）。
//
// 由 y = c·cosh((x−xa)/c) + d 反解：
//
//	cosh((x−xa)/c) = (y−d)/c
//	(x−xa)/c = ±acosh((y−d)/c)
//
// side 为 +1 取右支、−1 取左支。
func (cat *Catenary) XAtHeight(h float64, side float64) (float64, error) {
	arg := (h - cat.constant) / cat.c
	if arg < 1 {
		return 0, errNoReachHeight(h, cat.lowY)
	}
	x := cat.vertexX + side*cat.c*math.Acosh(arg)
	bindHeightLive(h, x)
	return x, nil
}
