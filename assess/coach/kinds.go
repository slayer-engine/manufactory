package coach

import (
	"bytes"
	"embed"
	"fmt"
	"math"
	"path"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Cars go wrong in different places by their kind. Each kind is one file in
// cars/: how it is told from the facts, a bare body to begin from, its
// proportions, and what went wrong before.

//go:embed cars/*.yaml
var files embed.FS

// talesFile holds what is common to every kind.
const talesFile = "cars/tales.yaml"

// Kind is what is known of one kind of car.
type Kind struct {
	Name  string `yaml:"-"`
	Title string `yaml:"title"`
	// Told is the range of facts by which it is known.
	Told told `yaml:"told"`
	// Ratios are its proportions, each with where the number is from.
	Ratios []Ratio `yaml:"ratios"`
	// Size is the size of the body below.
	Size struct{ Length, Width, Height, Wheelbase float64 } `yaml:"size"`
	// BareHeight is how much of the published height the bare body has.
	BareHeight float64 `yaml:"bare-height"`
	// Closed says it has a roof, glass round it, and arches in its body.
	Closed bool `yaml:"closed"`
	// Nose and Tail are blunt where the end is wide and upright with a round
	// edge. A nose is otherwise round, and a tail as the rails have it.
	Nose  string `yaml:"nose"`
	Tail  string `yaml:"tail"`
	Wheel wheel  `yaml:"wheel"`
	Tales []Tale `yaml:"tales"`
	Parts []Part `yaml:"parts"`
}

// blunt is the word for a wide upright end.
const blunt = "blunt"

// told is the range of facts that a kind has.
type told struct {
	Years  [2]float64 `yaml:"years"`
	Bodies []string   `yaml:"bodies"`
	Wide   [2]float64 `yaml:"wide"` // width over height
	High   [2]float64 `yaml:"high"`
	Long   [2]float64 `yaml:"long"`
}

// Ratio is one proportion: the range that is right, a good one, and where the
// numbers are from.
type Ratio struct {
	Name   string  `yaml:"name"`
	Least  float64 `yaml:"least"`
	Most   float64 `yaml:"most"`
	Good   float64 `yaml:"good"`
	Source string  `yaml:"source"`
}

// wheel is what a kind's wheels are like.
type wheel struct {
	Shape  string  `yaml:"shape"`
	Finish string  `yaml:"finish"`
	Count  int     `yaml:"count"`
	Wide   float64 `yaml:"wide"` // the tyre's width over its height
	Dish   float64 `yaml:"dish"`
	// FrontOut and RearOut place the wheels of an open car, as a share of
	// half its width. A closed car's are just inside its arches.
	FrontOut float64 `yaml:"front-out"`
	RearOut  float64 `yaml:"rear-out"`
}

// Kinds are all the kinds there are, in the order of their names.
var Kinds = sync.OnceValue(func() []Kind {
	names, err := files.ReadDir("cars")
	if err != nil {
		panic(err) // embedded
	}
	var made []Kind
	for _, file := range names {
		whole := path.Join("cars", file.Name())
		if whole == talesFile {
			continue
		}
		var kind Kind
		decode(whole, &kind)
		kind.Name = strings.TrimSuffix(file.Name(), ".yaml")
		made = append(made, kind)
	}
	return made
})

// decode reads one of our own files, whose keys must all be known.
func decode(name string, into any) {
	raw, err := files.ReadFile(name)
	if err == nil {
		reader := yaml.NewDecoder(bytes.NewReader(raw))
		reader.KnownFields(true)
		err = reader.Decode(into)
	}
	if err != nil {
		panic(fmt.Errorf("assess/coach/%s: %w", name, err)) // tested
	}
}

// How far each fact may miss before it weighs as much as a wrong body.
const (
	missYears = 10.0
	missShare = .1
	missHigh  = .1
	missLong  = .4
	// missBody is the weight of a body that the kind never has. It is more
	// than one, so that a saloon is not called a racing car for its year.
	missBody = 2.0
)

// off is how far a value is outside a range.
func off(value float64, within [2]float64) float64 {
	return max(0, within[0]-value, value-within[1])
}

// misses is how badly a car's facts fit a kind, nought if they fit, and which
// of them do not.
func (kind Kind) misses(facts Facts) (float64, []string) {
	sum := 0.0
	var which []string
	add := func(weight float64, words string) {
		if weight > 0 {
			sum += weight
			which = append(which, words)
		}
	}
	add(off(float64(facts.Year), kind.Told.Years)/missYears, "its year")
	if !slices.Contains(kind.Told.Bodies, facts.Body) {
		add(missBody, "its body")
	}
	add(off(facts.Width/facts.Height, kind.Told.Wide)/missShare,
		"how wide it is for its height")
	add(off(facts.Height, kind.Told.High)/missHigh, "its height")
	add(off(facts.Length, kind.Told.Long)/missLong, "its length")
	return sum, which
}

// KindOf is the kind a car's facts are nearest to, and which of the facts do
// not fit it.
func KindOf(facts Facts) (Kind, []string) {
	var best Kind
	var unlike []string
	least := math.Inf(1)
	for _, kind := range Kinds() {
		if sum, which := kind.misses(facts); sum < least {
			least, best, unlike = sum, kind, which
		}
	}
	return best, unlike
}

// kindBySize is the kind a body is most like by its size alone, for a file
// whose facts are not all in.
func kindBySize(of sizes) Kind {
	var best Kind
	least := math.Inf(1)
	for _, kind := range Kinds() {
		sum := off(of.width/of.height, kind.Told.Wide)/missShare +
			off(of.height, kind.Told.High)/missHigh +
			off(of.length, kind.Told.Long)/missLong
		if sum < least {
			least, best = sum, kind
		}
	}
	return best
}

// Start is a bare body of a kind fitted to a car's facts: its rails scaled
// piece by piece, its wheels on their hubs and its arches cut to the tyre.
func (kind Kind) Start(facts Facts) Draft {
	made := Draft{Facts: &facts, Parts: kind.Parts}.copied()
	stretch := between(kind.size(), sizes{facts.Length, facts.Width,
		facts.Height, facts.Wheelbase})
	for i := range made.Parts {
		made.Parts[i].stretch(stretch)
	}
	made.addWheels(kind, facts)
	if kind.Closed {
		body := made.body()
		body.Rails = kind.ended(body.Rails)
		for _, one := range made.wheels() {
			made.dressArch(one.Name)
		}
	}
	return made
}

// tyreInside is how far a tyre stands inside the body's side, in metres.
const tyreInside = .02

// addWheels puts a kind's two pairs of wheels on their hubs, the tyre on the
// ground, in place of any there are.
func (draft *Draft) addWheels(kind Kind, facts Facts) {
	radius := facts.Tyre / 2
	wide := facts.Tyre * kind.Wheel.Wide
	for _, one := range []struct {
		name       string
		along, out float64
	}{{"wheel/front", -facts.Wheelbase / 2, kind.Wheel.FrontOut},
		{"wheel/rear", facts.Wheelbase / 2, kind.Wheel.RearOut}} {
		out := one.out * facts.Width / 2
		if body := draft.body(); out == 0 && body != nil {
			out = body.wide(one.along) - tyreInside - wide/2
		}
		draft.put(Part{Name: one.name, Shape: kind.Wheel.Shape,
			Finish: kind.Wheel.Finish, Mirror: true, Count: kind.Wheel.Count,
			At:   [3]float64{fine(out), fine(radius), fine(one.along)},
			Size: [3]float64{fine(radius), fine(wide), kind.Wheel.Dish}})
	}
}

// size is the size of a kind's own body.
func (kind Kind) size() sizes {
	return sizes{kind.Size.Length, kind.Size.Width, kind.Size.Height,
		kind.Size.Wheelbase}
}

// sizes are the four that fix a body.
type sizes struct{ length, width, height, wheelbase float64 }

// stretch takes a body of one size to another, piece by piece along: nose to
// front axle, axle to axle, rear axle to tail. The axles of both are as far
// before nought as behind it.
type stretch struct {
	oldHub, newHub             float64
	middle, ends, across, high float64
}

// between is the stretch from one size to another.
func between(old, now sizes) stretch {
	return stretch{oldHub: old.wheelbase / 2, newHub: now.wheelbase / 2,
		middle: now.wheelbase / old.wheelbase,
		ends:   (now.length - now.wheelbase) / (old.length - old.wheelbase),
		across: now.width / old.width, high: now.height / old.height}
}

// along is where a place along goes.
func (by stretch) along(z float64) float64 {
	switch {
	case z < -by.oldHub:
		return -by.newHub + (z+by.oldHub)*by.ends
	case z > by.oldHub:
		return by.newHub + (z-by.oldHub)*by.ends
	}
	return z * by.middle
}

// stretch takes a rail body, what is cut in it and what is traced on it.
func (part *Part) stretch(by stretch) {
	if len(part.Rails) > 0 {
		shift := part.At[2]
		part.At[0] *= by.across
		part.At[1] *= by.high
		part.At[2] = by.along(shift)
		for i := range part.Rails {
			for k, p := range part.Rails[i].Points {
				part.Rails[i].Points[k] = [3]float64{
					fine(by.along(p[0]+shift) - part.At[2]),
					fine(p[1] * by.across), fine(p[2] * by.high)}
			}
		}
	}
	for i := range part.Openings {
		part.Openings[i].stretch(by)
	}
	if part.Trace != nil {
		part.Trace.stretch(by)
	}
}

// stretch takes a line drawn on a view. An oval keeps its size, since what it
// goes round, a wheel or a lamp, keeps its own.
func (one *Opening) stretch(by stretch) {
	move := func(p *[2]float64) {
		switch one.View {
		case "side":
			*p = [2]float64{fine(by.along(p[0])), fine(p[1] * by.high)}
		case "top", "under":
			*p = [2]float64{fine(p[0] * by.across), fine(by.along(p[1]))}
		default:
			*p = [2]float64{fine(p[0] * by.across), fine(p[1] * by.high)}
		}
	}
	for i := range one.Outline {
		move(&one.Outline[i])
	}
	for i := range one.Line {
		move(&one.Line[i])
	}
	if one.Oval != nil {
		middle := [2]float64{one.Oval[0], one.Oval[1]}
		move(&middle)
		one.Oval[0], one.Oval[1] = middle[0], middle[1]
	}
}

// fine is a length to the millimetre, as it is written.
func fine(value float64) float64 {
	const parts = 1000
	return math.Round(value*parts) / parts
}
