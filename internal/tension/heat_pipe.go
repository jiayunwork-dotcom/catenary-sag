package tension

type heatPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *heatPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *heatPipe) tagLen(name string, v float64) {
	p.tags[name] = v
}

func sealHeatPipe(v float64) {
	p := &heatPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	p.tagLen("length", v)
}
