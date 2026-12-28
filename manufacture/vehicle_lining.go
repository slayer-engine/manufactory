package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// A sail is drawn from outside as a solid fin. A lining is the inside of it,
// for a room that goes up into it: walls that follow the fin's own skin a hand
// in from it, a flat wall across each end, and a deck over the top with a round
// hole in it for a hatch. Each is a part, and all four say the same sections.

// vehicleLining says which side of the inside a part is, and of what sail.
type vehicleLining struct {
	// Part is side, for both side walls, or fore, aft or deck.
	Part string `yaml:"part"`
	// Sections are the sail's own, from its foot up, in the room's space: how
	// high, where it begins along z, how long it is and how thick.
	Sections [][4]float64 `yaml:"sections"`
	// From and To are how far along z the lining goes, and Foot and Top how
	// high it starts and stops.
	From float64 `yaml:"from"`
	To   float64 `yaml:"to"`
	Foot float64 `yaml:"foot"`
	Top  float64 `yaml:"top"`
	// Round is the hull the sail stands on, as how high its middle is and its
	// radius: where that is over the foot, a wall starts on it. Nought is none.
	Round [2]float64 `yaml:"round"`
	// Inset is how far in from the sail's skin it is, and Deep its thickness.
	Inset float64 `yaml:"inset"`
	Deep  float64 `yaml:"deep"`
	// Hole is the hatch's in the deck: x, z and radius. Nought is no hole.
	Hole [3]float64 `yaml:"hole"`
}

// How finely a lining is cut; picked, so that no step in it turns by more than
// a degree and the deck's corners are cut within two centimetres.
const (
	liningAlong = 48
	liningUp    = 16
	liningRound = 720
	sailTail    = .08 // the sail's tail, of its thickness, as foil draws it
)

// half is half the width of the room inside the sail at a height and a place
// along it: nought where the sail is no wider than its lining.
func (made vehicleLining) half(y, z float64) float64 {
	low, high := made.Sections[0], made.Sections[1]
	for _, next := range made.Sections[2:] {
		if y > high[0] {
			low, high = high, next
		}
	}
	share := min(max((y-low[0])/(high[0]-low[0]), 0), 1)
	at := func(k int) float64 { return low[k] + (high[k]-low[k])*share }
	along := (z - at(1)) / at(2)
	if along <= 0 || along >= 1 {
		return 0
	}
	return max(alfaHalf(along, at(3), sailTail)-made.Inset, 0)
}

// sound says whether the sections are in order and the lining is in them.
func (made vehicleLining) sound() bool {
	if len(made.Sections) < 2 || !vehicleDims(made.Deep, made.To-made.From,
		made.Top-made.Foot, made.Top-made.stands(0)) || !(made.Inset >= 0) ||
		!vehicleValues(made.Round[:], 10000) {
		return false
	}
	for i, one := range made.Sections {
		if !vehicleValues(one[:], 10000) || !vehicleDims(one[2], one[3]) ||
			i > 0 && one[0] <= made.Sections[i-1][0] {
			return false
		}
	}
	narrow := math.Inf(1)
	for _, z := range []float64{made.From, made.To} {
		narrow = min(narrow, made.half(made.Foot, z), made.half(made.Top, z))
	}
	return narrow > 4*made.Deep
}

// checkLining refuses a lining that is not inside its sail.
func (spec vehiclePartSpec) checkLining() (maths.Box, error) {
	made := spec.Lining
	if made == nil || !made.sound() {
		return maths.Box{}, fmt.Errorf("sail-lining requires lining: its part, " +
			"the sail's sections from the foot up, and from, to, foot, top and " +
			"deep, all of it inside the sail")
	}
	wide := 0.0
	for i := range liningAlong + 1 {
		wide = max(wide, made.half(made.Foot, made.along(i)))
	}
	low, high := maths.V(-wide, made.Foot, made.From),
		maths.V(wide, made.Top, made.To)
	switch made.Part {
	case "side":
	case "fore":
		low.Z, high.Z = made.From-made.Deep, made.From
	case "aft":
		low.Z, high.Z = made.To, made.To+made.Deep
	case "deck":
		low.Y, high.Y = made.Top, made.Top+made.Deep
		low.Z, high.Z = made.From-made.Deep, made.To+made.Deep
		x, z, r := made.Hole[0], made.Hole[1], made.Hole[2]
		if r < 0 || r > 0 && (z-r < made.From || z+r > made.To ||
			math.Abs(x)+r > made.half(made.Top, z)) {
			return maths.Box{}, fmt.Errorf("the hatch is not in the deck")
		}
	default:
		return maths.Box{}, fmt.Errorf("lining's part is side, fore, aft or "+
			"deck, and not %q", made.Part)
	}
	return maths.NewBox(low, high), nil
}

// along is a place along the lining, of so many.
func (made vehicleLining) along(i int) float64 {
	return made.From + (made.To-made.From)*float64(i)/liningAlong
}

// up is a height on the lining, of so many, on a wall that starts at a foot.
func (made vehicleLining) up(foot float64, j int) float64 {
	return foot + (made.Top-foot)*float64(j)/liningUp
}

// stands is how high a wall starts, so far out from the middle.
func (made vehicleLining) stands(x float64) float64 {
	middle, radius := made.Round[0], made.Round[1]
	if radius <= math.Abs(x) {
		return made.Foot
	}
	return max(made.Foot, middle+math.Sqrt(radius*radius-x*x))
}

// side is a place on the starboard wall, on its face and its back. The wall is
// a little further in where it starts higher, so its foot is found twice.
func (made vehicleLining) side(i, j int) (face, back maths.Vec) {
	z := made.along(i)
	foot := made.stands(made.half(made.Foot, z))
	y := made.up(made.stands(made.half(foot, z)), j)
	x := made.half(y, z)
	return maths.V(x-made.Deep, y, z), maths.V(x, y, z)
}

// across is a place on the fore wall or the aft one, on its face and its back.
func (made vehicleLining) across(i, j int) (face, back maths.Vec) {
	at, behind := made.From, made.From-made.Deep
	if made.Part == "aft" {
		at, behind = made.To, made.To+made.Deep
	}
	share := 2*float64(i)/liningAlong - 1
	y := made.up(made.stands(made.half(made.Foot, at)*share), j)
	x := made.half(y, at) * share
	return maths.V(x, y, at), maths.V(x, y, behind)
}

// lining is the part's own side of it, as a closed solid.
func (spec vehiclePartSpec) lining() bentSkin {
	made := *spec.Lining
	var out shell
	switch made.Part {
	case "side":
		out.slab(liningAlong, liningUp, made.side)
		out.twin()
	case "deck":
		out.slab(liningRound, 1, made.decking)
	default:
		out.slab(liningAlong, liningUp, made.across)
	}
	return out.form()
}

// twin adds the same again to port, seen in a mirror.
func (made *shell) twin() {
	for _, one := range slices.Clone(made.skin) {
		for k := range one {
			one[k].X = -one[k].X
		}
		one[1], one[2] = one[2], one[1]
		made.skin = append(made.skin, one)
		made.normals = append(made.normals, [3]maths.Vec{})
	}
}

// decking is a place on the deck, under and over: j nought is the hatch's edge,
// or the middle, and one the lining's, straight out from it at a turn.
func (made vehicleLining) decking(i, j int) (under, over maths.Vec) {
	x, z := made.Hole[0], made.Hole[1]
	if made.Hole[2] == 0 {
		z = (made.From + made.To) / 2
	}
	sin, cos := math.Sincos(2 * math.Pi * float64(i%liningRound) / liningRound)
	far := made.Hole[2]
	if j == 1 {
		// a little into the walls, so that no light shows round it
		far = made.reach(x, z, cos, sin) + made.Deep
	}
	at := func(y float64) maths.Vec { return maths.V(x+far*cos, y, z+far*sin) }
	return at(made.Top), at(made.Top + made.Deep)
}

// reach is how far it is from a place on the deck to the lining, one way.
func (made vehicleLining) reach(x, z, cos, sin float64) float64 {
	near, far := 0.0, 2*(made.To-made.From)
	for range 40 {
		half := (near + far) / 2
		on := z + half*sin
		if on >= made.From && on <= made.To &&
			math.Abs(x+half*cos) <= made.half(made.Top, on) {
			near = half
			continue
		}
		far = half
	}
	return near
}

// slab adds a sheet with a thickness, by the two faces' places on its grid. Its
// four edges are closed, but for the first and the last where they are one, as
// they are when the grid goes round in a ring.
func (made *shell) slab(n, m int, at func(i, j int) (face, back maths.Vec)) {
	start, _ := at(0, 0)
	stop, _ := at(n, 0)
	ring := start == stop
	for i := range n {
		for j := range m {
			a, e := at(i, j)
			b, f := at(i+1, j)
			c, g := at(i+1, j+1)
			d, h := at(i, j+1)
			made.flat(a, b, c, d)
			made.flat(h, g, f, e)
			if i == 0 && !ring {
				made.flat(a, d, h, e)
			}
			if i == n-1 && !ring {
				made.flat(b, f, g, c)
			}
			if j == 0 {
				made.flat(a, e, f, b)
			}
			if j == m-1 {
				made.flat(d, c, g, h)
			}
		}
	}
}
