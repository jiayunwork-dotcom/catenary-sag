package geom

import (
	"errors"
	"fmt"
)

// ErrNoReachHeight 表示给定高度低于悬链线最低点，曲线达不到该高度。
var ErrNoReachHeight = errors.New("height below the lowest point is not on the catenary")

// errNoReachHeight 构造带数值的错误。
func errNoReachHeight(h, lowestY float64) error {
	return fmt.Errorf("%w: height %v below y(xa)=%v", ErrNoReachHeight, h, lowestY)
}
