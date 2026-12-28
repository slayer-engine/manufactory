// Package headwear makes hats: a crown over somebody's own skull, with room
// for their hair, and a band, a bobble or a peak, from a file.
package headwear

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// ErrHeadwear is a hat that cannot be made, or that there is not.
var ErrHeadwear = errors.New("wardrobe/headwear: no such hat")

// Row is a hat as its file says it. Sizes are millimetres.
type Row struct {
	Name string `yaml:"-"`
	// Says is the hat in a line.
	Says string `yaml:"says"`
	// Room is from the skull to the outside of the crown: more over thick
	// hair. Tall is how much higher than that its top stands.
	Room float64 `yaml:"room"`
	Tall float64 `yaml:"tall"`
	// Front and Back are how far over the eyes its edge is, before and
	// behind.
	Front float64 `yaml:"front"`
	Back  float64 `yaml:"back"`
	Crown Stuff   `yaml:"crown"`
	// Ribs is how many ribs a knitted one has, or Panels how many pieces a
	// sewn one is made of.
	Ribs   int `yaml:"ribs"`
	Panels int `yaml:"panels"`
	// Cuff is how deep it is turned up.
	Cuff   float64 `yaml:"cuff"`
	Bobble *Bobble `yaml:"bobble"`
	Peak   *Peak   `yaml:"peak"`
}

// Stuff is what a part is made of, as a textile's face has it.
type Stuff struct {
	Colour [3]float64 `yaml:"colour"`
	Weave  string     `yaml:"weave"`
	Pitch  float64    `yaml:"pitch"`
}

// Bobble is a ball of yarn on top, so wide.
type Bobble struct {
	Stuff `yaml:",inline"`
	Wide  float64 `yaml:"wide"`
}

// Peak is a cap's. Behind is worn backwards, when the gap for its strap is
// over the forehead.
type Peak struct {
	Stuff  `yaml:",inline"`
	Long   float64 `yaml:"long"`
	Wide   float64 `yaml:"wide"`
	Behind bool    `yaml:"behind"`
}

// millimetre is one of a file's, in metres.
const millimetre = .001

// How a hat's shape is found, in metres. All picked.
const (
	hatGrain  = .0018
	hatReach  = .0004
	hatThick  = .0036
	softEdge  = .0024
	overBrow  = .040 // over the eyes, where the skull is measured from
	ribDeep   = .0011
	seamDeep  = .0009
	peakThick = .0034
)

// Hat is a hat on one head.
type Hat struct {
	Row Row
	// middle is the skull's, eyes its eyes' height, and half its half sizes.
	middle maths.Vec
	eyes   float64
	half   maths.Vec
}

// Fit is a hat made for a head: its skin as it is at rest, looking along z,
// and the fronts of its pupils.
func Fit(row Row, skin []maths.Vec, pupils [2]maths.Vec) (*Hat, error) {
	const aside, ahead, behind = .11, .04, .24
	eyes := pupils[0].Add(pupils[1]).Scale(.5)
	low, high := maths.V(math.Inf(1), 0, math.Inf(1)), maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, at := range skin {
		off := at.Sub(eyes)
		if off.Y < overBrow || math.Abs(off.X) > aside || off.Z > ahead || off.Z < -behind {
			continue
		}
		low = maths.V(min(low.X, at.X), 0, min(low.Z, at.Z))
		high = maths.V(max(high.X, at.X), max(high.Y, at.Y), max(high.Z, at.Z))
	}
	if math.IsInf(low.X, 1) {
		return nil, fmt.Errorf("%w: there is no skull over the eyes", ErrHeadwear)
	}
	made := &Hat{Row: row, eyes: eyes.Y, middle: maths.V((low.X+high.X)/2, eyes.Y+overBrow*.6, (low.Z+high.Z)/2)}
	made.half = maths.V((high.X-low.X)/2, high.Y-made.middle.Y, (high.Z-low.Z)/2)
	return made, nil
}

// skull is about how far a place is outside the skull grown by some room,
// and so much taller. It is fuller than an oval, as a skull is.
func (hat *Hat) skull(at maths.Vec, room, tall float64) float64 {
	const power = 2.25
	half := hat.half.Add(maths.V(room, room+tall, room))
	if at.Y < hat.middle.Y {
		half.Y *= 2.2 // it goes on down nearly straight
	}
	off := at.Sub(hat.middle)
	share := math.Pow(math.Pow(math.Abs(off.X)/half.X, power)+math.Pow(math.Abs(off.Y)/half.Y, power)+
		math.Pow(math.Abs(off.Z)/half.Z, power), 1/power)
	return (share - 1) * min(half.X, half.Y, half.Z)
}

// edge is how far a place is over the plane of the hat's edge.
func (hat *Hat) edge(at maths.Vec) float64 {
	share := (at.Z - hat.middle.Z + hat.half.Z) / (2 * hat.half.Z)
	return at.Y - hat.eyes - millimetre*(hat.Row.Back+(hat.Row.Front-hat.Row.Back)*share)
}

// round is a place's bearing about the head, from ahead, in turns.
func (hat *Hat) round(at maths.Vec) float64 {
	return math.Atan2(at.X-hat.middle.X, at.Z-hat.middle.Z) / (2 * math.Pi)
}

// ribbed is how far a rib stands at a bearing. Ribs run together at the top.
func (hat *Hat) ribbed(at maths.Vec) float64 {
	if hat.Row.Ribs == 0 {
		return 0
	}
	off := at.Sub(hat.middle)
	out := math.Hypot(off.X, off.Z) / hat.half.X
	return ribDeep * maths.Smooth(.12, .55, out) * math.Cos(2*math.Pi*float64(hat.Row.Ribs)*hat.round(at))
}

// crown is the crown's field: a shell with an open foot.
func (hat *Hat) crown(at maths.Vec) float64 {
	room, tall := hat.Row.Room*millimetre, hat.Row.Tall*millimetre
	outside := hat.skull(at, room, tall) - hat.ribbed(at)
	if hat.Row.Panels > 0 {
		turn := hat.round(at) * float64(hat.Row.Panels)
		aside := math.Abs(turn-math.Round(turn)) / float64(hat.Row.Panels) * 2 * math.Pi * math.Hypot(at.X-hat.middle.X, at.Z-hat.middle.Z)
		outside += seamDeep * math.Exp(-math.Pow(aside/.0016, 2))
	}
	inside := hat.skull(at, room-hatThick, tall)
	field := smoothed(smoothed(outside, -inside, softEdge), -hat.edge(at), softEdge)
	if hat.Row.Peak != nil && hat.Row.Peak.Behind {
		field = smoothed(field, -hat.gap(at), softEdge)
	}
	return field
}

// gap is the arch over the forehead of a cap worn backwards, over its strap.
func (hat *Hat) gap(at maths.Vec) float64 {
	const wide, high, strap = .034, .036, .019
	if at.Z < hat.middle.Z {
		return hat.half.X
	}
	over := hat.edge(at) - strap
	return max((math.Hypot((at.X-hat.middle.X)/wide, max(over, 0)/high)-1)*wide, -over)
}

// cuff is the turned up edge, thicker than the crown it goes round.
func (hat *Hat) cuff(at maths.Vec) float64 {
	const round = .0045
	room, tall := hat.Row.Room*millimetre, hat.Row.Tall*millimetre
	outside := hat.skull(at, room+.0048, tall) - 1.3*hat.ribbed(at)
	inside := hat.skull(at, room-.0008, tall)
	over := hat.edge(at)
	field := max(outside, -inside)
	return smoothed(field, max(-over-.001, over-hat.Row.Cuff*millimetre), round)
}

// smoothed is the greater of two distances, rounded where they are alike.
func smoothed(one, two, width float64) float64 {
	near := max(width-math.Abs(one-two), 0) / width
	return max(one, two) + width*near*near/4
}

// top is the highest place of the crown.
func (hat *Hat) top() maths.Vec {
	return hat.middle.Add(maths.V(0, hat.half.Y+(hat.Row.Room+hat.Row.Tall)*millimetre, 0))
}

// bobbleAt is the bobble's middle: it sits down a little into the crown.
func (hat *Hat) bobbleAt() maths.Vec {
	return hat.top().Add(maths.V(0, .40*hat.Row.Bobble.Wide*millimetre, 0))
}

// bobble is a ball of cut yarn, its ends all ways.
func (hat *Hat) bobble(at maths.Vec) float64 {
	half := hat.Row.Bobble.Wide * millimetre / 2
	off := at.Sub(hat.bobbleAt())
	way := off.Scale(1 / max(off.Len(), 1e-6))
	const fine, coarse = 24, 5 // finer than this and the grain cannot hold it
	tuft := noise.Gradient(11, way.X*fine/2, way.Y*fine/2, way.Z*fine/2)
	return off.Len() - half*(1+.13*tuft+.06*noise.Gradient(12, way.X*coarse, way.Y*coarse, way.Z*coarse))
}

// peak is a cap's, a curved plate that goes on from the crown's edge.
func (hat *Hat) peak(at maths.Vec) float64 {
	peak := hat.Row.Peak
	sign := 1.0
	if peak.Behind {
		sign = -1
	}
	x, ahead := at.X-hat.middle.X, sign*(at.Z-hat.middle.Z)
	from := hat.half.Z + (hat.Row.Room-hat.Row.Room/2)*millimetre
	wide, long := peak.Wide*millimetre/2, peak.Long*millimetre
	// seen from above it is the crown's own curve grown forward
	plan := (math.Hypot(x/wide, max(ahead-.35*from, 0)/(.65*from+long)) - 1) * min(wide, long)
	if ahead < .35*from {
		plan = max(math.Abs(x)-wide, .35*from-ahead)
	}
	bend := 2.6 * x * x // it curves down at the sides
	out := max(ahead-.8*from, 0)
	plate := math.Abs(hat.edge(maths.V(hat.middle.X, at.Y, hat.middle.Z+sign*from))-.0035+bend+.16*out) - peakThick/2
	return smoothed(max(plan, -hat.skull(at, hat.Row.Room*millimetre-hatThick, 0)), plate, peakThick/2)
}

// box is where a crown, a cuff or a peak is.
func (hat *Hat) box() maths.Box {
	const room = .02
	reach := hat.half.Add(maths.V(room, room, room))
	low, high := hat.middle.Sub(maths.V(reach.X, .12, reach.Z)), hat.middle.Add(reach)
	high.Y += (hat.Row.Room + hat.Row.Tall) * millimetre
	if hat.Row.Peak != nil {
		low.Z -= hat.Row.Peak.Long * millimetre
		high.Z += hat.Row.Peak.Long * millimetre
	}
	return maths.NewBox(low, high)
}

// ball is the bobble's skin, in a box and a grain of its own: its yarn is
// finer than anything else a hat has.
func (hat *Hat) ball() *solid.Shape {
	const over, grain = .72, .0007 // of its width, with its tufts; metres
	reach := over * hat.Row.Bobble.Wide * millimetre
	middle, all := hat.bobbleAt(), maths.V(reach, reach, reach)
	return contoured(hat.bobble, maths.NewBox(middle.Sub(all), middle.Add(all)), grain)
}

// contoured is the skin of one of the hat's fields, in a box.
func contoured(field func(maths.Vec) float64, box maths.Box, grain float64) *solid.Shape {
	points, faces := solid.Contour(func(x, y float64) solid.Column {
		return func(z float64) float64 { return field(maths.V(x, y, z)) }
	}, box, grain)
	on, out := solid.Polished(field, points, hatReach)
	return &solid.Shape{Points: on, Out: out, Faces: faces}
}

// kept is every hat's file.
//
//go:embed rows
var kept embed.FS

// book is every hat, by name, read once.
var book = sync.OnceValues(func() (map[string]Row, error) {
	files, err := kept.ReadDir("rows")
	made := map[string]Row{}
	for _, file := range files {
		raw, err := kept.ReadFile(path.Join("rows", file.Name()))
		if err != nil {
			return nil, err
		}
		row, err := Read(strings.TrimSuffix(file.Name(), ".yaml"), raw)
		if err != nil {
			return nil, err
		}
		made[row.Name] = row
	}
	return made, err
})

// Read is a hat from its file.
func Read(name string, raw []byte) (Row, error) {
	row := Row{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&row); err != nil {
		return row, fmt.Errorf("%w: %s: %w", ErrHeadwear, name, err)
	}
	if !(row.Room >= 3 && row.Room <= 40) || row.Ribs > 0 && row.Panels > 0 {
		return row, fmt.Errorf("%w: %s wants room of 3 to 40, and ribs or panels but not both", ErrHeadwear, name)
	}
	return row, nil
}

// Named is a hat of the wardrobe.
func Named(name string) (Row, error) {
	all, err := book()
	if err != nil {
		return Row{}, err
	}
	row, ok := all[name]
	if !ok {
		return Row{}, fmt.Errorf("%w: %q", ErrHeadwear, name)
	}
	return row, nil
}
