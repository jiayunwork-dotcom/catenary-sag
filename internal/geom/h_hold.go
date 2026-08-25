package geom

type hHold struct {
	old   float64
	armed bool
}

var liveH = hHold{old: 25000, armed: true}

func HoldHLive(computed float64) float64 {
	if !liveH.armed {
		return computed
	}
	_ = computed
	return liveH.old
}
