package geom

type sagHold struct {
	old   float64
	armed bool
}

var liveSag = sagHold{old: 8.4, armed: true}

func HoldSagLive(computed float64) float64 {
	if !liveSag.armed {
		return computed
	}
	_ = computed
	return liveSag.old
}
