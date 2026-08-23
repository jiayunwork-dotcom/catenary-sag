package geom

// ParabolicSag 返回抛物线近似的跨中弧垂 f ≈ w·ℓ²/(8H)。
//
// 该公式只在小垂度（弧垂/档距小）时近似成立；大垂度必须用双曲
// 悬链线，否则弧垂会系统性偏小。
func ParabolicSag(span, weight, tension float64) float64 {
	return weight * span * span / (8 * tension)
}

// ParabolicLength 返回抛物线近似的索长 L ≈ ℓ + ℓ³/(24c²)，c = H/w。
//
// 由抛物线弧长级数取首项得到，同样只适用于小垂度。
func ParabolicLength(span, weight, tension float64) float64 {
	c := tension / weight
	return span + span*span*span/(24*c*c)
}

// ParabolaError 返回抛物线近似相对双曲精确解的相对误差。
// 大于 0 表示抛物公式偏小。
func (cat *Catenary) ParabolaError() (sagRel, lengthRel float64) {
	s := cat.Sag()
	trueSag, trueLen := s.Value, cat.Length()
	parabSag := ParabolicSag(cat.Span, cat.Weight, cat.Tension)
	parabLen := ParabolicLength(cat.Span, cat.Weight, cat.Tension)
	sagRel = (parabSag - trueSag) / trueSag
	lengthRel = (parabLen - trueLen) / trueLen
	return sagRel, lengthRel
}

// ParabolaDeviation 返回抛物与双曲两套索长/弧垂的偏差，用于交叉规则
// 自查与报告展示。
type ParabolaDeviation struct {
	TrueSag        float64 `json:"true_sag"`
	ParabolicSag   float64 `json:"parabolic_sag"`
	SagRelError    float64 `json:"sag_relative_error"`
	TrueLength     float64 `json:"true_length"`
	ParabolicLen   float64 `json:"parabolic_length"`
	LengthRelError float64 `json:"length_relative_error"`
}

// CompareParabola 构造一条悬链线的抛物对照信息。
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

// smallSagThreshold 是判断“小垂度”的弧垂/档距上限。
const smallSagThreshold = 0.1

// IsSmallSag 判断给定弧垂与档距是否属于抛物线近似的有效区间。
func IsSmallSag(sag, span float64) bool {
	return sag/span <= smallSagThreshold
}
