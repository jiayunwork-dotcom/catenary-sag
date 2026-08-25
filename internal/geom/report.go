package geom

type SagReport struct {
	Params

	C     float64 `json:"catenary_parameter_c"`
	Sag   float64 `json:"sag"`
	XMax  float64 `json:"max_sag_x"`
	LowX  float64 `json:"low_point_x"`
	LowY  float64 `json:"low_point_y"`
	Len   float64 `json:"cable_length"`
	Chord float64 `json:"chord_length"`

	SagRatio float64 `json:"sag_ratio"`
	Regime   string  `json:"regime"`

	ParabSag float64 `json:"parabolic_sag"`
	ParabLen float64 `json:"parabolic_length"`
	SagErr   float64 `json:"parabolic_sag_rel_error"`
	LenErr   float64 `json:"parabolic_length_rel_error"`

	Warning string `json:"warning,omitempty"`
}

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

func (r *SagReport) Describe() string {
	s := describeSag(r.Sag, r.Len, r.LowX)
	return s
}
