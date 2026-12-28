package visage

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry/cage"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

//go:embed handles.yaml
var handleFile []byte

// handle is a named place a face is moved by: a point of the net on the left
// and its mirror on the right, or the same one twice in the middle.
type handle struct {
	name   string
	points [2]int
}

// middle is whether the handle is on the head's midline.
func (one handle) middle() bool { return one.points[left] == one.points[right] }

// driven is a net point that the lids or the ears are worked out for, and not
// moved by hand.
type driven struct {
	feature           string
	side, ring, index int
	point             int
}

// leader is a handle that another goes with, and how much of its move the
// other takes.
type leader struct {
	handle int
	share  float64
}

// shaper turns moves of the handles into moves of the whole net.
type shaper struct {
	mould   *mould
	handles []handle
	number  map[string]int
	// follow is which handles another goes with where nothing is said of it.
	follow map[int][]leader
	driven []driven
	fair   *cage.Fair
	// rest is where the skin is at each hold before anything moves: every
	// handle's left and right, and then the driven points.
	rest  []maths.Vec
	probe *cage.Probe
}

// Which rings of the eye and of the ear are worked out: the lids from the
// fold in, and the ear from behind its rim in.
const (
	firstLidRing = 2
	firstEarRing = 3
)

// theShaper is the usual adult's, made once.
var theShaper = sync.OnceValues(func() (*shaper, error) {
	usual, err := theMould()
	if err != nil {
		return nil, err
	}
	made := &shaper{mould: usual, number: map[string]int{}}
	if err := made.readHandles(handleFile); err != nil {
		return nil, err
	}
	made.drive()
	return made, made.prepare()
})

// readHandles names the net's points from a file.
func (made *shaper) readHandles(raw []byte) error {
	var file struct {
		Middle map[string]string `yaml:"middle"`
		Side   map[string]string `yaml:"side"`
		// Follow are places that go with others.
		Follow map[string]map[string]float64 `yaml:"follow"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return fmt.Errorf("visage: the handles: %w", err)
	}
	for _, some := range []map[string]string{file.Middle, file.Side} {
		for name, where := range some {
			points, err := made.mould.frame.find(where)
			if err != nil {
				return fmt.Errorf("visage: handle %s: %w", name, err)
			}
			made.handles = append(made.handles, handle{name, points})
		}
	}
	slices.SortFunc(made.handles, func(a, b handle) int {
		return strings.Compare(a.name, b.name)
	})
	for i, one := range made.handles {
		made.number[one.name] = i
	}
	made.follow = map[int][]leader{}
	for name, leaders := range file.Follow {
		for _, other := range slices.Sorted(maps.Keys(leaders)) {
			first, known := made.number[name]
			second, too := made.number[other]
			if !known || !too {
				return fmt.Errorf("visage: %s can't follow %s", name, other)
			}
			made.follow[first] = append(made.follow[first],
				leader{second, leaders[other]})
		}
	}
	return nil
}

// find is the point on each side that a handle's words name.
func (made *frame) find(where string) (points [2]int, err error) {
	words := strings.Fields(where)
	if len(words) != 3 {
		return points, fmt.Errorf("%q is not a place and two numbers", where)
	}
	first, badFirst := strconv.Atoi(words[1])
	second, badSecond := strconv.Atoi(words[2])
	if badFirst != nil || badSecond != nil {
		return points, fmt.Errorf("%q has no two numbers", where)
	}
	switch words[0] {
	case "grid":
		if first < 0 || first >= rowCount || second < 0 || second > backColumn {
			return points, fmt.Errorf("%q is off the grid", where)
		}
		points = [2]int{made.at(first, second), made.at(first, -second)}
	case "crown":
		if min(first, second) < 0 || max(first, second) > crownSide {
			return points, fmt.Errorf("%q is off the crown", where)
		}
		points = [2]int{made.crown[first][second],
			made.crown[crownSide-first][second]}
	default:
		return made.findRing(words[0], first, second)
	}
	if points[left] == noPoint {
		return points, fmt.Errorf("%q is inside an opening", where)
	}
	return points, nil
}

// findRing is a place on one of a feature's rings, on each side.
func (made *frame) findRing(name string, ring, index int) (points [2]int,
	err error,
) {
	both, known := made.rings[name]
	if !known || ring < 0 || ring >= len(both[left]) || index < 0 ||
		index >= len(both[left][ring]) {
		return points, fmt.Errorf("no ring %s %d with a place %d", name, ring,
			index)
	}
	if name == "mouth" {
		count := len(both[left][ring])
		return [2]int{both[left][ring][index],
			both[left][ring][(count/2-index+count)%count]}, nil
	}
	return [2]int{both[left][ring][index], both[right][ring][index]}, nil
}

// drive lists the points of the lids and the ears that are worked out.
func (made *shaper) drive() {
	eye := made.mould.file.Eye
	for _, feature := range []string{"eye", "ear"} {
		for side, rings := range made.mould.frame.rings[feature] {
			for ring := range rings {
				for index, point := range rings[ring] {
					if feature == "eye" && !eye.drives(ring, index) ||
						feature == "ear" && ring < firstEarRing {
						continue
					}
					made.driven = append(made.driven,
						driven{feature, side, ring, index, point})
				}
			}
		}
	}
}

// drives is whether a place of the eye's rings goes with the lids. The rings
// of the fold do so over the eye only; under it the cheek has them.
func (eye eyeSculpt) drives(ring, index int) bool {
	if ring > skinRings-2 {
		return true
	}
	top := index > 0 && index < len(eye.Margin)/2
	return ring >= firstLidRing && top
}

// prepare solves the net for every hold once.
func (made *shaper) prepare() error {
	var holds []cage.Hold
	var points []int
	for _, one := range made.handles {
		for _, point := range one.points {
			points = append(points, point)
		}
	}
	for _, one := range made.driven {
		points = append(points, one.point)
	}
	for _, point := range points {
		holds = append(holds, cage.Hold{Point: point, Firm: ringFirm})
	}
	net := made.mould.frame.net
	var err error
	if made.probe, err = net.Probe(points); err != nil {
		return err
	}
	made.rest = made.probe.At(made.mould.points)
	made.fair, err = cage.NewFair(net, made.mould.points, holds)
	return err
}

// moves are how far each hold goes, in the order of the shaper's holds.
type moves []maths.Vec

// handle is where a handle's own move is kept.
func (all moves) handle(number, side int) *maths.Vec {
	return &all[2*number+side]
}

// moved is the net with its holds moved and all between them following.
func (made *shaper) moved(all moves) ([]maths.Vec, error) {
	gone, err := made.fair.Solve(all)
	if err != nil {
		return nil, err
	}
	for i, point := range made.mould.points {
		gone[i] = gone[i].Add(point)
	}
	return gone, nil
}
