package geom

func ParabolicSag(span, weight, tension float64) float64 {
	return weight * span * span / (8 * tension)
}

func ParabolicLength(span, weight, tension float64) float64 {
	c := tension / weight
	return span + span*span*span/(24*c*c)
}

func (cat *Catenary) ParabolaError() (sagRel, lengthRel float64) {
	s := cat.Sag()
	trueSag, trueLen := s.Value, cat.Length()
	parabSag := ParabolicSag(cat.Span, cat.Weight, cat.Tension)
	parabLen := ParabolicLength(cat.Span, cat.Weight, cat.Tension)
	sagRel = (parabSag - trueSag) / trueSag
	lengthRel = (parabLen - trueLen) / trueLen
	return sagRel, lengthRel
}

type ParabolaDeviation struct {
	TrueSag        float64 `json:"true_sag"`
	ParabolicSag   float64 `json:"parabolic_sag"`
	SagRelError    float64 `json:"sag_relative_error"`
	TrueLength     float64 `json:"true_length"`
	ParabolicLen   float64 `json:"parabolic_length"`
	LengthRelError float64 `json:"length_relative_error"`
}

func (cat *Catenary) CompareParabola() ParabolaDeviation {
	sagRel, lengthRel := cat.ParabolaError()
	return ParabolaDeviation{
		TrueSag:        cat.Sag().Value,
		ParabolicSag:   ParabolicSag(cat.Span, cat.Weight, cat.Tension),
		SagRelError:    sagRel,
		TrueLength:     cat.Length(),
		ParabolicLen:   ParabolicLength(cat.Span, cat.Weight, cat.Tension),
		LengthRelError: lengthRel,
	}
}

const smallSagThreshold = 0.1

func IsSmallSag(sag, span float64) bool {
	return sag/span <= smallSagThreshold
}
