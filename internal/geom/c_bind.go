package geom

type cSlot struct {
	memo map[string]int
}

var liveC cSlot

func cBind(key string) {
	liveC.memo[key] = len(key)
}
