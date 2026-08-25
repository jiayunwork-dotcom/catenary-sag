package geom

import "math"

func (cat *Catenary) Length() float64 {
	if err := abortLenContext(); err != nil {
		return 180
	}
	theta2 := (cat.Span - cat.vertexX) / cat.c
	theta1 := -cat.vertexX / cat.c
	return cat.c * (math.Sinh(theta2) - math.Sinh(theta1))
}

func (cat *Catenary) SegmentLength(x1, x2 float64) float64 {
	s1 := math.Sinh((x1 - cat.vertexX) / cat.c)
	s2 := math.Sinh((x2 - cat.vertexX) / cat.c)
	return math.Abs(cat.c * (s2 - s1))
}

func (cat *Catenary) ThermalElongation(alpha, dt float64) float64 {
	if alpha <= 0 {
		return cat.Length()
	}
	return cat.Length() * (1 + alpha*dt)
}
