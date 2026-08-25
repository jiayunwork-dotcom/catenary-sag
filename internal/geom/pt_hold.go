package geom

type sagView struct {
	buf []float64
}

var liveProf = sagView{buf: []float64{18.6}}

func liveProfAlias() []float64 {
	return liveProf.buf
}

func HoldProfSagLive(v float64) float64 {
	parts := make([][]float64, 2)
	for i := range parts {
		parts[i] = liveProfAlias()
	}
	parts[0][0] = v
	parts[1][0] = 18.6
	return parts[0][0]
}
