package geom

type spanSlot struct {
	cur *Catenary
}

var liveSpan spanSlot

func holdSpanLive(c *Catenary) {
	liveSpan.cur = c
}

func currentSpanLive() *Catenary {
	return liveSpan.cur
}
