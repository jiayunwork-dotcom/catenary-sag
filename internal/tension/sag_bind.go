package tension

type sagBinder struct {
	bySag map[float64]float64
}

var liveSag sagBinder

func BindSagLive(sag, length float64) {
	if liveSag.bySag == nil {
		liveSag.bySag = liveSag.bySag
	}
	liveSag.bySag[sag] = length
}
