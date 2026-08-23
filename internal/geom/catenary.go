package geom

import (
	"math"
)

// Catenary 表示一条确定几何参数的悬链线。
//
// 曲线方程为 y(x) = c·cosh((x−vertexX)/c) + constant，其中：
//
//	c = H/w 为悬链线参数；
//	vertexX 为最低点（顶点）横坐标；
//	constant 由“左支座高度为 0”的约定确定，即 y(0) = 0。
type Catenary struct {
	Params

	c         float64 // H/w，悬链线参数
	vertexX   float64 // 最低点横坐标
	constant  float64 // 曲线常数项 d
	lowY      float64 // 最低点纵坐标 y(vertexX)
	chordLen  float64 // 两支座之间的弦长
	halfArg   float64 // ℓ/(2c)，两端等高水平下的双曲参数
	sinhHalf  float64 // sinh(ℓ/(2c))，多处复用
}

// NewCatenary 校验并构造一条悬链线。非法输入返回 error。
func NewCatenary(p Params) (*Catenary, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return buildCatenary(p), nil
}

// buildCatenary 假定输入已经校验通过，完成几何量的闭式推导。
func buildCatenary(p Params) *Catenary {
	c := p.Tension / p.Weight
	halfArg := p.Span / (2 * c)
	sinhHalf := math.Sinh(halfArg)
	// 由 y(0) 与 y(ℓ) 的高差闭合条件解出顶点偏移：
	//   Δh = −2c·sinh((xa−ℓ/2)/c)·sinh(ℓ/(2c))
	vertexX := p.Span/2 + c*math.Asinh(-p.HeightDiff/(2*c*sinhHalf))
	constant := -c * math.Cosh(vertexX/c)
	lowY := c + constant
	return &Catenary{
		Params:    p,
		c:         c,
		vertexX:   vertexX,
		constant:  constant,
		lowY:      lowY,
		chordLen:  math.Hypot(p.Span, p.HeightDiff),
		halfArg:   halfArg,
		sinhHalf:  sinhHalf,
	}
}

// C returns 悬链线参数 c = H/w。
func (cat *Catenary) C() float64 { return cat.c }

// VertexX 返回最低点（顶点）横坐标，可能落在档距区间之外
// （高差很大时最低点偏向低端，甚至越过低端支座）。
func (cat *Catenary) VertexX() float64 { return cat.vertexX }

// ChordLen 返回两支座之间弦长 √(ℓ²+Δh²)。
func (cat *Catenary) ChordLen() float64 { return cat.chordLen }

// Y 返回悬链线在横坐标 x 处的高度（左支座高度为 0）。
func (cat *Catenary) Y(x float64) float64 {
	return cat.c*math.Cosh((x-cat.vertexX)/cat.c) + cat.constant
}

// YAtLowest 返回最低点的纵坐标，等于 c + constant。
func (cat *Catenary) YAtLowest() float64 { return cat.lowY }

// HeightAt 返回右支座处的高度，应等于 Params.HeightDiff。
func (cat *Catenary) HeightAt(span float64) float64 { return cat.Y(span) }
