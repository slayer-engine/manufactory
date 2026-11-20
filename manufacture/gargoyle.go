package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/manufacture/cities"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// a gargoyle is a carved stone spout on a building, shaped like a
// creature. the creature is one of the kinds already made here, and it is
// used as a part: a gargoyle takes its shape and nothing else. the stone,
// the corbel it crouches on and the spout are the gargoyle's own.
//
// the front of the creature stands out of a corbel, and the rest of it
// goes into the wall behind, so that what is seen is one block with a
// creature coming out of it.
//
// the creature's own surface is set aside and the one stone put over
// every piece of it, so it and the corbel are the same material and the
// same grain.
//
// to add a creature, such as the hatzegopteryx when it is here: write its
// row as the others are, name it in gargoyleCreatures, and name it in the
// creature element of cities/cultures/gargoyle.yaml. nothing else knows
// the list.

// the places a gargoyle's pose is drawn from in its seed, and how far a
// seed may stray from the row's pose. the numbers are picked by eye.
const (
	// carving is the part of a seed a gargoyle's pose is drawn in, after
	// the parts the other kinds draw from.
	carving = housing + 1
	// yawSwing is how far, in degrees, a seed may turn a gargoyle's head
	// to either side of straight out of the wall.
	yawSwing = 14.0
	// pitchSwing is how far, in degrees, a seed may tip a gargoyle's head
	// up or down from its row's.
	pitchSwing = 6.0
	// sizeSwing is how much larger or smaller, as a share, a seed may
	// carve a gargoyle than its row's.
	sizeSwing = 0.1
)

// the draws of the pose, in the carving part of a seed
const (
	sizeDraw = iota
	yawDraw
	pitchDraw
)

// gargoyleStone is a stone a gargoyle is carved from: a rock with flecks
// in it, in patches as wide as the grain, and how much of a mirror the cut
// face is. picked by eye; none is measured.
type gargoyleStone struct {
	name         string
	rock, flecks maths.Light
	// share is how much of the face the flecks cover, nought to one, and
	// grain how wide a fleck is, in metres.
	share, grain float64
	gloss        float64
}

// look is the stone as a material of a name, for something at a scale: the
// texture is laid in the thing's own space, so a thing drawn at a tenth of
// its own size is given a grain ten times as wide to look the same. The
// diffuse colour is the average of rock and flecks, so a surface that is
// too far off to show the grain is the stone's average, as the texture's
// own band limit fades it to.
func (stone gargoyleStone) look(name string, number uint64,
	scale float64) *thing.Material {
	average := stone.rock.Scale(1 - stone.share).
		Add(stone.flecks.Scale(stone.share))
	return &thing.Material{Name: name, Colour: average, Gloss: stone.gloss,
		Texture: texture.Dusted{Rock: stone.rock, Dust: stone.flecks,
			Share: stone.share, Patch: stone.grain / scale, Seed: number}}
}

// gargoyleStones are the stones, by name: grey granite, with pale flecks
// of feldspar a few centimetres across, and weathered concrete, with broad
// dark stains where the water runs.
func gargoyleStones() map[string]gargoyleStone {
	return map[string]gargoyleStone{
		"granite": {name: "granite", rock: maths.RGB(0.24, 0.24, 0.25),
			flecks: maths.RGB(0.44, 0.4, 0.38), share: 0.4, grain: 0.025,
			gloss: 0.12},
		"concrete": {name: "concrete", rock: maths.RGB(0.46, 0.45, 0.43),
			flecks: maths.RGB(0.38, 0.37, 0.35), share: 0.5, grain: 0.45,
			gloss: 0.04},
	}
}

// gargoyleCreature is how a creature of the catalogue is carved as a
// gargoyle. Its own frame is the creature's: it faces along x for the
// animals that swim or walk, and the pose says how that is turned to face
// out of a wall.
type gargoyleCreature struct {
	// study is the creature at rest, in its own frame, in its own materials,
	// which are set aside.
	study func() ([]thing.Thing, error)
	// scale is how large the creature is carved, as a share of its own size.
	scale float64
	// roll, pitch and yaw are the turns, in degrees, that take the creature
	// from its own frame to the block's, in that order, the roll about its
	// own x, the pitch about its z and the yaw about the vertical. lean is
	// then how far the whole is tipped about the line along the wall,
	// positive out of the wall.
	roll, pitch, yaw, lean float64
	// held is the point of the creature, in its own frame, that is held in
	// place on the block: where it comes out of the wall, or where it grips.
	held maths.Vec
	// up is how high that point is over the top of the slab, in metres,
	// and out how far from the wall's face, as a share of how far the slab
	// stands out.
	up, out float64
	// mouth is the creature's spout, in its own frame: its mouth, or for a
	// squid its funnel.
	mouth maths.Vec
}

// allosaurusGargoyle is the allosaurus as a snarling head and shoulders:
// its body goes into the wall, its neck rises from the slab, and its head
// is tipped down over the edge with the lower jaw as the spout.
func allosaurusGargoyle() gargoyleCreature {
	return gargoyleCreature{
		study: func() ([]thing.Thing, error) {
			return AllosaurusStudy(0, maths.Local())
		},
		scale: 0.8, pitch: -14, yaw: -90,
		held: maths.V(1.3, 1.65, 0), up: -0.12, out: 0,
		mouth: maths.V(3.1, 2.14, 0),
	}
}

// orcaGargoyle is the orca as a blunt head and shoulders, nose down, its
// body in the wall behind and its snout the spout.
func orcaGargoyle() gargoyleCreature {
	return gargoyleCreature{
		study: func() ([]thing.Thing, error) {
			return OrcaClean05(0, maths.Local())
		},
		scale: 0.8, pitch: -22, yaw: -90,
		held: maths.V(1.4, -0.56, 0), up: -0.12, out: 0,
		mouth: maths.V(2.95, -0.25, 0),
	}
}

// squidGargoyle is the squid as a grotesque: its mantle up and leaning
// back to the wall, its head at the edge of the slab, and its arms hanging
// down into the corbel. Its funnel, which is a spout, faces out.
func squidGargoyle() gargoyleCreature {
	return gargoyleCreature{
		study: func() ([]thing.Thing, error) {
			return HumboldtSquidFive(0)
		},
		scale: 0.85, roll: -90, pitch: -90, lean: -20,
		held: maths.V(0.06, 0, 0), up: 0.3, out: 0.5,
		mouth: maths.V(0.035, -0.105, 0),
	}
}

// gargoyleCreatures are the creatures, by the name the culture's data
// gives them.
func gargoyleCreatures() map[string]gargoyleCreature {
	return map[string]gargoyleCreature{"allosaurus": allosaurusGargoyle(),
		"orca": orcaGargoyle(), "squid": squidGargoyle()}
}

// pose is where the creature stands in the block's frame: scaled, turned,
// and set so that its held point is where its row holds it. A seed strays
// from the row's size, yaw and pitch, so no two gargoyles of a row are the
// same.
func (creature gargoyleCreature) pose(from seed,
	block cities.GargoyleBlock) maths.Subspace {
	size := creature.scale * (1 + sizeSwing*from.swing(carving, sizeDraw, 0))
	yaw := creature.yaw + yawSwing*from.swing(carving, yawDraw, 0)
	pitch := creature.pitch + pitchSwing*from.swing(carving, pitchDraw, 0)
	turn := maths.Rotation(maths.XAxis, creature.lean*maths.Degree).Then(
		maths.Rotation(maths.YAxis, yaw*maths.Degree).Then(
			maths.Rotation(maths.ZAxis, pitch*maths.Degree).Then(
				maths.Rotation(maths.XAxis, creature.roll*maths.Degree))))
	hold := maths.V(0, creature.up, creature.out*block.Proud)
	return maths.NewSubspace(
		hold.Sub(turn.Out(creature.held.Scale(size))), turn, size)
}

// carve is the creature's shape in the stone, in the pose: every piece of
// it with its own material set aside and the stone's put on.
func (creature gargoyleCreature) carve(pose maths.Subspace,
	stone *thing.Material) (good, error) {
	pieces, err := creature.study()
	if err != nil {
		return good{}, err
	}
	carved := make([]thing.Thing, len(pieces))
	for index, piece := range pieces {
		local := piece.At(0)
		piece.Material = stone
		piece.Motion = thing.Still(local.Within(pose))
		carved[index] = piece
	}
	return good{dressed: looks{}, native: carved}, nil
}

// gargoyleRow is the kind of one creature in one stone: a gargoyle, on its
// corbel.
type gargoyleRow struct {
	creature gargoyleCreature
	stone    gargoyleStone
}

// made is the gargoyle at the quick detail level.
func (row gargoyleRow) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt is the gargoyle at the named detail level: the corbel, drawn by
// package cities, and the creature carved on it, in one stone. It returns
// errGood when the seed is not made.
func (row gargoyleRow) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	block, drawn, err := row.corbel(from, detail)
	if err != nil {
		return good{}, err
	}
	base, err := goodOfRendered(drawn)
	if err != nil {
		return good{}, err
	}
	for of, look := range base.dressed {
		base.dressed[of] = row.stone.look(look.Name, from.number, 1)
	}
	pose := row.creature.pose(from, block)
	carved, err := row.creature.carve(pose, row.stone.look(
		"gargoyle "+row.stone.name, from.number, pose.Scale))
	if err != nil {
		return good{}, err
	}
	return gather(base, carved)
}

// corbel is the block the gargoyle is carved from the wall out of, and
// what it draws at a detail level.
func (row gargoyleRow) corbel(from seed, detail string) (
	cities.GargoyleBlock, []cities.Rendered, error) {
	block, err := cities.Corbel(cities.Seed(from.number), row.stone.name)
	if err != nil {
		return cities.GargoyleBlock{}, nil, err
	}
	drawn, err := block.Design.Rendered(cities.Detail(detail))
	return block, drawn, err
}

// spouts is where the gargoyle lets water go, in its own frame: the
// creature's mouth, or its funnel, where the pose has put it. A gargoyle
// has one.
func (row gargoyleRow) spouts(from seed, detail string) ([]maths.Vec, error) {
	block, _, err := row.corbel(from, detail)
	if err != nil {
		return nil, err
	}
	pose := row.creature.pose(from, block)
	return []maths.Vec{pose.Out(row.creature.mouth)}, nil
}

// gargoyleRows is every gargoyle kind: each creature in each stone, named
// by cities.GargoyleKind, such as gargoyle-orca-granite, and a cornice of
// each stone, such as gargoyle-cornice-concrete.
func gargoyleRows() map[string]maker {
	rows := map[string]maker{}
	for stoneName, stone := range gargoyleStones() {
		for creatureName, creature := range gargoyleCreatures() {
			rows[cities.GargoyleKind(creatureName, stoneName)] = gargoyleRow{
				creature: creature, stone: stone}
		}
		rows[gargoyleCorniceName(stoneName)] = gargoyleCorniceRow{stone: stone}
	}
	return rows
}

// gargoyleCorniceName is the name of the kind that is a cornice wall of a
// stone with its row of gargoyles.
func gargoyleCorniceName(stone string) string {
	return fmt.Sprintf("%s-cornice-%s", cities.GargoyleKindPrefix, stone)
}
