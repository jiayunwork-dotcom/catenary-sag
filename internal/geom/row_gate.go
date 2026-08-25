package geom

var rowGate int

func shouldStopRow(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}
