package geom

import "math"

// Point 是悬链线剖面上的一个采样点。
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Profile 是悬链线沿档距的离散化结果。
type Profile struct {
	Points []Point `json:"points"`
	// 数值结果与 Sag 一致，便于前端直接取用。
	Sag       float64 `json:"sag"`
	XLowest   float64 `json:"x_lowest"`
	YLowest   float64 `json:"y_lowest"`
	Length    float64 `json:"cable_length"`
	ParabSag  float64 `json:"parabolic_sag"`
	ParabLen  float64 `json:"parabolic_length"`
	Regime    string  `json:"regime"`
	Warning   string  `json:"warning,omitempty"`
}

// DefaultProfilePoints 是缺省采样点数。
const DefaultProfilePoints = 101

// Sample 生成从 x=0 到 x=ℓ 的 n 个等距采样点（含两端）。
// n ≤ 1 时回退到 DefaultProfilePoints。
func (cat *Catenary) Sample(n int) []Point {
	if n <= 1 {
		n = DefaultProfilePoints
	}
	pts := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		x := cat.Span * float64(i) / float64(n-1)
		pts = append(pts, Point{X: x, Y: cat.Y(x)})
	}
	return pts
}

// BuildProfile 构造包含数值摘要的剖面结果。
func (cat *Catenary) BuildProfile(n int) Profile {
	pts := cat.Sample(n)
	s := cat.Sag()
	parabSag := ParabolicSag(cat.Span, cat.Weight, cat.Tension)
	parabLen := ParabolicLength(cat.Span, cat.Weight, cat.Tension)
	regime := SagRegime(s.Value, cat.Span)
	warning := ""
	if regime != "small-sag" {
		warning = "large or moderate sag: parabolic approximation is not accurate"
	}
	lp := cat.LowPointInfo()
	return Profile{
		Points:     pts,
		Sag:        s.Value,
		XLowest:    lp.X,
		YLowest:    lp.Y,
		Length:     cat.Length(),
		ParabSag:   parabSag,
		ParabLen:   parabLen,
		Regime:     regime,
		Warning:    warning,
	}
}

// MinMaxY 返回采样点纵坐标范围，供前端定绘图比例。
func (p *Profile) MinMaxY() (min, max float64) {
	min, max = math.Inf(1), math.Inf(-1)
	for _, pt := range p.Points {
		if pt.Y < min {
			min = pt.Y
		}
		if pt.Y > max {
			max = pt.Y
		}
	}
	return min, max
}
