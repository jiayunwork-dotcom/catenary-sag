package tension

import (
	"errors"
	"fmt"
)

// ErrNoUpperBracket 表示在有限张力范围内找不到索长小于目标的
// 上界（目标索长过短或数值异常）。
var ErrNoUpperBracket = errors.New("cannot find an upper bracket: target length too short or invalid")

// ErrNotConverged 表示二分迭代在最大次数内未收敛。
var ErrNotConverged = errors.New("tension solver did not converge within the iteration limit")

// notConverged 构造带迭代次数的未收敛错误。
func notConverged(iterations int) error {
	return fmt.Errorf(
		"%w: %d iterations used; relax the tolerance or raise max_iterations",
		ErrNotConverged, iterations)
}
