package briar

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The names of the pipe's materials.
const (
	LookBriar   = "polished briar"
	LookGold    = "chased gold"
	LookTarnish = "tarnish in the chasing"
	LookStem    = "black vulcanite"
	LookCake    = "carbon cake"
	LookTobacco = "cut tobacco"
	LookAsh     = "pipe ash"
)

// The finish of the materials; picked by eye.
const (
	briarGloss = .55
	briarSatin = .18
	goldSatin  = .24
	stemIndex  = 1.66
	stemSatin  = .16
)

// looks is the materials of one pipe.
type looks struct {
	wood, gold, tarnish, stem, cake, leaf, ash *thing.Material
}

// dressed is the materials for a spec and a seed, with the button's middle
// given so the grain is laid in the bowl's frame.
func dressed(spec Spec, seed uint64, button maths.Vec) looks {
	rubbed := maths.RGB(.030, .017, .009)
	return looks{
		wood: &thing.Material{Name: LookBriar, Colour: briarRed,
			Gloss: briarGloss, Satin: briarSatin,
			Texture: Grain{Seed: seed, Origin: button, Tall: spec.BowlHeight}},
		gold: &thing.Material{Name: LookGold, Metal: thing.Gold(),
			Colour: maths.RGB(.74, .52, .26), Gloss: 1, Satin: goldSatin},
		tarnish: &thing.Material{Name: LookTarnish,
			Colour: maths.RGB(.130, .082, .032), Gloss: .15, Satin: .5},
		stem: &thing.Material{Name: LookStem, Index: stemIndex,
			Colour: mix(maths.RGB(.005, .005, .005), rubbed, spec.Wear*.3),
			Gloss:  1, Satin: stemSatin},
		cake: &thing.Material{Name: LookCake,
			Colour: maths.RGB(.008, .007, .006)},
		leaf: shredded(LookTobacco, seed+2, leafDark, leafPale),
		ash:  shredded(LookAsh, seed+3, ashDark, ashPale),
	}
}

// shredded is a matte look of shreds in two colours.
func shredded(name string, seed uint64,
	dark, pale maths.Light) *thing.Material {
	var paint texture.Texture = Shreds{Seed: seed, Dark: dark, Pale: pale}
	return &thing.Material{Name: name, Colour: mix(dark, pale, .5),
		Texture: paint}
}

// skinned is a mesh in a look, standing where the pipe stands.
func skinned(mesh *shape.Mesh, look *thing.Material) thing.Thing {
	return thing.Thing{Shape: mesh, Material: look,
		Motion: thing.Still(maths.Local())}
}

// Make is the pipe: the wood, the two bands, the stem, and the chamber with
// what is left in it. The same spec and seed make the same pipe.
func Make(spec Spec, seed uint64) ([]thing.Thing, error) {
	if err := spec.Check(); err != nil {
		return nil, err
	}
	at := lay(spec)
	look := dressed(spec, seed, at.button)
	wood, err := at.skin()
	if err != nil {
		return nil, err
	}
	things := []thing.Thing{skinned(wood, look.wood)}
	things, err = at.gild(things, look, seed)
	if err != nil {
		return nil, err
	}
	return at.fitted(things, look, seed)
}

// gild adds the two gold bands, each split into bright and tarnished.
func (at layout) gild(things []thing.Thing, look looks,
	seed uint64) ([]thing.Thing, error) {
	top, shares := rim(at.spec, seed).turned()
	top = top.moved(func(p maths.Vec) maths.Vec { return p.Sub(at.button) })
	neck, necks := collar(at.spec, seed).turned()
	for _, gold := range []struct {
		skin   sheet
		shares []float64
	}{{top, shares}, {at.seated(neck), necks}} {
		bright, dull, err := gold.skin.split(tarnished(gold.shares))
		if err != nil {
			return nil, err
		}
		things = append(things, skinned(bright, look.gold),
			skinned(dull, look.tarnish))
	}
	return things, nil
}

// fitted adds the stem, the cake and, unless the pipe is smoked out, the
// tobacco and its ash.
func (at layout) fitted(things []thing.Thing, look looks,
	seed uint64) ([]thing.Thing, error) {
	stem, err := at.mouthpiece().closed()
	if err != nil {
		return nil, err
	}
	home := func(p maths.Vec) maths.Vec { return p.Sub(at.button) }
	lining, err := cake(at.spec).moved(home).closed()
	if err != nil {
		return nil, err
	}
	things = append(things, skinned(stem, look.stem),
		skinned(lining, look.cake))
	if at.spec.Fill == 0 {
		return things, nil
	}
	inside := pack(at.spec, seed)
	leaf, ash, err := inside.moved(home).split(
		ashen(at.spec, inside.points, seed))
	if err != nil {
		return nil, err
	}
	return append(things, skinned(leaf, look.leaf),
		skinned(ash, look.ash)), nil
}
