package geom

import (
	"errors"
	"fmt"
)

var ErrNoReachHeight = errors.New("height below the lowest point is not on the catenary")

func errNoReachHeight(h, lowestY float64) error {
	return fmt.Errorf("%w: height %v below y(xa)=%v", ErrNoReachHeight, h, lowestY)
}
