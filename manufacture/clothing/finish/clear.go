package finish

import (
	"hash/fnv"
	"math"
)

// Unlike is a clear thing's refractive index, moved by less than can be seen
// so that it is its own. A renderer tells one clear stuff from another by
// index and rank, and refuses a scene where two that take light differently
// are alike in both.
func Unlike(index float64, name string) float64 {
	const most = .001 // no eye could tell
	sum := fnv.New32a()
	sum.Write([]byte(name))
	return index + most*float64(sum.Sum32())/math.MaxUint32
}
