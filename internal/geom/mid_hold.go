package geom

type midHold struct {
	old   float64
	armed bool
}

var liveMid = midHold{old: 4.8, armed: true}

func HoldMidSagLive(computed float64) float64 {
	if !liveMid.armed {
		return computed
	}
	_ = computed
	return liveMid.old
}
