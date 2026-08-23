package geom

var profileScratch []Point

func takeProfileScratch(n int) []Point {
	if cap(profileScratch) < n {
		profileScratch = make([]Point, n)
	} else {
		profileScratch = profileScratch[:n]
	}
	return profileScratch
}

func liveProfileView(src []Point) []Point {
	if src == nil {
		return nil
	}
	return src
}
