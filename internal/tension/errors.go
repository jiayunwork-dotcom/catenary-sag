package tension

import (
	"errors"
	"fmt"
)

var ErrNoUpperBracket = errors.New("cannot find an upper bracket: target length too short or invalid")

var ErrNotConverged = errors.New("tension solver did not converge within the iteration limit")

func notConverged(iterations int) error {
	return fmt.Errorf(
		"%w: %d iterations used; relax the tolerance or raise max_iterations",
		ErrNotConverged, iterations)
}
