package visage

import (
	"embed"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry/cage"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

// The usual adult: where the skin is, in millimetres, at the places a sculptor
// would mark first. The grid goes round the head, and the rings round the
// mouth, the nostrils, the ears and the eyes.
//
//go:embed grid.yaml nose.yaml mouth.yaml ear.yaml eye.yaml
var sculptFiles embed.FS

// place is a point as a file gives it.
type place [3]float64

// vec is the place as a vector.
func (at place) vec() maths.Vec { return maths.V(at[0], at[1], at[2]) }

// sculpt is the file.
type sculpt struct {
	// Rows are the grid's: by row, then by column from the front's middle.
	Rows map[int]map[int]place `yaml:"rows"`
	Firm []firmPatch           `yaml:"firm"`
	// Crown is the cap's, by how far across and back, from the front's left.
	Crown map[int]map[int]place `yaml:"crown"`
	// Rings are a feature's rings from the outside in, each by its place
	// round. Places left out lie on a smooth curve through the others.
	Rings map[string][]map[int]place `yaml:"rings"`
	Ear   earStand                   `yaml:"ear"`
	Eye   eyeSculpt                  `yaml:"eye"`
}

// earStand is how the ear stands on the head. Its rings are given in its own
// space: back along it, up along it, and out from it.
type earStand struct {
	At   place   `yaml:"at"`
	Lean float64 `yaml:"lean"` // of its top backward, in degrees
	Out  float64 `yaml:"out"`  // of its back edge from the head, in degrees
}

// out is a place in the ear's space as a place on the head.
func (stand earStand) out(at place) maths.Vec {
	leanSine, leanCosine := math.Sincos(stand.Lean * maths.Degree)
	outSine, outCosine := math.Sincos(stand.Out * maths.Degree)
	up := maths.V(0, leanCosine, -leanSine)
	back := maths.V(outSine, 0, -outCosine)
	back = back.Sub(up.Scale(back.Dot(up))).Unit()
	return stand.At.vec().Add(back.Scale(at[0])).Add(up.Scale(at[1])).
		Add(back.Cross(up).Scale(at[2]))
}

// pinned is a net point, where the skin over it belongs, and how hard it is
// held there.
type pinned struct {
	point int
	at    maths.Vec
	firm  float64
}

// mould is the usual adult's net, stood: what every person starts from.
type mould struct {
	frame *frame
	file  sculpt
	// points is where the net stands.
	points []maths.Vec
	// pins are what it was solved from.
	pins []pinned
	// earRings are the ear's rings in its own space, every place filled in.
	earRings [][]place
}

// eyeRings is how many rings the eye's opening has inside it.
const eyeRings = 10

// theMould is the usual adult, made once.
var theMould = sync.OnceValues(func() (*mould, error) {
	return readMould(sculptFiles)
})

// readMould stands the net from its files, each of which has a part of it.
func readMould(files fs.FS) (*mould, error) {
	made := &mould{}
	names, err := fs.Glob(files, "*.yaml")
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(raw, &made.file); err != nil {
			return nil, fmt.Errorf("visage: %s: %w", name, err)
		}
	}
	counts := map[string]int{"eye": eyeRings}
	for name, rings := range made.file.Rings {
		counts[name] = len(rings)
	}
	made.frame = newFrame(counts)
	if err := made.pinAll(); err != nil {
		return nil, err
	}
	return made, made.settle()
}

// settles is how many times the net is stood. The first time every edge
// counts alike; after that bending is measured by the lengths the net had.
const settles = 3

// settle stands the net so that its skin goes through the pins.
func (made *mould) settle() error {
	holds := make([]cage.Hold, len(made.pins))
	places := make([]maths.Vec, len(made.pins))
	for i, pin := range made.pins {
		holds[i], places[i] = cage.Hold{Point: pin.point, Firm: pin.firm}, pin.at
	}
	for range settles {
		fair, err := cage.NewFair(made.frame.net, made.points, holds)
		if err != nil {
			return err
		}
		if made.points, err = fair.Solve(places); err != nil {
			return err
		}
	}
	return nil
}

// How hard the skin is held to a place in the file: ringFirm on the rings,
// which are drawn closely, and gridFirm on the grid, where the places say
// what is under the skin and the skin itself is to be fair.
const (
	ringFirm = 3
	gridFirm = .35
)

// firmPatch is a part of the grid that is held harder or softer.
type firmPatch struct {
	Rows    [2]int  `yaml:"rows"`
	Columns [2]int  `yaml:"columns"`
	Firm    float64 `yaml:"firm"`
}

// firmAt is how hard a place of the grid is held: as the last patch it is in
// says.
func (file sculpt) firmAt(row, of int) float64 {
	firm := float64(gridFirm)
	for _, patch := range file.Firm {
		if row >= patch.Rows[0] && row <= patch.Rows[1] &&
			of >= patch.Columns[0] && of <= patch.Columns[1] {
			firm = patch.Firm
		}
	}
	return firm
}

// pinAll reads every place of the file as a pin, on both sides.
func (made *mould) pinAll() error {
	for row, places := range made.file.Rows {
		if row < 0 || row >= rowCount {
			return fmt.Errorf("visage: the grid has no row %d", row)
		}
		for of, at := range places {
			if of < 0 || of > backColumn || made.frame.at(row, of) == noPoint {
				return fmt.Errorf("visage: row %d has no column %d", row, of)
			}
			made.pinBoth(made.frame.at(row, of), made.frame.at(row, -of), at.vec(),
				made.file.firmAt(row, of))
		}
	}
	for across, places := range made.file.Crown {
		for back, at := range places {
			made.pinBoth(made.frame.crown[across][back],
				made.frame.crown[crownSide-across][back], at.vec(), gridFirm)
		}
	}
	for name, rings := range made.file.Rings {
		if err := made.pinRings(name, rings); err != nil {
			return err
		}
	}
	made.pinEyes()
	slices.SortFunc(made.pins, func(a, b pinned) int { return a.point - b.point })
	return nil
}

// pinBoth pins a point and its mirror.
func (made *mould) pinBoth(onLeft, onRight int, at maths.Vec, firm float64) {
	if onLeft == onRight {
		at.X = 0
		made.pins = append(made.pins, pinned{onLeft, at, firm})
		return
	}
	made.pins = append(made.pins, pinned{onLeft, at, firm},
		pinned{onRight, flipped(at), firm})
}

// pinRings pins one feature's rings.
func (made *mould) pinRings(name string, rings []map[int]place) error {
	both, known := made.frame.rings[name]
	if !known || name == "eye" {
		return fmt.Errorf("visage: no rings called %s", name)
	}
	for index, ring := range rings {
		points := both[left][index+1]
		if name == "mouth" {
			ring = mirrorMouth(ring, len(points))
		}
		places, err := round(ring, len(points))
		if err != nil {
			return fmt.Errorf("visage: %s ring %d: %w", name, index, err)
		}
		if name == "ear" {
			made.earRings = append(made.earRings, places)
		}
		for i, at := range places {
			if name == "ear" {
				at = vecPlace(made.file.Ear.out(at))
			}
			if name == "mouth" {
				made.pins = append(made.pins,
					pinned{points[i], at.vec(), ringFirm})
				continue
			}
			made.pinBoth(points[i], both[right][index+1][i], at.vec(), ringFirm)
		}
	}
	return nil
}

// vecPlace is a vector as a place.
func vecPlace(at maths.Vec) place { return place{at.X, at.Y, at.Z} }

// mirrorMouth gives a mouth's ring its right half from its left.
func mirrorMouth(ring map[int]place, count int) map[int]place {
	whole := map[int]place{}
	for i, at := range ring {
		whole[i%count] = at
		at[0] = -at[0]
		whole[(count/2-i+count)%count] = at
	}
	for i, at := range ring {
		whole[i%count] = at
	}
	return whole
}

// round fills in a ring: the places given stand, and those between them lie
// on a closed Catmull-Rom curve.
func round(ring map[int]place, count int) ([]place, error) {
	known := make([]int, 0, len(ring))
	for i := range ring {
		if i < 0 || i >= count {
			return nil, fmt.Errorf("no place %d in a ring of %d", i, count)
		}
		known = append(known, i)
	}
	if len(known) < 3 {
		return nil, fmt.Errorf("a ring needs three places, not %d", len(known))
	}
	slices.Sort(known)
	made := make([]place, count)
	for at, first := range known {
		next := known[(at+1)%len(known)]
		span := (next - first + count) % count
		before := ring[known[(at+len(known)-1)%len(known)]]
		after := ring[known[(at+2)%len(known)]]
		for step := range span {
			share := float64(step) / float64(span)
			for axis := range 3 {
				made[(first+step)%count][axis] = catmullRom(before[axis],
					ring[first][axis], ring[next][axis], after[axis], share)
			}
		}
	}
	return made, nil
}

// catmullRom is a smooth curve from low to high, sloped by their neighbours.
func catmullRom(before, low, high, after, share float64) float64 {
	rest := 1 - share
	return (1+2*share)*rest*rest*low + share*rest*rest*(high-before)/2 +
		share*share*(3-2*share)*high - share*share*rest*(after-low)/2
}
