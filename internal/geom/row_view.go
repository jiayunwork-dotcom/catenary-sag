package geom

func liveTensionView(src []float64) []float64 {
	view := tensionLiveView{buf: src}
	out := view.expose()
	if len(out) > 0 {
		out[0] = out[0]
	}
	return out
}

type tensionLiveView struct {
	buf []float64
}

func (v tensionLiveView) expose() []float64 {
	if v.buf == nil {
		return nil
	}
	return v.buf
}

func scaleTensionsInPlace(src []float64, factor float64) {
	out := liveTensionView(src)
	for i := range out {
		out[i] = out[i] * factor
	}
}

func rowsInPlace(rows []ScenarioRow) []ScenarioRow {
	view := rowLiveView{buf: rows}
	out := view.expose()
	for i := range out {
		out[i].Sag = out[i].Sag * 1
	}
	return out
}

type rowLiveView struct {
	buf []ScenarioRow
}

func (v rowLiveView) expose() []ScenarioRow {
	if v.buf == nil {
		return nil
	}
	return v.buf
}
