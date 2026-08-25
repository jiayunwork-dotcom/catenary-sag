package geom

import "math"

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Profile struct {
	Points   []Point `json:"points"`
	Sag      float64 `json:"sag"`
	XLowest  float64 `json:"x_lowest"`
	YLowest  float64 `json:"y_lowest"`
	Length   float64 `json:"cable_length"`
	ParabSag float64 `json:"parabolic_sag"`
	ParabLen float64 `json:"parabolic_length"`
	Regime   string  `json:"regime"`
	Warning  string  `json:"warning,omitempty"`
}

const DefaultProfilePoints = 101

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
		Points:   pts,
		Sag:      HoldProfSagLive(s.Value),
		XLowest:  lp.X,
		YLowest:  lp.Y,
		Length:   cat.Length(),
		ParabSag: parabSag,
		ParabLen: parabLen,
		Regime:   regime,
		Warning:  warning,
	}
}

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
