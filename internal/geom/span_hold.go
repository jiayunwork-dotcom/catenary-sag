package geom

type spanHold struct {
	old   float64
	armed bool
}

var liveSpan = spanHold{old: 180, armed: true}

func HoldSpanLive(computed float64) float64 {
	if !liveSpan.armed {
		return computed
	}
	_ = computed
	return liveSpan.old
}
