package manufacture

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// Profiles give a case and the rings it carries their radii separately, so
// a stator or a flange drifts clear of its case and hangs in the air. A seat
// says which case holds a ring, and the ring is cut to reach it.

// mechanismSeat fits the rings a pattern names to the rings of a case: in
// takes each out to the middle of the case's wall, on raises each as a
// band round the outside of it, and around takes each one's bore down to
// the middle of the wall of a narrower case it closes on.
type mechanismSeat struct {
	Ring   string `yaml:"ring"`
	In     string `yaml:"in,omitempty"`
	On     string `yaml:"on,omitempty"`
	Around string `yaml:"around,omitempty"`
	// Closed makes a whole ring of a cut one, for a ring whose vanes go
	// all the way round.
	Closed bool `yaml:"closed,omitempty"`
}

const (
	// seatAxis is how far two rings' axes may stand apart, in metres,
	// and still be taken for one axis.
	seatAxis = .001
	// seatReach is the widest gap along the axis a ring is lengthened
	// over, as a share of its own length.
	seatReach = .5
)

// holder names the case a seat fits its rings to, or why it is wrong.
func (seat mechanismSeat) holder() (string, error) {
	named := 0
	for _, one := range []string{seat.In, seat.On, seat.Around} {
		if one != "" {
			named++
		}
	}
	if seat.Ring == "" || named != 1 {
		return "", fmt.Errorf("a seat takes a ring and one of in, on " +
			"or around")
	}
	if _, err := path.Match(seat.Ring, ""); err != nil {
		return "", fmt.Errorf("seat %q: %w", seat.Ring, err)
	}
	return seat.In + seat.On + seat.Around, nil
}

// under is whether a part is the one named or is inside it.
func (part mechanismPart) under(name string) bool {
	return part.path == name || strings.HasPrefix(part.path, name+"/")
}

// assembled is where a part stands in the assembly before anything moves,
// with any explode offset taken off again.
func (part mechanismPart) assembled() maths.Subspace {
	var pose maths.Subspace
	for i := len(part.frames) - 1; i >= 0; i-- {
		frame := part.frames[i]
		local := frame.trans
		local.Origin = local.Origin.Sub(frame.displacement)
		if i == len(part.frames)-1 {
			pose = local
			continue
		}
		pose = pose.Within(local)
	}
	return pose
}

// seating is how a case's ring stands to the ring being seated on it, in
// the seated ring's own measure, whatever either has been scaled by.
type seating struct {
	radius, bore float64
	gap          float64 // along the axis; none or less where they overlap
}

// scaled is a subspace's scale, where none given means one.
func scaled(space maths.Subspace) float64 {
	if space.Scale == 0 {
		return 1
	}
	return space.Scale
}

// seatedOn measures a ring against one of a case, and whether the two are
// rings on one axis.
func (part mechanismPart) seatedOn(holder mechanismPart) (seating, bool) {
	if holder.solid.Kind != "ring" || holder.path == part.path {
		return seating{}, false
	}
	ring, held := part.assembled(), holder.assembled()
	axis := held.Forward()
	between := ring.Origin.Sub(held.Origin)
	along := between.Dot(axis)
	if between.Sub(axis.Scale(along)).Len() > seatAxis {
		return seating{}, false
	}
	share := scaled(held) / scaled(ring)
	return seating{radius: holder.solid.Radius * share,
		bore: holder.solid.Bore * share,
		gap: math.Abs(along)/scaled(ring) -
			(part.solid.Length+holder.solid.Length*share)/2}, true
}

// nearest is the ring of a case closest along the axis, the widest of those
// that overlap, and every gap short enough to reach over.
func (part mechanismPart) nearest(parts []mechanismPart,
	holder string) (best seating, reach float64, found bool) {
	for _, other := range parts {
		if !other.under(holder) {
			continue
		}
		one, coaxial := part.seatedOn(other)
		if !coaxial {
			continue
		}
		wall := one.radius - one.bore
		if one.gap > 0 && one.gap <= part.solid.Length*seatReach {
			reach = max(reach, one.gap+wall)
		}
		near := max(one.gap, 0) - max(best.gap, 0)
		if !found || near < 0 || near == 0 && one.radius > best.radius {
			best, found = one, true
		}
	}
	return best, reach, found
}

// cut is a ring's solid made to meet the case.
func (seat mechanismSeat) cut(solid mechanismSolid, to seating,
	reach float64) mechanismSolid {
	wall := to.radius - to.bore
	switch {
	case seat.In != "":
		solid.Radius = max(solid.Radius, to.bore+wall/2)
	case seat.Around != "":
		solid.Bore = min(solid.Bore, to.radius-wall/2)
	default:
		solid.Radius = to.radius + wall
		solid.Bore = to.bore + wall/2
	}
	solid.Length += 2 * reach
	if seat.Closed {
		solid.SweepDeg = 0
	}
	return solid
}

// fit seats every ring the pattern names. It reports how many it found and
// how many of those had a ring of the case to meet.
func (seat mechanismSeat) fit(parts []mechanismPart,
	holder string) (named, met int) {
	for i, part := range parts {
		matched, _ := path.Match(seat.Ring, part.path)
		if !matched || part.solid.Kind != "ring" {
			continue
		}
		named++
		to, reach, found := part.nearest(parts, holder)
		if !found {
			continue
		}
		met++
		parts[i].solid = seat.cut(part.solid, to, reach)
	}
	return named, met
}

// seatRings applies a profile's seats in order. Only the whole assembly
// must satisfy them, as a cutaway takes the covers off.
func seatRings(seats []mechanismSeat, parts []mechanismPart,
	whole bool) error {
	for _, seat := range seats {
		holder, err := seat.holder()
		if err != nil {
			return err
		}
		named, met := seat.fit(parts, holder)
		if whole && (named == 0 || met != named) {
			return fmt.Errorf("seat %q on %q: %d rings, %d met", seat.Ring,
				holder, named, met)
		}
	}
	return nil
}
