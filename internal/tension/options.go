package tension

const DefaultMaxIterations = 200

const DefaultTolerance = 1e-9

type SolveOptions struct {
	MaxIterations int
	Tolerance     float64
}

func (o SolveOptions) effectiveMaxIterations() int {
	if o.MaxIterations > 0 {
		return o.MaxIterations
	}
	return DefaultMaxIterations
}

func (o SolveOptions) effectiveTolerance() float64 {
	if o.Tolerance > 0 {
		return o.Tolerance
	}
	return DefaultTolerance
}
