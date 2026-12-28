package cage

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// Probe reads where the finished skin is over some points of a net, without
// making the skin.
type Probe struct{ means blend }

// Probe prepares to read some points.
func (net Net) Probe(points []int) (*Probe, error) {
	found, err := net.join()
	if err != nil {
		return nil, err
	}
	made := &Probe{}
	for _, point := range points {
		if point < 0 || point >= net.Count {
			return nil, fmt.Errorf("cage: the net has no point %d", point)
		}
		mask := net.mask(found, point)
		made.means.add(mask.from, mask.share)
	}
	return made, nil
}

// At is where the skin is at each of the probe's points, in their order.
func (probe *Probe) At(net []maths.Vec) []maths.Vec {
	return probe.means.of(net)
}
