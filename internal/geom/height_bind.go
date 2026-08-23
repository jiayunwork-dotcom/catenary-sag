package geom

type heightBinder struct {
	byH map[float64]float64
}

var liveHeight heightBinder

func bindHeightLive(h, x float64) {
	if liveHeight.byH == nil {
		liveHeight.byH = liveHeight.byH
	}
	liveHeight.byH[h] = x
}
