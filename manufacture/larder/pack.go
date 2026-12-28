package larder

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/materials/tissue"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// resting is one piece where it has come to rest.
type resting struct {
	one  piece
	at   maths.Vec
	turn maths.Orientation
}

// lays are the ways a row of pieces can lie.
var lays = map[string]func(Cell, Bit, uint64) []resting{
	"loose": loose, "settled": settled, "standing": standing, "laid": laid,
	"glass": onGlass, "top": floated, "foot": sunk, "folded": nil,
	"piled": settled, "racked": racked, "hung": hung,
}

// Lays are the names of the ways to lie.
func Lays() []string { return slices.Sorted(maps.Keys(lays)) }

// within is a place anywhere over the room's floor.
func (cell Cell) within(drawn *chance, up float64) maths.Vec {
	if cell.flat {
		return maths.V(cell.Half[0]*drawn.either(), up,
			cell.Half[1]*drawn.either())
	}
	sine, cosine := math.Sincos(fullTurn * drawn.next())
	out := cell.Half[0] * math.Sqrt(drawn.next())
	return maths.V(out*cosine, up, out*sine)
}

// loose hangs pieces all through the jelly, any way up.
func loose(cell Cell, bit Bit, seed uint64) []resting {
	all := make([]resting, bit.Count)
	for i := range all {
		one, drawn := bit.one(seed, i)
		up := cell.Floor + (cell.Level-cell.Floor)*drawn.next()
		all[i] = resting{one, cell.within(drawn, up), drawn.tumbled()}
	}
	return all
}

// floated lies pieces flat under the top.
func floated(cell Cell, bit Bit, seed uint64) []resting {
	return banded(cell, bit, seed, cell.Level, -1)
}

// sunk lies them flat on the floor.
func sunk(cell Cell, bit Bit, seed uint64) []resting {
	return banded(cell, bit, seed, cell.Floor, 1)
}

// banded lies pieces flat near a height, a few deep, to one side of it.
func banded(cell Cell, bit Bit, seed uint64, from, side float64) []resting {
	const deep, tilt = 2.2, .30
	all := make([]resting, bit.Count)
	for i := range all {
		one, drawn := bit.one(seed, i)
		up := from + side*(one.half.Z+pressGap)*(1+deep*drawn.next())
		turn := maths.Rotation(maths.YAxis, fullTurn*drawn.next()).
			Then(maths.Rotation(maths.XAxis,
				-math.Pi/2+tilt*drawn.either()))
		all[i] = resting{one, cell.within(drawn, up), turn}
	}
	return all
}

// onGlass sticks pieces to the inside of the wall, flat.
func onGlass(cell Cell, bit Bit, seed uint64) []resting {
	all := make([]resting, bit.Count)
	for i := range all {
		one, drawn := bit.one(seed, i)
		round := fullTurn * drawn.next()
		up := cell.Floor + (cell.Level-cell.Floor)*drawn.next()
		sine, cosine := math.Sincos(round)
		way := maths.V(sine, 0, cosine)
		at := maths.V(0, up, 0).Add(way.Scale(cell.Half[0] / 2))
		room, _ := cell.wall(at)
		at = at.Add(way.Scale(room - one.half.Z - pressGap))
		all[i] = resting{one, at, maths.Rotation(maths.YAxis, round).
			Then(maths.Rotation(maths.ZAxis, fullTurn*drawn.next()))}
	}
	return all
}

// standing stands long pieces up round the wall, as many as go, and the rest
// inside them.
func standing(cell Cell, bit Bit, seed uint64) []resting {
	const lean, turned, snug, inner = .05, .10, .90, .45
	ring := cell.Half[0] - bit.Size[2]/2 - pressGap
	room := max(1, int(fullTurn*ring/(bit.Size[0]*snug)))
	outer := min(room, bit.Count)
	all := make([]resting, bit.Count)
	for i := range all {
		one, drawn := bit.one(seed, i)
		out, round := ring, fullTurn*float64(i)/float64(outer)
		if i >= outer {
			left := max(1, bit.Count-outer)
			out, round = ring*inner, fullTurn*float64(i)/float64(left)
		}
		round += .15 * drawn.either() * bit.Size[0] / ring
		sine, cosine := math.Sincos(round)
		at := maths.V(out*sine, cell.Floor+one.half.Y+pressGap, out*cosine)
		all[i] = resting{one, at,
			maths.Rotation(maths.YAxis, round+turned*drawn.either()).
				Then(maths.Rotation(maths.ZAxis, lean*drawn.either()))}
	}
	return all
}

// laid lies long pieces side by side in a tin, heads and tails, skin up.
func laid(cell Cell, bit Bit, seed uint64) []resting {
	all := make([]resting, bit.Count)
	room := 2*cell.Half[1] - bit.Size[0]
	apart := room / float64(max(1, bit.Count-1))
	flat := maths.Rotation(maths.XAxis, -math.Pi/2).
		Then(maths.Rotation(maths.ZAxis, -math.Pi/2))
	for i := range all {
		one, drawn := bit.one(seed, i)
		up := max(cell.Floor+one.half.Z, cell.Level-one.half.Z)
		across := -room/2 + apart*float64(i)
		if bit.Count == 1 {
			across = 0
		}
		turn := math.Pi*float64(i%2) + .03*drawn.either()
		all[i] = resting{one, maths.V(.002*drawn.either(), up, across),
			maths.Rotation(maths.YAxis, turn).Then(flat)}
	}
	return all
}

// settled drops round pieces in and lets them come to rest on each other.
func settled(cell Cell, bit Bit, seed uint64) []resting {
	const passes, fall = 260, .10
	all := loose(cell, bit, seed)
	big := piece.reach
	for pass := range passes {
		for i := range all {
			if pass < passes*3/4 {
				all[i].at.Y -= fall * big(all[i].one)
			}
			for j := range i {
				parted(&all[i].at, &all[j].at,
					big(all[i].one)+big(all[j].one))
			}
		}
		for i := range all {
			all[i].at = cell.kept(all[i].at, big(all[i].one)+pressGap)
		}
	}
	return all
}

// reach is the ball a piece takes up among others.
func (one piece) reach() float64 {
	thick := one.half.Z
	if one.kind() == "roll" {
		thick = one.half.X // its thickness is one turn's
	}
	return (one.half.X + one.half.Y + thick) / 3
}

// inProportion is how many of a row go in a room, a jar of a third of a litre
// having the row's own count. What lies on a wall or a floor goes by its area.
func (bit Bit) inProportion(cell Cell) int {
	const litres = 3e-4 // cubic metres, a third of a litre
	area := math.Pi * cell.Half[0] * cell.Half[1]
	if cell.flat {
		area = 4 * cell.Half[0] * cell.Half[1]
	}
	share := area * (cell.Level - cell.Floor) / litres
	switch bit.lay() {
	case "laid", "piled", "racked", "hung":
		share = 1 // just so many
	case "glass", "top", "foot":
		share = math.Pow(max(share, 0), 2.0/3)
	}
	return max(1, int(math.Round(float64(bit.Count)*share)))
}

// parted moves two pieces apart by half each until they only touch.
func parted(a, b *maths.Vec, apart float64) {
	way := a.Sub(*b)
	long := way.Len()
	if long >= apart || long == 0 {
		return
	}
	way = way.Scale((apart - long) / (2 * long))
	*a, *b = a.Add(way), b.Sub(way)
}

// kept is a ball's middle put back where the ball is inside the room.
func (cell Cell) kept(at maths.Vec, radius float64) maths.Vec {
	at.Y = max(min(at.Y, cell.Level-radius), cell.Floor+radius)
	if room, out := cell.wall(at); room < radius {
		at = at.Add(out.Scale(room - radius))
	}
	return at
}

// rowApart is from one row's seed to the next, so that no two are drawn alike.
const rowApart = 977

// Fill is all that is in a vessel but what it is poured full of: one skin for
// each row.
func Fill(name string, bits []Bit, cell Cell, seed uint64) ([]thing.Thing,
	error) {
	made := make([]thing.Thing, 0, len(bits))
	for i, bit := range bits {
		if err := bit.Check(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if bit.lay() == "folded" && cell.flat {
			return nil, fmt.Errorf("%w: %s: leaves are folded into round "+
				"vessels only", ErrLarder, name)
		}
		bit.Count = bit.inProportion(cell)
		own := seed + uint64(i)*rowApart
		skin := bit.skin(cell, own)
		if len(skin.Faces) == 0 {
			continue // all of it is where nobody can see
		}
		one, err := bit.filled(fmt.Sprintf("%s %s %d", name, bit.kind(), i),
			skin, own)
		if err != nil {
			return nil, fmt.Errorf("%s, row %d: %w", name, i+1, err)
		}
		made = append(made, one)
	}
	return made, nil
}

// filled is one row's pieces, all in one skin, as a thing.
func (bit Bit) filled(name string, skin *Skin, seed uint64) (thing.Thing,
	error) {
	shape, err := skin.Mesh(Round)
	if err != nil {
		return thing.Thing{}, err
	}
	of, err := bit.material(name, seed)
	if err != nil {
		return thing.Thing{}, err
	}
	made := thing.Thing{Shape: shape, Motion: thing.Still(maths.Local()),
		Material: of}
	made.Attrs.Clear = of.Through > 0
	return made, nil
}

// skin is a row's pieces where they lie, pressed into the room. One that is
// nowhere to be seen is not there.
func (bit Bit) skin(cell Cell, seed uint64) *Skin {
	skin, cut := &Skin{}, bit.cut()
	put := func(number int, at Spot) {
		corners, faces := len(skin.Corners), len(skin.Faces)
		skin.Wrap(cut.rows, cut.round, cut.looped, float64(number), at)
		if cell.hides(skin.Corners[corners:]) {
			skin.Corners = skin.Corners[:corners]
			skin.Paint, skin.Faces = skin.Paint[:corners], skin.Faces[:faces]
		}
	}
	if bit.lay() == "folded" {
		for i, pose := range leafPoses(cell, bit, seed) {
			one, _ := bit.one(seed, i)
			put(i, cell.leafOn(one, pose))
		}
		return skin
	}
	for i, lies := range lays[bit.lay()](cell, bit, seed) {
		shape := cut.shape(lies.one)
		put(i, func(u, v float64) maths.Vec {
			return cell.Press(lies.turn.Out(shape(u, v)).Add(lies.at))
		})
	}
	return skin
}

// How food takes light where a row does not say.
const (
	foodGloss = .55
	foodIndex = 1.40 // a wet skin
	foodSatin = .28
	letsDepth = .002 // how deep a row's lets are for
	letsShare = .45  // of its light goes in to come through
	letsNone  = .004 // the share at which light is as good as gone
)

// material is a row's look.
func (bit Bit) material(name string, seed uint64) (*thing.Material, error) {
	of := thing.Material{Name: name, Colour: light(bit.Colour),
		Gloss: foodGloss, Index: foodIndex, Satin: foodSatin}
	if bit.Gloss != nil {
		of.Gloss = *bit.Gloss
	}
	if bit.Clear > 0 {
		// air in brine: it outranks the brine and the glass round it
		of.Colour, of.Gloss = maths.Grey(1), 1
		of.Index, of.Through, of.Rank, of.Satin = bit.Clear, 1, 3, 0
		return &of, nil
	}
	of.Texture = &Paint{bit: bit, seed: seed}
	slab, err := throughFood(bit.Lets)
	of.ThinTissue = slab
	return &of, err
}

// throughFood is food that light comes through where it is thin. None in any
// colour is food that it does not.
func throughFood(lets [3]float64) (thing.ThinTissue, error) {
	most := max(lets[0], lets[1], lets[2])
	if most <= 0 {
		return thing.ThinTissue{}, nil
	}
	var takes [3]float64
	for channel, let := range lets {
		takes[channel] = -math.Log(max(let, letsNone)) / letsDepth
	}
	return thing.NewThinTissue([]tissue.Layer{{
		Thickness:  letsDepth * math.Log(letsNone) / math.Log(most),
		Absorption: light(takes)}}, letsShare)
}

// light is three numbers as light.
func light(c [3]float64) maths.Light { return maths.RGB(c[0], c[1], c[2]) }
