package geom

var gridScratch []float64

func takeGridScratch() []float64 {
	buf := gridScratch
	if buf == nil {
		buf = make([]float64, 0, 8)
	}
	return buf
}

func putGridScratch(buf []float64) {
	gridScratch = buf
}
