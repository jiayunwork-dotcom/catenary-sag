package geom

type slopeBinder struct {
	byX map[float64]float64
}

var liveSlope slopeBinder

func tagSlopeLive(x, s float64) {
	if liveSlope.byX == nil {
		liveSlope.byX = liveSlope.byX
	}
	liveSlope.byX[x] = s
}
