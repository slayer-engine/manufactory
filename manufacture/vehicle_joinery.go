package manufacture

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The inside of a yacht: brass that is metal, wood that is under varnish,
// painted boards and leather.

// brassMetal is brass, 70 parts copper to 30 of zinc: n and k at 610, 550
// and 470 nm, from M. R. Querry, Optical constants, CRDC-CR-85034 (1985), as
// refractiveindex.info tabulates it.
func brassMetal() *thing.Metal {
	return &thing.Metal{N: [3]float64{.452, .527, .900},
		K: [3]float64{3.345, 2.765, 1.957}}
}

// joineryFinishes are the finishes of a yacht's cabins. The metal's numbers
// are measured; every colour, gloss and film here is picked by eye from
// photographs of J-class yachts below decks.
func joineryFinishes(into looks) {
	into[showcasePolishedBrass] = &thing.Material{Name: "polished brass",
		Colour: maths.RGB(.30, .19, .06), Metal: brassMetal(), Gloss: .95, Satin: .20,
		Crinkle: &thing.Crinkle{Size: .003, Slope: .025, Seed: 3}}
	// tarnish is a brown film: light goes through it down to the metal and
	// back, and blue is lost most
	into[showcaseAgedBrass] = &thing.Material{Name: "old brass",
		Colour: maths.RGB(.16, .095, .035), Metal: brassMetal(), Gloss: .82, Satin: .38,
		Film:    &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.16, .27, .48}},
		Crinkle: &thing.Crinkle{Size: .004, Slope: .09, Seed: 5}}
	into[showcaseVarnish] = &thing.Material{Name: "varnished mahogany",
		Colour: maths.RGB(.36, .115, .034), Gloss: 1, Index: 1.5, Satin: .16}
	into[showcaseBurr] = &thing.Material{Name: "burr walnut",
		Colour: maths.RGB(.36, .185, .072), Gloss: 1, Index: 1.5, Satin: .12}
	into[showcaseSole] = &thing.Material{Name: "varnished sole",
		Colour: maths.RGB(.50, .25, .090), Gloss: .8, Index: 1.5, Satin: .24}
	into[showcasePainted] = &thing.Material{Name: "painted boards",
		Colour: maths.RGB(.74, .67, .52), Gloss: .5, Index: 1.45, Satin: .5}
	into[showcaseLeather] = &thing.Material{Name: "oxblood leather",
		Colour: maths.RGB(.105, .036, .016), Gloss: .75, Index: 1.45, Satin: .42,
		Crinkle: &thing.Crinkle{Size: .0022, Slope: .14, Seed: 8}}
	// the smooth hide of an armchair: its grain is too fine to glitter
	into[showcaseHide] = &thing.Material{Name: "smooth hide",
		Colour: maths.RGB(.105, .036, .016), Gloss: .75, Index: 1.45, Satin: .40}
	// no gloss at all: a nap takes the light in, and shows where it was brushed
	into[showcaseAlcantara] = &thing.Material{Name: "burgundy alcantara",
		Colour: maths.RGB(.165, .016, .040)}
	into[showcaseThread] = &thing.Material{Name: threadName,
		Colour: maths.RGB(.62, .55, .42), Gloss: .35, Index: 1.45, Satin: .55}
	into[showcaseCopper] = &thing.Material{Name: "old copper",
		Colour: maths.RGB(.14, .055, .025), Metal: thing.Copper(), Gloss: .85, Satin: .40,
		Film:    &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.14, .22, .30}},
		Crinkle: &thing.Crinkle{Size: .02, Slope: .05, Seed: 6}}
	into[showcaseWater] = &thing.Material{Name: "still water", Colour: maths.RGB(.8, .95, 1),
		Gloss: 1, Index: 1.333, Through: .97, Crinkle: &thing.Crinkle{Size: .16, Slope: .035, Seed: 9}}
	into[showcaseLive] = &thing.Material{Name: "live ore", Colour: maths.RGB(.03, .03, .03)}
	into[showcasePaper] = &thing.Material{Name: "chart paper",
		Colour: maths.RGB(.70, .60, .41), Gloss: .05, Index: 1.4}
	into[showcaseLamp] = &thing.Material{Name: "lit opal glass",
		Colour: maths.RGB(.9, .85, .75), Glow: maths.RGB(3.2, 2.0, .95)}
	glassFinishes(into)
	// brass that hands have rubbed: no film left on it, and no bumps, only a
	// haze of scratches too fine to see
	into[showcaseWornBrass] = &thing.Material{Name: "brass worn by hands",
		Colour: maths.RGB(.32, .21, .07), Metal: brassMetal(), Gloss: .95, Satin: .30}
}

// glassFinishes are panes that take nothing from what is seen through them.
func glassFinishes(into looks) {
	// A screen that somebody must see out of at night, with a lit cabin behind
	// him. Its bloom, the film on a lens, is stood for by a share of the gloss: a
	// real one still gives back a quarter of what bare glass does, and this a
	// twentieth, for the view.
	into[showcaseScreenGlass] = &thing.Material{Name: "bloomed screen",
		Colour: maths.Grey(1), Gloss: .05, Index: 1.5, Through: 1, Pane: true, Rank: 2}
	// bare glass, as over a watch, which shows a small lamp in it
	into[showcaseWatchGlass] = &thing.Material{Name: "watch glass",
		Colour: maths.Grey(1), Gloss: 1, Index: 1.52, Through: 1, Pane: true, Rank: 3}
}

// burrDark is the figure in burr walnut, by eye.
var burrDark = maths.RGB(.050, .019, .008)

// timbered is whether a finish is wood, whose grain is each piece's own.
func (item vehiclePart) timbered() bool {
	return item.finish == showcaseVarnish || item.finish == showcaseSole ||
		item.finish == showcasePainted || item.finish == showcaseBurr
}

// A sole's boards and a ceiling's, in metres.
const (
	soleBoard, soleSeam       = .118, .0045
	ceilingBoard, ceilingSeam = .082, .0050
	// no tree gives a plank as wide as a wall: past planksMost a flat piece is
	// planks glued edge to edge, their joints a hair wide
	planksMost              = .55
	joinedBoard, joinedSeam = .23, .0011
)

// broad is whether a flat wooden piece is wider across its grain than a plank.
func (item vehiclePart) broad() bool {
	if item.spec.Shape != "box" && item.spec.Shape != "bulkhead" {
		return false
	}
	_, across := item.grain()
	return vehicleVec(item.spec.Size).Dot(across) > planksMost
}

// grained gives a wooden part's pieces their own grain. index tells one
// part's plank from another's.
func (item vehiclePart) grained(pieces []thing.Thing, index int) {
	along, across := item.grain()
	for i := range pieces {
		cut := *pieces[i].Material
		cut.Name = fmt.Sprintf("%s, plank %d.%d", cut.Name, index, i)
		if item.spec.Gloss != nil {
			cut.Gloss = min(max(*item.spec.Gloss, 0), 1)
		}
		wood := weathering.Timber{Base: cut.Colour, Along: along, Across: across,
			Seed: uint64(index*131+i) ^ item.spec.Seed<<20}
		if g := item.spec.Grain; g != nil {
			wood.Grain = maths.RGB(g[0], g[1], g[2])
		}
		switch item.finish {
		case showcaseSole:
			wood.Board, wood.Seam = soleBoard, soleSeam
		case showcaseVarnish:
			if item.broad() {
				wood.Board, wood.Seam = joinedBoard, joinedSeam
			}
		case showcasePainted:
			cut.Texture = weathering.Painted{Base: cut.Colour, Along: along, Across: across,
				Board: ceilingBoard, Seam: ceilingSeam, Seed: wood.Seed}
			pieces[i].Material = &cut
			continue
		case showcaseBurr:
			cut.Texture = weathering.Burr{Base: cut.Colour, Dark: burrDark, Seed: wood.Seed}
			pieces[i].Material = &cut
			continue
		}
		cut.Texture = wood
		pieces[i].Material = &cut
	}
}

// grain is the way of a part's length and of its width: a joiner cuts every
// piece with the grain along it.
func (item vehiclePart) grain() (along, across maths.Vec) {
	axes := [3]maths.Vec{maths.V(1, 0, 0), maths.V(0, 1, 0), maths.V(0, 0, 1)}
	size := item.spec.Size
	if item.spec.Shape == "limb" {
		return axes[0], axes[1]
	}
	if made := item.spec.Lining; made != nil {
		// boards run fore and aft up the sides, and across the ends
		switch made.Part {
		case "side":
			return axes[2], axes[1]
		case "deck":
			return axes[2], axes[0]
		}
		return axes[0], axes[1]
	}
	if item.spec.Shape != "box" && item.spec.Shape != "raised-panel" &&
		item.spec.Shape != "bulkhead" {
		return axes[2], axes[0]
	}
	first, second := 0, -1
	for side := range size {
		if size[side] > size[first] {
			first = side
		}
	}
	for side := range size {
		if side != first && (second < 0 || size[side] > size[second]) {
			second = side
		}
	}
	return axes[first], axes[second]
}

// The joints of a panelled wall, in metres.
const (
	stileWide   = .085
	railTall    = .095
	panelBevel  = .042
	panelReveal = .006 // the shadow between a panel and its frame
	panelsMost  = 24
)

// addPanelling adds a frame-and-panel wall: stiles and rails, and in each
// opening a raised panel, every piece its own plank. Size is the wall's
// width, height and depth, Count how many panels there are across. The wall
// faces plus z and stands on its middle.
func (row *vehicleProfile) addPanelling(spec vehiclePartSpec) error {
	wide, tall, deep := spec.Size[0], spec.Size[1], spec.Size[2]
	open := (wide - float64(spec.Count+1)*stileWide) / float64(max(1, spec.Count))
	if !vehicleDims(wide, tall, deep) || spec.Count < 1 || spec.Count > panelsMost ||
		open < 3*panelBevel || tall-2*railTall < 3*panelBevel {
		return fmt.Errorf("panelling requires size [width, height, depth] and a " +
			"count of panels across that leaves each wide enough to raise")
	}
	if spec.Mirror || spec.Repeat > 1 || spec.On != nil {
		return fmt.Errorf("write each panelled wall out: it is not mirrored or repeated")
	}
	parent, found := maths.Local(), true
	if spec.Mount != "" {
		if parent, found = row.mounts[spec.Mount]; !found {
			return fmt.Errorf("unknown mount %q", spec.Mount)
		}
	}
	// the pieces are placed from the wall, so it is a mount while they are
	bench := spec.Name + "/bench"
	row.mounts[bench] = spec.vehicleSocket.frame(1).Within(parent)
	defer delete(row.mounts, bench)
	row.moves[bench] = row.moves[spec.Mount].onward(spec.vehicleSocket.frame(1))
	defer delete(row.moves, bench)
	fit := func(name, shape string, x, y, z float64, size [3]float64) error {
		one := vehiclePartSpec{Name: spec.Name + "/" + name, Shape: shape,
			Finish: spec.Finish, Colour: spec.Colour, Seed: spec.Seed, Mount: bench,
			Size: size, vehicleSocket: vehicleSocket{At: [3]float64{x, y, z}}}
		return row.add(one)
	}
	clear := tall - 2*railTall
	for i := range spec.Count + 1 {
		x := -wide/2 + stileWide/2 + float64(i)*(open+stileWide)
		if err := fit(fmt.Sprintf("stile-%d", i+1), "box", x, 0, 0,
			[3]float64{stileWide, tall, deep}); err != nil {
			return err
		}
	}
	for i := range spec.Count {
		x := -wide/2 + stileWide + open/2 + float64(i)*(open+stileWide)
		for _, rail := range []struct {
			name string
			y    float64
		}{{"head", tall/2 - railTall/2}, {"foot", -tall/2 + railTall/2}} {
			if err := fit(fmt.Sprintf("%s-rail-%d", rail.name, i+1), "box", x, rail.y,
				-.001, [3]float64{open, railTall, deep}); err != nil {
				return err
			}
		}
		if err := fit(fmt.Sprintf("panel-%d", i+1), "raised-panel", x, 0, -deep/2,
			[3]float64{open + 2*panelReveal, clear + 2*panelReveal, deep * .9}); err != nil {
			return err
		}
	}
	return nil
}

// raisedPanel is a panel with a bevel worked round it: thin at its edges,
// where the frame holds it, and proud in the field. It faces plus z from the
// plane of its back.
func raisedPanel(size [3]float64) bentSkin {
	wide, tall, deep := size[0]/2, size[1]/2, size[2]
	ring := func(in, z float64) [4]maths.Vec {
		x, y := wide-in, tall-in
		return [4]maths.Vec{maths.V(-x, -y, z), maths.V(x, -y, z),
			maths.V(x, y, z), maths.V(-x, y, z)}
	}
	// the back, the edge, a bead, a cove, the bevel, a quirk and the field
	rings := [][4]maths.Vec{ring(0, 0), ring(0, deep*.30), ring(.010, deep*.30),
		ring(.013, deep*.38), ring(.017, deep*.30), ring(panelBevel, deep*.74),
		ring(panelBevel+.0015, deep*.90), ring(panelBevel+.004, deep)}
	var made shell
	for k := range len(rings) - 1 {
		for i := range 4 {
			next := (i + 1) % 4
			made.flat(rings[k][i], rings[k][next], rings[k+1][next], rings[k+1][i])
		}
	}
	back, field := rings[0], rings[len(rings)-1]
	made.flat(back[3], back[2], back[1], back[0])
	made.flat(field[0], field[1], field[2], field[3])
	return made.form()
}
