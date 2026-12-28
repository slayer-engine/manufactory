package citrus

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The names of the tree's materials.
const (
	LookBark   = "citrus bark"
	LookAbove  = "citrus leaf, above"
	LookBelow  = "citrus leaf, below"
	LookRind   = "citrus rind"
	LookGreen  = "citrus green stalk"
	LookPetal  = "citrus petal"
	LookBehind = "citrus petal, behind"
	LookBud    = "citrus bud"
	LookStamen = "citrus stamen"
	LookAnther = "citrus anther"
)

// Sides round wood, by how thick it is, so that none shows its flats and no
// twig costs what a trunk does. A round thing with few sides also shades
// itself in dark dashes where the light just reaches it.
const (
	stoutWood   = .010
	stoutSides  = 56
	limbWood    = .0045
	limbSides   = 28
	thinWood    = .0022
	thinSides   = 16
	finestSides = 10
	thornSides  = 7
	stalkSides  = 9
)

// sidesOf is how many sides wood of a radius has.
func sidesOf(thick float64) int {
	switch {
	case thick >= stoutWood:
		return stoutSides
	case thick >= limbWood:
		return limbSides
	case thick >= thinWood:
		return thinSides
	}
	return finestSides
}

// skins are the tree's surfaces but its leaves', one to a material, and what
// the paint needs to know of each fruit.
type skins struct {
	bark, rind, green                  skin
	petal, behind, bud, stamen, anther skin
	fruitTones                         []fruitTone
}

// The trunk's shape at its foot, and how a branch joins; picked.
const (
	rootFlare   = .34 // of the trunk's girth, at the soil
	rootHigh    = .030
	rootLobes   = 5
	graftHigh   = .016
	stockWide   = 1.08 // the rootstock is a little stouter than what it bears
	collarWide  = .42  // how much a branch swells where it leaves
	barkRough   = .016 // of a stout stem's girth
	trunkPieces = 3    // finer steps on the trunk than its path has
)

// trunk is the trunk's radius at a height and a turn: rootstock below, a
// lumpy bulge where it was grafted, and roots starting at the soil.
func (made *tree) trunk(girth, up, turn float64) float64 {
	trunk, seed := made.row.Trunk, made.from.seed
	sin, cos := math.Sincos(turn)
	stock := 1 + (stockWide-1)*ease(trunk.Graft+graftHigh,
		trunk.Graft-graftHigh, up)
	lump := noise.Fractal(seed+31, 1.3*cos, up*60, 1.3*sin, 3)
	bulge := trunk.Bulge * (1 + .8*lump) *
		math.Exp(-math.Pow((up-trunk.Graft)/graftHigh, 2))
	flare := rootFlare * math.Exp(-max(up, 0)/rootHigh) *
		(1 + .35*math.Cos(rootLobes*turn))
	rough := noise.Fractal(seed+33, 2.2*cos, up*22, 2.2*sin, 4)
	return girth*(stock+flare+barkRough*rough) + bulge
}

// finer puts steps between a path's own, and their girths.
func finer(path []maths.Vec, girth []float64, pieces int) ([]maths.Vec,
	[]float64) {
	var places []maths.Vec
	var thick []float64
	for i := 1; i < len(path); i++ {
		for k := range pieces {
			share := float64(k) / float64(pieces)
			places = append(places, path[i-1].
				Add(path[i].Sub(path[i-1]).Scale(share)))
			thick = append(thick, girth[i-1]+(girth[i]-girth[i-1])*share)
		}
	}
	return append(places, path[len(path)-1]),
		append(thick, girth[len(girth)-1])
}

// wooden sews every shoot into the bark.
func (made *tree) wooden(bark *skin) {
	path, girth := finer(made.shoots[0].path, made.shoots[0].girth,
		trunkPieces)
	bark.draw(tube{path: path, sides: stoutSides,
		girth: func(step int, turn float64) float64 {
			return made.trunk(girth[step], path[step].Y, turn)
		}})
	for i, one := range made.shoots[1:] {
		foot := one.girth[0]
		bark.draw(tube{path: one.path, sides: sidesOf(foot),
			far: shootsApart * float64(i+1),
			girth: func(step int, _ float64) float64 {
				return one.girth[step] * (1 + collarWide*math.Exp(
					-float64(step)*woodStep/(2.2*foot)))
			}})
	}
}

// sewn gives all of the tree but its leaves its skins.
func (made *tree) sewn() *skins {
	all := &skins{}
	made.wooden(&all.bark)
	for _, one := range made.thorns {
		all.green.draw(tube{path: evenly(one.base,
			one.base.Add(one.way.Scale(one.long)), 5), sides: thornSides,
			girth: func(step int, _ float64) float64 {
				return .0009 * (1.06 - float64(step)/5)
			}})
	}
	made.fruiting(all)
	made.flowering(all)
	return all
}

// fruiting sews the fruit, their stalks and their buttons.
func (made *tree) fruiting(all *skins) {
	for number, one := range made.fruits {
		one.draw(&all.rind, number)
		one.button(&all.green)
		size := math.Sqrt(one.long / fullLength)
		all.green.draw(tube{path: one.stalk, sides: stalkSides,
			girth: func(step int, _ float64) float64 {
				return stalkThick * size * (1 + .5*math.Pow(
					float64(step)/stalkSteps, 3))
			}})
		all.fruitTones = append(all.fruitTones, fruitTone{long: one.long,
			ripe: one.ripe, seed: one.seed})
	}
}

// flowering sews the flowers and the buds.
func (made *tree) flowering(all *skins) {
	row, number := made.row.Flower, 0
	for _, one := range made.flowers {
		foot := one.base.Add(one.way.Scale(one.stalk))
		all.green.draw(tube{path: evenly(one.base, foot, 4), sides: 8,
			girth: func(step int, _ float64) float64 {
				return .0007 + .0011*math.Pow(float64(step)/4, 4)
			}})
		if one.open <= budShut {
			one.bud(&all.bud, row)
			continue
		}
		for which := range petals {
			one.petal(row, which, number).lay(&all.petal, &all.behind)
			number++
		}
		one.middle(&all.stamen, &all.anther, &all.green, row)
	}
}

// How the tree's surfaces shine; picked by eye.
const (
	leafGloss  = .85
	leafSatin  = .30
	underGloss = .12
	underSatin = .60
	rindGloss  = .70
	rindSatin  = .34
	woodGloss  = .16
	woodSatin  = .60
	greenGloss = .35
	greenSatin = .45
	waxIndex   = 1.45
)

// looked is one material: its name, how it shines and its paint.
func looked(name string, colour [3]float64, gloss, satin float64,
	paint texture.Texture) *thing.Material {
	return &thing.Material{Name: name, Colour: light(colour), Gloss: gloss,
		Satin: satin, Index: waxIndex, Texture: paint}
}

// clad is a skin and its material.
type clad struct {
	skin *skin
	look *thing.Material
}

// dressed is every skin with its material, in one order.
func (made *tree) dressed(all *skins) []clad {
	c, seed, long := made.row.Colours, made.from.seed, made.row.Flower.Petal
	rind := looked(LookRind, c.Rind, rindGloss, rindSatin,
		rindPaint{c, all.fruitTones})
	rind.Crinkle = &thing.Crinkle{Size: .0019, Slope: .10, Seed: 22}
	return []clad{
		{&all.bark, looked(LookBark, c.Bark, woodGloss, woodSatin,
			barkPaint{c, seed + 12, made.row.Trunk.Graft + underSoil})},
		{&all.rind, rind},
		{&all.green, looked(LookGreen, c.Twig, greenGloss, greenSatin, nil)},
		{&all.petal, looked(LookPetal, c.Petal, underGloss, underSatin,
			petalPaint{c, long, false})},
		{&all.behind, looked(LookBehind, c.Petal, underGloss, underSatin,
			petalPaint{c, long, true})},
		{&all.bud, looked(LookBud, c.PetalBack, greenGloss, greenSatin,
			budPaint{c})},
		{&all.stamen, looked(LookStamen, c.Petal, underGloss, underSatin,
			nil)},
		{&all.anther, looked(LookAnther, c.Anther, 0, 0, nil)},
	}
}

// Make is a tree of a row and a seed, standing with its soil at y nought. The
// same row and seed make the same tree.
func Make(row Profile, seed uint64) ([]thing.Thing, error) {
	made, err := grow(row, seed)
	if err != nil {
		return nil, err
	}
	var things []thing.Thing
	for _, one := range made.dressed(made.sewn()) {
		if len(one.skin.faces) == 0 {
			continue
		}
		solid, err := one.skin.mesh()
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", row.Kind, one.look.Name, err)
		}
		things = append(things, thing.Thing{Shape: solid, Material: one.look,
			Motion: thing.Still(maths.Local())})
	}
	leaves, err := made.foliage()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", row.Kind, err)
	}
	return append(things, leaves...), nil
}

// Bounds is a box that holds the tree of a row and a seed, said from where
// its wood, fruit, flowers and leaves are, without giving it a skin.
func Bounds(row Profile, seed uint64) (maths.Box, error) {
	made, err := grow(row, seed)
	if err != nil {
		return maths.Box{}, err
	}
	low := maths.V(math.Inf(1), math.Inf(1), math.Inf(1))
	high := low.Neg()
	hold := func(at maths.Vec, room float64) {
		low = maths.V(min(low.X, at.X-room), min(low.Y, at.Y-room),
			min(low.Z, at.Z-room))
		high = maths.V(max(high.X, at.X+room), max(high.Y, at.Y+room),
			max(high.Z, at.Z+room))
	}
	for _, one := range made.shoots {
		for i, at := range one.path {
			hold(at, one.girth[i]*(1+collarWide+rootFlare)+row.Trunk.Bulge)
		}
	}
	for _, one := range made.leaves {
		hold(one.base, one.long+row.Leaf.Stalk)
	}
	for _, one := range made.flowers {
		hold(one.base, one.stalk+2*row.Flower.Petal)
	}
	for _, one := range made.fruits {
		hold(one.middle(), one.long)
	}
	return maths.NewBox(low, high), nil
}
