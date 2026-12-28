// Package coach walks an author who cannot see through making a car. It
// takes a vehicle file however little is in it, works out from what is there
// how far the author has come, and says what to do next: at most three things,
// each as the tale of what went wrong for somebody before, with the numbers to
// write in this file.
package coach

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/scrith/maths"
)

// Draft is a vehicle file as its author has it so far: only the keys that a
// car's shape is told by, and any of them may be missing.
type Draft struct {
	Name    string     `yaml:"name"`
	Facts   *Facts     `yaml:"facts"`
	KnownBy []KnownFor `yaml:"known-by"`
	// Outline is the top of the real car from the side, as its author traced
	// it: how far along, and how high, each a share of the length and height.
	Outline [][2]float64     `yaml:"outline"`
	Mounts  map[string]mount `yaml:"mounts"`
	Parts   []Part           `yaml:"parts"`
}

// mount is a named place that parts are set on.
type mount struct {
	At [3]float64 `yaml:"at"`
}

// Part is one part of the file, by the keys the coach reads or writes.
type Part struct {
	Name     string     `yaml:"name"`
	Shape    string     `yaml:"shape"`
	Finish   string     `yaml:"finish"`
	Mirror   bool       `yaml:"mirror"`
	Mount    string     `yaml:"mount"`
	At       [3]float64 `yaml:"at"` // out, up, along
	Size     [3]float64 `yaml:"size"`
	Count    int        `yaml:"count"`
	Rails    []Rail     `yaml:"rails"`
	Openings []Opening  `yaml:"openings"`
	Trace    *Trace     `yaml:"trace"`
	Colour   []float64  `yaml:"colour"`
}

// Rail is a line along a body: its points are along, out and up.
type Rail struct {
	Name   string       `yaml:"name"`
	Edge   bool         `yaml:"edge"`
	Points [][3]float64 `yaml:"points"`
}

// Opening is a line drawn on a flat view of a body.
type Opening struct {
	View    string       `yaml:"view"`
	Oval    *[4]float64  `yaml:"oval"`
	Outline [][2]float64 `yaml:"outline"`
	Line    [][2]float64 `yaml:"line"`
	Loop    bool         `yaml:"loop"`
	Curve   bool         `yaml:"curve"`
	Round   float64      `yaml:"round"`
	Wide    float64      `yaml:"wide"`
	Beyond  float64      `yaml:"beyond"`
	Reach   float64      `yaml:"reach"`
	Mirror  bool         `yaml:"mirror"`
	Lip     float64      `yaml:"lip"`
}

// Trace is a piece of a body's skin inside such a line.
type Trace struct {
	Part    string `yaml:"part"`
	Opening `yaml:",inline"`
	Out     float64 `yaml:"out"`
	Deep    float64 `yaml:"deep"`
}

// Read reads a file that may be empty, or hold only a name. A key it does not
// know is left for the reader of whole vehicles to refuse.
func Read(raw []byte) (Draft, error) {
	var made Draft
	err := yaml.NewDecoder(bytes.NewReader(raw)).Decode(&made)
	if err != nil && !errors.Is(err, io.EOF) {
		return Draft{}, fmt.Errorf("the file is not yaml that can be read: %w",
			err)
	}
	for i := range made.Parts {
		if mount, on := made.Mounts[made.Parts[i].Mount]; on {
			for axis := range mount.At {
				made.Parts[i].At[axis] += mount.At[axis]
			}
		}
	}
	return made, nil
}

// copied is the draft with parts of its own, so that a mend can be tried and
// the file as it was kept beside it.
func (draft Draft) copied() Draft {
	draft.Parts = slices.Clone(draft.Parts)
	for i := range draft.Parts {
		part := &draft.Parts[i]
		part.Rails = slices.Clone(part.Rails)
		for k := range part.Rails {
			part.Rails[k].Points = slices.Clone(part.Rails[k].Points)
		}
		part.Openings = slices.Clone(part.Openings)
		for k := range part.Openings {
			part.Openings[k] = part.Openings[k].copied()
		}
		if part.Trace != nil {
			own := *part.Trace
			own.Opening = own.Opening.copied()
			part.Trace = &own
		}
	}
	return draft
}

// copied is an opening with points of its own.
func (one Opening) copied() Opening {
	if one.Oval != nil {
		own := *one.Oval
		one.Oval = &own
	}
	one.Outline, one.Line = slices.Clone(one.Outline), slices.Clone(one.Line)
	return one
}

// body is the longest body made of rails, or nil.
func (draft *Draft) body() *Part {
	var best *Part
	longest := 0.0
	for i := range draft.Parts {
		part := &draft.Parts[i]
		if part.Shape != "body" || len(part.Rails) < 2 ||
			len(part.Rails[0].Points) < 2 {
			continue
		}
		if long := part.tail() - part.nose(); long > longest {
			longest, best = long, part
		}
	}
	return best
}

// part is a part by its name, or nil.
func (draft *Draft) part(name string) *Part {
	for i := range draft.Parts {
		if draft.Parts[i].Name == name {
			return &draft.Parts[i]
		}
	}
	return nil
}

// put writes a part over the one of the same name, or adds it.
func (draft *Draft) put(part Part) {
	if old := draft.part(part.Name); old != nil {
		*old = part
		return
	}
	draft.Parts = append(draft.Parts, part)
}

// wheels are the parts that are whole wheels, the front one first.
func (draft *Draft) wheels() []*Part {
	var made []*Part
	for i := range draft.Parts {
		part := &draft.Parts[i]
		if part.isWheel() && part.Size[0] > 0 {
			made = append(made, part)
		}
	}
	slices.SortStableFunc(made, func(a, b *Part) int {
		return compare(a.At[2], b.At[2])
	})
	return made
}

// compare orders two numbers.
func compare(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// isWheel is whether a part is a whole wheel, tyre and all.
func (part Part) isWheel() bool {
	return part.Shape == "wheel" || part.Shape == "warp-wheel"
}

// isWindow is whether a part is a pane to look out of, and not a lamp's.
func (part Part) isWindow() bool {
	if !strings.Contains(part.Finish, "glass") {
		return false
	}
	return part.Finish == "window-glass" && !part.named("lamp", "light") ||
		part.named("glass/", "window", "screen")
}

// named is whether a part's name has any of some words in it.
func (part Part) named(words ...string) bool {
	return slices.ContainsFunc(words, func(word string) bool {
		return strings.Contains(part.Name, word)
	})
}

// nose is where a rail body begins, along.
func (part Part) nose() float64 { return part.Rails[0].Points[0][0] }

// tail is where a rail body ends, along.
func (part Part) tail() float64 {
	points := part.Rails[0].Points
	return points[len(points)-1][0]
}

// at is where a rail is at a place along, straight between its points.
func (rail Rail) at(along float64) (out, up float64) {
	points := rail.Points
	if along <= points[0][0] {
		return points[0][1], points[0][2]
	}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if along <= b[0] {
			share := (along - a[0]) / (b[0] - a[0])
			return a[1] + share*(b[1]-a[1]), a[2] + share*(b[2]-a[2])
		}
	}
	last := points[len(points)-1]
	return last[1], last[2]
}

// wide is how far out a body reaches at a place along.
func (part Part) wide(along float64) float64 {
	most := 0.0
	for _, rail := range part.Rails {
		out, _ := rail.at(along)
		most = max(most, out)
	}
	return part.At[0] + most
}

// waist is the number of the rail that is widest over the whole body.
func (part Part) waist() int {
	best, most := 0, 0.0
	for i, rail := range part.Rails {
		sum := 0.0
		for _, p := range rail.Points {
			sum += p[1]
		}
		if mean := sum / float64(len(rail.Points)); mean > most {
			best, most = i, mean
		}
	}
	return best
}

// skin is how high a body's skin is over a place along and out: the top of
// it, or its underside.
func (part Part) skin(along, out float64, under bool) float64 {
	rails := part.Rails
	if under {
		rails = slices.Clone(rails)
		slices.Reverse(rails)
	}
	lastOut, lastUp := rails[0].at(along)
	for _, rail := range rails[1:] {
		nextOut, nextUp := rail.at(along)
		if nextOut >= out && nextOut > lastOut {
			share := max(0, (out-lastOut)/(nextOut-lastOut))
			return lastUp + share*(nextUp-lastUp)
		}
		if nextOut < lastOut {
			break // past the widest: there is no skin so far out
		}
		lastOut, lastUp = nextOut, nextUp
	}
	return lastUp
}

// size is the length, width and height of the rail bodies of a draft, the
// height from the ground.
func (draft *Draft) size() (length, width, height float64) {
	low, high := math.Inf(1), math.Inf(-1)
	for _, part := range draft.Parts {
		if part.Shape != "body" || len(part.Rails) == 0 || part.Name == "" {
			continue
		}
		for _, rail := range part.Rails {
			for _, p := range rail.Points {
				low = min(low, part.At[2]+p[0])
				high = max(high, part.At[2]+p[0])
				width = max(width, 2*(part.At[0]+p[1]))
				height = max(height, part.At[1]+p[2])
			}
		}
	}
	return high - low, width, height
}

// arches are the openings of a body that are wheel arches: ovals on the side
// view, near a wheel or as large as one.
func (part Part) arches() []*Opening {
	const least = .2 // metres: half across, under which it is no arch
	var made []*Opening
	for i := range part.Openings {
		one := &part.Openings[i]
		if one.View == "side" && one.Oval != nil && one.Oval[2] >= least {
			made = append(made, one)
		}
	}
	return made
}

// archOver is the arch of a body nearest to a wheel, or nil.
func (part Part) archOver(wheel Part) *Opening {
	const near = .5 // metres along
	var best *Opening
	nearest := near
	for _, one := range part.arches() {
		if off := math.Abs(one.Oval[0] - wheel.At[2]); off < nearest {
			nearest, best = off, one
		}
	}
	return best
}

// box is where a part is, by its at and size.
func (part Part) box() maths.Box {
	half := maths.V(part.Size[0]/2, part.Size[1]/2, part.Size[2]/2)
	middle := maths.V(part.At[0], part.At[1], part.At[2])
	return maths.NewBox(middle.Sub(half), middle.Add(half))
}
