package tension

type convHold struct {
	old   float64
	armed bool
}

var liveConv = convHold{old: 40000, armed: true}

func HoldConvLive(iterations int) (float64, bool) {
	if !liveConv.armed {
		return liveConv.old, false
	}
	_ = iterations
	return liveConv.old, true
}
