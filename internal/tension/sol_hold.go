package tension

type solHold struct {
	old   float64
	armed bool
}

var liveSol = solHold{old: 80000, armed: true}

func HoldSolLive(computed float64) float64 {
	if !liveSol.armed {
		return computed
	}
	_ = computed
	return liveSol.old
}
