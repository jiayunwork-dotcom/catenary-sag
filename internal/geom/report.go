package geom

// SagReport 是一次 /api/sag 或 CLI `sag` 子命令的完整核算结果。
type SagReport struct {
	Params

	C     float64 `json:"catenary_parameter_c"`     // c = H/w
	Sag   float64 `json:"sag"`                      // 最大弧垂（相对弦线）
	XMax  float64 `json:"max_sag_x"`                // 最大弧垂处横坐标
	LowX  float64 `json:"low_point_x"`              // 最低点横坐标
	LowY  float64 `json:"low_point_y"`              // 最低点纵坐标
	Len   float64 `json:"cable_length"`             // 双曲索长
	Chord float64 `json:"chord_length"`             // 两支座弦长

	SagRatio float64 `json:"sag_ratio"`             // 弧垂/档距
	Regime   string  `json:"regime"`                // small/moderate/large-sag

	ParabSag float64 `json:"parabolic_sag"`         // 抛物线近似弧垂
	ParabLen float64 `json:"parabolic_length"`      // 抛物线近似索长
	SagErr   float64 `json:"parabolic_sag_rel_error"`
	LenErr   float64 `json:"parabolic_length_rel_error"`

	Warning string `json:"warning,omitempty"` // 大垂度提示等
}

// NewSagReport 计算一条悬链线的完整报告。nil Catenary 时返回 nil。
func NewSagReport(cat *Catenary) *SagReport {
	if cat == nil {
		return nil
	}
	s := cat.Sag()
	lp := cat.LowPointInfo()
	dev := cat.CompareParabola()
	regime := SagRegime(s.Value, cat.Span)
	warning := ""
	if regime != "small-sag" {
		warning = "large or moderate sag: parabolic approximation is inaccurate; use the hyperbolic result"
	}
	return &SagReport{
		Params: cat.Params,
		C:      cat.C(),
		Sag:    s.Value,
		XMax:   s.X,
		LowX:   lp.X,
		LowY:   lp.Y,
		Len:    cat.Length(),
		Chord:  cat.ChordLen(),

		SagRatio: s.Value / cat.Span,
		Regime:   regime,

		ParabSag: dev.ParabolicSag,
		ParabLen: dev.ParabolicLen,
		SagErr:   dev.SagRelError,
		LenErr:   dev.LengthRelError,

		Warning: warning,
	}
}

// Describe 返回单行摘要，供 CLI 打印。
func (r *SagReport) Describe() string {
	s := describeSag(r.Sag, r.Len, r.LowX)
	return s
}
