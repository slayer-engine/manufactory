// Package architeuthis makes what only that ship has.
package architeuthis

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The porcupine's quills are the outside of its lamps: one pair for every panel
// of the shell, off the same list. The great quill is about the size of an arm.
// A lesser one winds round it, lets go near the end, and goes on the same way a
// little to one side. The great quill's tip carries the panel's white lamp and
// the lesser one's its red, green and blue, so a light within is a light
// without, by the same name and off the same table.

const (
	quillLong  = .74  // the great quill, metres
	quillRoot  = .025 // its radius where it leaves the hull
	quillTip   = .0060
	quillSunk  = .05   // how far it goes into the hull
	vineRoot   = .0088 // the lesser quill's radius
	vineTip    = .0042
	vineLong   = 1.06 // how far along the great one it ends, as a share
	vineFrom   = .07  // where it comes out of the ferrule
	vineLets   = .70  // where it lets go
	vineClear  = .97  // where it is running straight again
	vineAside  = .070 // how far to the side it ends up
	vineTurns  = 2.9
	quillLean  = 24 * math.Pi / 180 // they lie aft, as a porcupine's do
	quillStray = 6 * math.Pi / 180
	quillKinds = 6 // different windings, half of them left handed
	quillRound = 20
	vineRound  = 12
	quillBead  = .0110 // the white lamp's radius
	vineSleeve = .0080 // a colour lamp's radius, and half its length
	vineEvery  = .026  // from one colour lamp to the next
	quillReach = .0145 // covers a lamp from its middle, past rounding
)

// quillAt is how thick the great quill is at a share of its length. It is
// fullest a little way out, as a feather's or a hair's root is.
func quillAt(share float64) float64 {
	s := min(max(share, 0), 1)
	return (quillTip + (quillRoot-quillTip)*math.Pow(1-s, .72)) * (1 + .07*math.Sin(math.Pi*min(s/.4, 1)))
}

// vineAt is the lesser quill's radius at a share of the great one's length.
func vineAt(share float64) float64 {
	s := min(max(share/vineLong, 0), 1)
	return vineTip + (vineRoot-vineTip)*math.Pow(1-s, .6)
}

// vine is where the lesser quill's middle is at a share of the great one's
// length, for one winding.
func vine(share float64, kind int) maths.Vec {
	hand := 1.0
	if kind%2 == 1 {
		hand = -1
	}
	// the winding slows to nothing as it lets go, so it leaves without a kink
	wound := min(share, vineLets)
	if share > vineLets {
		t := min((share-vineLets)/(vineClear-vineLets), 1)
		wound += (vineClear - vineLets) * (t - t*t + t*t*t/3)
	}
	turn := hand*2*math.Pi*vineTurns*(wound-vineFrom)/(vineLets-vineFrom) + 2*math.Pi*float64(kind)/quillKinds
	hug := quillAt(share) + vineAt(share)*.80
	t := min(max((share-vineLets)/(vineClear-vineLets), 0), 1)
	away := hug + (vineAside-hug)*t*t*t*(t*(6*t-15)+10)
	s, c := math.Sincos(turn)
	return maths.V(away*c, away*s, quillLong*share)
}

// skin is one or more tubes of one stuff, with their own shaded normals.
type skin struct {
	corners, normals []maths.Vec
	faces            [][3]int
}

// tube adds a skin round a line of places.
func (pile *skin) tube(around int, places []maths.Vec, thick func(i int) float64) {
	side, base := maths.XAxis, len(pile.corners)
	for i, at := range places {
		ahead := places[min(i+1, len(places)-1)].Sub(places[max(i-1, 0)]).Unit()
		side = side.Sub(ahead.Scale(side.Dot(ahead))).Unit()
		up := ahead.Cross(side)
		for k := range around {
			s, c := math.Sincos(2 * math.Pi * float64(k) / float64(around))
			out := side.Scale(c).Add(up.Scale(s))
			pile.corners, pile.normals = append(pile.corners, at.Add(out.Scale(thick(i)))), append(pile.normals, out)
			if i == 0 {
				continue
			}
			a, b := base+(i-1)*around+k, base+(i-1)*around+(k+1)%around
			pile.faces = append(pile.faces, [3]int{a, b, a + around}, [3]int{b, b + around, a + around})
		}
	}
}

// quillPart is one skin of a pair and what it is made of.
type quillPart struct {
	shape *mesh.Mesh
	of    *thing.Material
}

// quillPair is the skins of one winding, along plus z from the hull, one to a stuff.
// Slim is how thick it all is against the authored pair; the length stays.
func quillPair(kind int, looks quillLooks, slim float64) ([]quillPart, error) {
	piles := map[*thing.Material]*skin{}
	var order []*thing.Material
	add := func(of *thing.Material, around, steps int, from, to float64, at func(share float64) maths.Vec, thick func(share float64) float64) {
		places := make([]maths.Vec, steps+1)
		share := func(i int) float64 { return from + (to-from)*float64(i)/float64(steps) }
		for i := range places {
			places[i] = slimmed(at(share(i)), slim)
		}
		if piles[of] == nil {
			piles[of], order = &skin{}, append(order, of)
		}
		piles[of].tube(around, places, func(i int) float64 { return slim * thick(share(i)) })
	}
	straight := func(share float64) maths.Vec { return maths.V(0, 0, quillLong*share) }
	// banded dark and pale, as a real one is
	bands := []float64{-quillSunk / quillLong, .16, .36, .52, .70, .84, 1}
	for i := range len(bands) - 1 {
		of := looks.dark
		if i%2 == 1 {
			of = looks.pale
		}
		add(of, quillRound, 8, bands[i], bands[i+1], straight, quillAt)
	}
	add(looks.vine, vineRound, 110, 0, vineLong, func(share float64) maths.Vec { return vine(share, kind) }, vineAt)
	// the ferrule both come out of
	collar := func(share float64) float64 {
		t := share * quillLong / .052
		return .040 - .008*t + .003*math.Sin(3*math.Pi*min(max(t, 0), 1))
	}
	add(looks.brass, quillRound, 10, -quillSunk/quillLong, .052/quillLong, straight, collar)
	lid := func(share float64) float64 { return .032 * (1 - (share*quillLong-.052)/.0101) }
	add(looks.brass, quillRound, 2, .052/quillLong, .062/quillLong, straight, lid)
	var parts []quillPart
	for _, of := range order {
		made, err := mesh.New(piles[of].corners, piles[of].faces, piles[of].normals, true)
		if err != nil {
			return nil, fmt.Errorf("a quill of kind %d: %w", kind, err)
		}
		parts = append(parts, quillPart{made, of})
	}
	return parts, nil
}

// slimmed is a place in a pair, drawn in toward the great quill.
func slimmed(at maths.Vec, slim float64) maths.Vec {
	return maths.V(at.X*slim, at.Y*slim, at.Z)
}

type quillLooks struct{ dark, pale, vine, brass *thing.Material }

// newQuillLooks is the horn, copper and brass the quills are made of.
func newQuillLooks(brassMetal *thing.Metal) quillLooks {
	brass := &thing.Material{Name: "quill ferrule brass", Colour: maths.RGB(.16, .095, .035), Metal: brassMetal,
		Gloss: .82, Satin: .40, Film: &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.16, .27, .48}}}
	return quillLooks{brass: brass,
		dark: &thing.Material{Name: "quill horn, dark", Colour: maths.RGB(.020, .017, .016), Gloss: .75, Index: 1.54, Satin: .28},
		pale: &thing.Material{Name: "quill horn, pale", Colour: maths.RGB(.62, .52, .36), Gloss: .75, Index: 1.54, Satin: .28},
		vine: &thing.Material{Name: "lesser quill, old copper", Colour: maths.RGB(.14, .055, .025), Metal: thing.Copper(), Gloss: .85, Satin: .34,
			Film: &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.14, .22, .30}}}}
}

// Panel is one panel of the sensor bay as the hull sees it: its middle, where the
// white lamp is, the places of its red, green and blue ones, and which way is in.
// Panels are numbered as the bay numbers them.
type Panel struct {
	Centre, Inward maths.Vec
	Colours        [3]maths.Vec
}

// axes is the across and up of something that faces a way.
func axes(facing maths.Vec) (right, up maths.Vec) {
	vertical := maths.YAxis
	if math.Abs(facing.Y) > .92 {
		vertical = maths.XAxis
	}
	right = vertical.Cross(facing).Unit()
	return right, facing.Cross(right).Unit()
}

// quillPose is where a panel's pair stands and which winding it is: out of the
// panel's middle, laid aft, and straying a little from its neighbours.
func quillPose(cell Panel, number int, seed uint64) (maths.Subspace, int) {
	dice := func(salt int64) float64 { return noise.Hash2(seed, int64(number), salt) }
	out := cell.Inward.Scale(-1)
	aft := maths.ZAxis.Sub(out.Scale(out.Z))
	way := out
	if long := aft.Len(); long > 1e-6 {
		lean := quillLean * min(long, 1)
		way = out.Scale(math.Cos(lean)).Add(aft.Scale(math.Sin(lean) / long))
	}
	right, up := axes(cell.Inward)
	stray := quillStray * math.Sqrt(dice(1))
	s, c := math.Sincos(2 * math.Pi * dice(2))
	way = way.Add(right.Scale(math.Tan(stray) * c)).Add(up.Scale(math.Tan(stray) * s)).Unit()
	turn := maths.Identity
	if axis := maths.ZAxis.Cross(way); axis.Len() > 1e-9 {
		turn = maths.Rotation(axis.Unit(), math.Acos(min(max(way.Z, -1), 1)))
	} else if way.Z < 0 {
		turn = maths.Rotation(maths.XAxis, math.Pi)
	}
	return maths.NewSubspace(cell.Centre, turn, .86+.28*dice(3)), int(dice(4)*quillKinds) % quillKinds
}

// quillLamp is where a lamp of a pair is in the pair's own space: the white one
// on the great quill's tip and the colours in rings by the lesser one's.
func quillLamp(channel, kind int) (at, facing maths.Vec) {
	if channel == lightrig.ContactChannels-1 {
		return maths.V(0, 0, quillLong+.004), maths.ZAxis
	}
	share := vineLong - (.012+vineEvery*float64(channel))/quillLong
	return vine(share, kind), maths.ZAxis
}

// Quills stands a pair behind every panel, lit from the board that lights the bay.
// Slim is how thick they are against the authored pair, which is what a crowd of
// small panels asks for. They keep their length.
func Quills(panels []Panel, inside *lightrig.Board, seed uint64, slim float64, brass *thing.Metal) ([]thing.Thing, error) {
	outside, err := lightrig.Mirror(inside.Rig(), func(number int, _ lightrig.Lamp) (at, facing maths.Vec) {
		cell, channel := number/lightrig.ContactChannels, number%lightrig.ContactChannels
		pose, kind := quillPose(panels[cell], cell, seed)
		at, facing = quillLamp(channel, kind)
		return pose.Out(slimmed(at, slim)), pose.Orientation.Out(facing)
	})
	if err != nil {
		return nil, err
	}
	board, err := inside.On(outside)
	if err != nil {
		return nil, err
	}
	looks := newQuillLooks(brass)
	var pairs [quillKinds][]quillPart
	for kind := range pairs {
		if pairs[kind], err = quillPair(kind, looks, slim); err != nil {
			return nil, err
		}
	}
	var made []thing.Thing
	for number, panel := range panels {
		pose, kind := quillPose(panel, number, seed)
		for _, part := range pairs[kind] {
			made = append(made, thing.Thing{Shape: part.shape, Material: part.of, Motion: thing.Still(pose)})
		}
	}
	leads, err := wires(panels, looks.vine, slim)
	if err != nil {
		return nil, err
	}
	made = append(made, leads)
	lit := make([]beads, len(outside.Kinds()))
	for number := range outside.Len() {
		lamp := outside.Lamp(number)
		radius := vineSleeve
		if lamp.Kind == lightrig.ContactChannels-1 {
			radius = quillBead
		}
		lit[lamp.Kind].add(lamp.At, lamp.Facing, radius*slim)
	}
	for kind, pile := range lit {
		shape, err := mesh.New(pile.corners, pile.faces, pile.normals, true)
		if err != nil {
			return nil, fmt.Errorf("the quills' lamps: %w", err)
		}
		of := outside.Kinds()[kind]
		made = append(made, thing.Thing{Shape: shape, Motion: thing.Still(maths.Local()), Material: &thing.Material{
			Name: "quill " + of.Name, Colour: of.Curve[0].Colour, Texture: board.Paint(kind), Shine: board.Shine(kind)}})
	}
	return made, nil
}

// beads is many small round lamps in one skin. Each is a dome from a little below
// its middle to its top: the rest is inside the quill it stands on, and there are
// four hundred thousand of them.
type beads struct {
	corners, normals []maths.Vec
	faces            [][3]int
}

// add puts one bead at a place, its round side the way it faces.
func (pile *beads) add(at, facing maths.Vec, radius float64) {
	const around, rings, under = 10, 4, .45
	right, over := axes(facing)
	base := len(pile.corners)
	put := func(out maths.Vec) {
		pile.corners, pile.normals = append(pile.corners, at.Add(out.Scale(radius))), append(pile.normals, out)
	}
	for j := range rings {
		s, c := math.Sincos(-under + (math.Pi/2+under)*float64(j)/rings)
		for k := range around {
			ss, cc := math.Sincos(2 * math.Pi * (float64(k) + float64(j)/2) / around)
			put(right.Scale(c * cc).Add(over.Scale(c * ss)).Add(facing.Scale(s)))
		}
	}
	put(facing)
	top := len(pile.corners) - 1
	for k := range around {
		next := (k + 1) % around
		for j := range rings - 1 {
			a, b := base+j*around+k, base+j*around+next
			pile.faces = append(pile.faces, [3]int{a, b, a + around}, [3]int{b, b + around, a + around})
		}
		pile.faces = append(pile.faces, [3]int{top - around + k, top - around + next, top})
	}
}

// wires is what joins the lesser quills to their lamps: over the hull from the
// back of each panel's red, green and blue to the ferrule in its middle.
func wires(panels []Panel, of *thing.Material, slim float64) (thing.Thing, error) {
	const around, steps = 5, 3
	thick, rise := .0042*slim, .030*slim
	var corners, normals []maths.Vec
	var faces [][3]int
	for _, panel := range panels {
		out := panel.Inward.Scale(-1)
		for _, from := range panel.Colours {
			along := panel.Centre.Sub(from)
			side := out.Cross(along.Unit())
			for j := range steps + 1 {
				t := float64(j) / steps
				at := from.Add(along.Scale(t)).Add(out.Scale(thick + rise*t*t))
				for k := range around {
					s, c := math.Sincos(2 * math.Pi * float64(k) / around)
					way := out.Scale(c).Add(side.Scale(s))
					corners, normals = append(corners, at.Add(way.Scale(thick))), append(normals, way)
					if j == 0 {
						continue
					}
					a := len(corners) - 1 - around
					b := a - k + (k+1)%around
					faces = append(faces, [3]int{a, a + around, b}, [3]int{b, a + around, b + around})
				}
			}
		}
	}
	shape, err := mesh.New(corners, faces, normals, true)
	if err != nil {
		return thing.Thing{}, fmt.Errorf("the quills' wires: %w", err)
	}
	return thing.Thing{Shape: shape, Material: of, Motion: thing.Still(maths.Local())}, nil
}
