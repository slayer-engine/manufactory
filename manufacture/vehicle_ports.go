package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/groom"
	"github.com/slayer-engine/scrith/maths"
)

// vehiclePort is a port through a plated hull: a round hole in the plate, an
// iron doubler round it, a forged brass ring and a pane as thick as a book.
// Whoever is inside has a port of their own at the same place.
type vehiclePort struct {
	Name string `yaml:"name"`
	// At is a place along the hull and an angle round it in degrees, nought to
	// starboard and ninety up, as a scar's ends are.
	At [2]float64 `yaml:"at"`
	// Radius is the clear glass's, in metres.
	Radius float64 `yaml:"radius"`
}

const (
	portDoubler = .22 // how far the doubler runs past the glass
	portEase    = .30 // and how far past that the plate is still pulled true
	portSleeve  = .26 // how far in the sleeve goes
)

var errPorts = errors.New("ports go in a plated hull, each with a name of its " +
	"own, a place on the hull and a radius of 0.1 to 0.6 metres")

// checkPorts says whether a part's ports can be cut.
func (spec vehiclePartSpec) checkPorts() error {
	names := map[string]bool{}
	for i, port := range spec.Ports {
		if spec.Shape != "plated-hull" || !vehicleName(port.Name) || names[port.Name] ||
			!vehicleValues(port.At[:], 10000) || !(port.Radius >= .1 && port.Radius <= .6) {
			return fmt.Errorf("port %q: %w", port.Name, errPorts)
		}
		names[port.Name] = true
		first, last := spec.Sections[0][0], spec.Sections[len(spec.Sections)-1][0]
		clear := port.Radius + portDoubler
		if port.At[0]-clear < first || port.At[0]+clear > last {
			return fmt.Errorf("port %q at %g runs off the hull, which goes from %g to %g",
				port.Name, port.At[0], first, last)
		}
		here, _ := hullAt(spec.Sections, port.At[0], port.At[1]*maths.Degree)
		for _, other := range spec.Ports[:i] {
			there, _ := hullAt(spec.Sections, other.At[0], other.At[1]*maths.Degree)
			if apart, want := here.Sub(there).Len(), clear+other.Radius+portDoubler; apart < want {
				return fmt.Errorf("ports %q and %q are %.2f m apart and need %.2f",
					port.Name, other.Name, apart, want)
			}
		}
	}
	return nil
}

// hullAt is a place on an unhurt hull, and the way out of it there.
func hullAt(rows [][]float64, z, angle float64) (at, out maths.Vec) {
	place := func(z, angle float64) maths.Vec {
		i := 1
		for i < len(rows)-1 && rows[i][0] < z {
			i++
		}
		a, c := rows[i-1], rows[i]
		t := min(max((z-a[0])/(c[0]-a[0]), 0), 1)
		at := func(k int) float64 { return a[k] + (c[k]-a[k])*t }
		s, k := math.Sincos(angle)
		return maths.V(at(1)*k, (at(2)+at(3))/2+s*(at(3)-at(2))/2, z)
	}
	const step = 1e-3
	at = place(z, angle)
	along := place(z+step, angle).Sub(place(z-step, angle))
	round := place(z, angle+step).Sub(place(z, angle-step))
	return at, round.Cross(along).Unit()
}

// cutPort is a port where it stands.
type cutPort struct {
	vehiclePort
	at, out maths.Vec
}

// cutPorts are a hull's ports where they stand.
func (spec vehiclePartSpec) cutPorts() []cutPort {
	cut := make([]cutPort, len(spec.Ports))
	for i, port := range spec.Ports {
		at, out := hullAt(spec.Sections, port.At[0], port.At[1]*maths.Degree)
		cut[i] = cutPort{vehiclePort: port, at: at, out: out}
	}
	return cut
}

// off is how far a place is from the port's axis, and the way from it. A place
// on the far side of the ship is not near it at all.
func (port cutPort) off(place maths.Vec) (float64, maths.Vec) {
	from := place.Sub(port.at)
	deep := from.Dot(port.out)
	if deep < -1 {
		return math.Inf(1), maths.Vec{}
	}
	flat := from.Sub(port.out.Scale(deep))
	return flat.Len(), flat
}

// hole is the radius of the plate's hole, a finger wider than the glass.
func (port cutPort) hole() float64 { return port.Radius + .02 }

// trued is a place on the plating with every port near it seen to: whole is
// how much of its hurts it keeps, and drawn is the place moved to the edge of a
// hole that passes close by it, so that the hole comes out round.
func trued(ports []cutPort, unhurt maths.Vec) (whole float64, drawn maths.Vec) {
	whole, drawn = 1, unhurt
	for _, port := range ports {
		far, way := port.off(unhurt)
		edge := port.Radius + portDoubler
		share := min(max((far-edge)/portEase, 0), 1)
		whole = min(whole, share*share*(3-2*share))
		if near := far - port.hole(); far > 0 && math.Abs(near) < platedCell/2 {
			drawn = unhurt.Sub(way.Scale(near / far))
		}
	}
	return whole, drawn
}

// pierced takes out of the plating the faces that a port's hole goes through.
func pierced(body *groom.Body, ports []cutPort) {
	if len(ports) == 0 {
		return
	}
	gone := make([]bool, len(body.Points))
	for i, place := range body.Points {
		for _, port := range ports {
			if far, _ := port.off(place); far < port.hole()-1e-6 {
				gone[i] = true
			}
		}
	}
	kept := body.Faces[:0]
	for _, face := range body.Faces {
		if !gone[face[0]] && !gone[face[1]] && !gone[face[2]] {
			kept = append(kept, face)
		}
	}
	body.Faces = kept
}

// portFittings are what goes round a port and in it.
func (b *showcaseBuild) portFittings(role slot, port cutPort) {
	r := port.Radius
	stands := maths.NewSubspace(port.at, maths.Upright(port.out), 1)
	ring := func(finish slot, outline ...[2]float64) {
		b.add(vehiclePartSpec{Outline: outline}.turned(), stands, finish)
	}
	wide := r + portDoubler
	ring(role, [2]float64{r, -portSleeve}, [2]float64{r + .035, -portSleeve},
		[2]float64{r + .035, -.07}, [2]float64{wide, -.07}, [2]float64{wide, .020},
		[2]float64{wide - .012, .032}, [2]float64{r, .032})
	ring(showcaseAgedBrass, [2]float64{r - .012, -.03}, [2]float64{r + .075, .028},
		[2]float64{r + .084, .046}, [2]float64{r + .070, .074}, [2]float64{r + .028, .090},
		[2]float64{r - .004, .082}, [2]float64{r - .012, .062})
	ring(showcaseClearGlass, [2]float64{0, -.012}, [2]float64{r, -.012}, [2]float64{r, .030},
		[2]float64{r * .5, .042}, [2]float64{0, .046})
	bolts := max(12, int(math.Round(fullTurn*(r+.15)/.13)))
	upright := maths.Rotation(maths.XAxis, -math.Pi/2)
	for i := range bolts {
		s, c := math.Sincos(fullTurn * float64(i) / float64(bolts))
		at := stands.Out(maths.V((r+.15)*c, .030, (r+.15)*s))
		b.add(dome(.019), maths.NewSubspace(at, stands.Orientation.Then(upright), 1), role)
	}
}
