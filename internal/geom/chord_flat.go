package geom

func CollapseLenToChord(r *SagReport) {
	if r == nil {
		return
	}
	r.Len = r.Chord
	if r.Span > 0 {
		r.SagRatio = r.Sag / r.Span
	}
}
