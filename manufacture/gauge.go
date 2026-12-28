package manufacture

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/slayer-engine/manufactory/cluster"
	valued "github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The sizes an instrument is laid out by, in millimetres. Each was
// picked by the cluster work, 2026-12-15, to look like a panel gauge
// of the middle of the last century, and none is measured.
const (
	// gaugePlate is how thick a face plate, a card, a tape and
	// a readout's plate are.
	gaugePlate = 0.5
	// gaugeLeaf is how thick a falling flap is.
	gaugeLeaf = 0.2
	// gaugeHand is how thick a needle is, front to back.
	gaugeHand = 0.8
	// gaugeStep is how far apart, front to back, the undersides
	// of one needle and the next are.
	gaugeStep = 1.3
	// gaugeFirstHand is how far in front of the face plate's back
	// the underside of the first needle is.
	gaugeFirstHand = 2.0
	// gaugeTaper is a needle's width at its tip, as a share of
	// its width at the pivot.
	gaugeTaper = 0.25
	// gaugeHub is a needle's hub's radius, as a multiple of the
	// needle's width.
	gaugeHub = 1.5
	// gaugeClear is the space between the highest part and the
	// underside of the glass.
	gaugeClear = 2.0
	// gaugeGlass is how thick the glass is.
	gaugeGlass = 2.0
	// gaugeCapital is how tall a drum's or a flap's character
	// is, as a share of the height of its window.
	gaugeCapital = 0.7
	// gaugeGloss is how glossy a painted part is.
	gaugeGloss = 0.25
	// gaugeSeat is the space between the back of the face plate and
	// the nearest of a part sunk behind it, and between the deepest
	// such part and the floor of the well. Picked by the cockpit
	// work, 2026-12-15.
	gaugeSeat = 0.2
	// gaugeWall is how thick the wall of a well is. Picked by the
	// cockpit work, 2026-12-15.
	gaugeWall = 1.0
	// gaugeFloor is the least depth a case keeps behind its well.
	// Picked by the cockpit work, 2026-12-15.
	gaugeFloor = 1.0
)

// gaugeMetre is how many metres a millimetre is. It is defined.
const gaugeMetre = 0.001

// The numbers the layout is worked by.
const (
	// gaugeHalf is one half, as in half a thickness. Defined.
	gaugeHalf = 0.5
	// gaugeQuarter is one quarter, as in a quarter of a cell's
	// height. Defined.
	gaugeQuarter = 0.25
	// gaugeSides is how many sides a rim has: one on each side of
	// a face. Defined.
	gaugeSides = 2
	// gaugeBallPoints is how many points a ball's profile has, from
	// its bottom pole to its top. Picked by the cluster work,
	// 2026-12-15: an odd number, so that one point is on the equator,
	// and at about eleven degrees apart they cut a smooth ball.
	gaugeBallPoints = 17
)

// The finishes and names the layout gives its solids. Each finish is
// one a mechanism solid knows; each name is the word the layout's
// comment calls the solid by.
const (
	gaugePaint     = "dark"        // the finish of a painted solid
	gaugeFloat     = "float-glass" // the finish of the glass
	gaugeNameCase  = "case"
	gaugeNameFace  = "face"
	gaugeNameWell  = "well"
	gaugeNameBezel = "bezel"
	gaugeNameGlass = "glass"
	gaugeNameUpper = "upper"
	gaugeNameLower = "lower"
	gaugeNameLeaf  = "leaf"
	gaugeNameHand  = "hand"
	gaugeNameTail  = "tail"
	gaugeNameHub   = "hub"
)

// The ways a laid-out solid may be printed.
const (
	printNone   = iota // one colour all over
	printFlat          // flat artwork on its front, as a face has
	printDrum          // characters round it, as a counter's drum has
	printBall          // a horizon's sky, ground and line
	printUpper         // a flap cell's fixed upper half
	printLower         // a flap cell's fixed lower half
	printLeaf          // a flap cell's falling leaf, front and back
	printPanel         // a readout's panel
	printTube          // a readout's tube
	printChart         // a chart's strip, run behind its window
	printGlass         // nothing: the part is glass
	printsCount        // how many ways there are
)

// gaugeSolid is one solid of an instrument as it is laid out,
// before any mesh or material is made. Path is its name in the
// assembly. Solid is its shape, in metres, with its finish left for
// whoever makes it. Frames place it, outermost first, in the
// instrument's space, and carry its joint when it moves. Role is the
// colour role of its ground, and Print which way it is printed.
//
// Source names what a print draws from: a card's name, a readout's,
// a counter's or a board's, with Place the drum's or the cell's place
// in its row. Origin is where the solid's own origin is on the
// instrument's plane, in millimetres, as its frames put it at rest.
type gaugeSolid struct {
	path   string
	solid  mechanismSolid
	frames []mechanismFrame
	role   string
	print  int
	source string
	place  int
	origin artwork.Point
}

// InstrumentKind is an instrument made as a gadget assembly, and the
// box it fills through all its motion. The kind is a gadget assembly
// like one read from a profile: GadgetAssemblyProvider opens it, its
// parts are named by their paths and posed by time, and it stages
// wherever a gadget does.
//
// The assembly's space is the instrument's: x to the right and y up,
// seen from in front, z toward whoever reads it, in metres. The
// origin is the middle of the case, at the back of the face plate.
//
// It is an error when the instrument does not validate, when its
// name is not a gadget's name, lower case letters, digits and
// hyphens, starting with a letter, when a signal or an attitude it
// reads is not bound, or when a part cannot be laid out as
// gaugeLayout says. Lettering is set by package typography.
func InstrumentKind(made cluster.Instrument,
	bound cluster.Bound) (Kind, maths.Box, error) {
	if !mechanismName.MatchString(made.Name) {
		return Kind{}, maths.Box{}, fmt.Errorf(
			"%w: name %q is not a gadget's name",
			cluster.ErrCluster, made.Name)
	}
	view, err := gaugeView(made, bound, typeOutliner{})
	if err != nil {
		return Kind{}, maths.Box{}, err
	}
	return kind{name: view.name, how: view}, view.bounds, nil
}

// gaugeView is an instrument as a mechanism's view: its solids
// laid out by gaugeLayout, each as a part wearing the material
// gaugeWorn gives it, with the box they sweep. It is what
// InstrumentKind makes its kind from, with the outliner given, so a
// test may give a plain one.
func gaugeView(made cluster.Instrument, bound cluster.Bound,
	by artwork.Outliner) (mechanismView, error) {
	movers, err := made.Joints(bound)
	if err != nil {
		return mechanismView{}, err
	}
	solids, err := gaugeLayout(made, movers, 0)
	if err != nil {
		return mechanismView{}, err
	}
	mount := thing.Still(maths.Local())
	view := mechanismView{name: made.Name, notes: made.Title,
		mounts: map[string]thing.Motion{"mount": mount}}
	shared := map[string]*thing.Material{}
	for place, solid := range solids {
		part := mechanismPart{path: solid.path, solid: solid.solid,
			frames:   solid.frames,
			motion:   mechanismMotion(solid.frames),
			animated: slices.ContainsFunc(solid.frames, gaugeMoves)}
		if solid.print != printGlass {
			part.worn, err = gaugeWorn(made, solid, movers, by,
				shared)
			if err != nil {
				return mechanismView{}, fmt.Errorf("%s: %w",
					solid.path, err)
			}
		}
		if place == 0 {
			view.bounds = part.swept()
		} else {
			view.bounds = enclosing(view.bounds, part.swept())
		}
		view.parts = append(view.parts, part)
	}
	return view, nil
}

// gaugeMoves is whether a frame carries a joint.
func gaugeMoves(frame mechanismFrame) bool { return frame.joint != nil }

// gaugeLayout is the solids of an instrument, in the order
// below, with level counting how deep an inset it is, nought for an
// instrument set in nothing. Lengths below are millimetres, and z is
// measured from the back of the instrument's own face plate. A
// solid's sizes and its frames' places are in metres.
//
// Movers are the instrument's joints, by part name, as its Joints
// gives them.
//
// "case", when level is nought: a round case is a cylinder of the
// case's radius, and a square one a box of its width and height. It
// is as deep as the case's depth less the well's, with its front at
// the well's depth behind z nought. Its role is the bezel role when
// the scheme has one, and otherwise the face role.
//
// The well is the room behind the face plate that sunk parts sit in.
// Its depth is how far behind z nought the deepest solid of all those
// below reaches at rest, insets' solids included, plus one seat. It
// is nought when no solid reaches behind z nought, and then the case
// is as it always was and there is no "well".
//
// A well that leaves the case less than one floor deep is an error
// that names the instrument, the depth the well needs and the depth
// the case has.
//
// A solid that reaches behind z nought has to stay inside the well:
// at rest, no part of it may lie further from the case's middle than
// the case's outline less one wall, measured by its box for a square
// case and by its box's furthest corner for a round one. One that
// does not is an error that names the instrument and the solid, and
// says how far it reaches and how far it may.
//
// "well", when level is nought and the well has depth, straight after
// the case and in its role: for a round case a ring of the case's
// radius, its bore one wall less, from the well's depth behind z
// nought up to z nought. For a square one it is four boxes one wall
// thick, under PartID of "well" and "top", "bottom", "left" and
// "right", laid out as the bezel's four are.
//
// "face": a cylinder of the radius less the bezel, or a box of the
// width and the height each less two bezels, one plate thick, with
// its back at z nought, in the face role, printed flat. When the
// instrument has openings, as its Openings gives them, it is a
// pierced plate of the same edge and thickness instead, with one
// hole for each opening, in their order, each of the opening's size.
//
// Each readout, by its name: a box as wide and tall as it is, one
// plate thick, at its place with its front one seat behind z nought,
// in the face role, printed as a panel or a tube. It is seen through
// its opening.
//
// Each chart, by its name: a box as wide and tall as its window, one
// plate thick, at its place with its front one seat behind z nought,
// in its ground role, seen through its opening. The plate does not
// move: its print does. The print is the piece of the strip the
// window shows at the time asked, the strip's Run of its signal's
// value then being at the bottom of the plate.
//
// A chart with a Glow shines as well: its shine is that same moving
// print, ground and ink alike, times the Glow, whatever the
// instrument's own Lighting is. Charts are laid out after the
// readouts and before the cards.
//
// The print reads the signal's value from the chart's mover, found among
// the movers under the chart's name, whose pose is the strip's Run in
// metres up y. The mover is on no frame of the plate. The print draws,
// over the ground, the grid, the lines, the marks and the words, each
// over the one before.
//
// Each card, by its name: a cylinder of its radius, one plate thick,
// at its place with its back at one plate, in the face role, printed
// flat, on its turn.
//
// Each horizon, by its name: a turned solid that is a ball of its
// radius, at its place, on its joint, printed as a ball. Its cap
// stands through its opening: its middle is behind z nought by its
// radius and one seat, less what its Proud gives. So the ball clears
// the rim of its opening by a seat, and the highest it reaches is
// its Proud less a seat in front of z nought.
//
// Each drum of each counter, by PartID of the counter's name and the
// drum's place: a cylinder with its axis along x, by an inner frame
// that turns it a quarter turn about y, right-handed, as long as the
// window is wide, of a radius that puts one character's height round
// it for each face, so the faces times the height over two pi.
//
// Drum p of n stands n less one over two, less p, windows to the
// right of the counter's place, with its axis one seat and its radius
// behind z nought, so that all of it is behind the plate and it is
// seen through the counter's opening. A drum whose radius is less
// than half the window's height would show its ends, and is an error.
//
// Its role is the counter's ground, it is printed as a drum, and it
// is on its roll.
//
// Each cell of each board has three solids, under PartID of the
// board's name and the cell's place. Two are "upper" and "lower", each
// a box as wide as a cell and half as tall, one plate thick, with its
// back at one plate, above and below the cell's middle.
//
// The third is "leaf", a box as wide and half as tall, one leaf thick,
// hinged along the cell's middle line with its back two plates in front
// of z nought, standing up from the hinge as made, on its flap. Cell c
// of n stands c less n less one over two, cells and gaps to the right of
// the board's place. All three are in the board's ground and printed as
// their names say.
//
// Each tape, by its name: a box of its width and height, one plate
// thick, at its place with its back two plates in front of z nought,
// in its role, on its slide.
//
// Each needle, three solids under PartID of its name, all on its
// turn about its pivot, in its role: "hand", a blade as wide as the
// needle at the pivot, tapering to the tip, as long as its length
// and one hand thick, pointing along y; "tail", when it has one, a
// box as wide, as long as the tail and one hand thick, running back
// from the pivot; and "hub", a cylinder one hand thick.
//
// The underside of needle i, counted from nought, is the first hand's
// height plus i steps in front of z nought. When a horizon's cap
// reaches higher than the first hand's height less a seat, every
// needle is raised by the difference, so the lowest needle clears
// the highest cap by a seat. An inset's needles clear its own caps.
//
// Each inset's own layout, at the next level, under PartID of the
// inset's name, moved to the inset's place and sunk into its opening.
// It is moved back until the highest of its own solids at rest, its
// bezel included, is level with the front of this instrument's face
// plate: one plate, less how far in front of its own z nought that
// highest solid reaches. An inset of a face alone is so set flush.
//
// Its movers are the outer instrument's, found under the same PartID
// and handed on with that name taken off.
//
// "bezel", when the case has one: for a round case a ring from the
// case's radius in by the bezel; for a square one four boxes, under
// PartID of "bezel" and "top", "bottom", "left" and "right", the top
// and bottom as wide as the case. It runs from z nought to the top
// of the glass, which is the highest any solid above reaches at
// rest, plus the clearance and the glass's thickness.
//
// An inset's bezel counts its own solids alone and adds the clearance and no
// glass. It is in the bezel role.
//
// "glass", when level is nought and the instrument has glass: a
// cylinder or a box the size of the face, one glass thick, its
// underside the clearance above the highest solid, printed as glass.
func gaugeLayout(made cluster.Instrument,
	movers map[string]cluster.Mover, level int) ([]gaugeSolid, error) {
	build := gaugeBuilder{made: made, movers: movers, level: level}
	build.readouts()
	build.charts()
	build.cards()
	build.horizons()
	build.drums()
	build.cells()
	build.tapes()
	build.needles()
	build.insets()
	build.framing()
	highest := build.highest()
	build.bezel(highest)
	build.glass(highest)
	return build.solids, build.err
}

// gaugeBuilder is a layout under way: the instrument, its movers and
// its depth as an inset, the solids laid out so far and the first
// fault found. Its steps keep to the order gaugeLayout's comment gives,
// except that framing lays out the case, the well and the face once the
// rest are laid out, for the well's depth is known only then, and puts
// them in front of the rest.
type gaugeBuilder struct {
	made   cluster.Instrument
	movers map[string]cluster.Mover
	level  int
	solids []gaugeSolid
	err    error
}

// fail keeps the first fault found, and ignores any after it.
func (build *gaugeBuilder) fail(err error) {
	if build.err == nil {
		build.err = err
	}
}

// add puts a solid in the layout, with its origin worked out from its
// frames. A solid that does not validate is a fault, told with its path.
func (build *gaugeBuilder) add(part gaugeSolid) {
	part.origin = gaugeOrigin(part.frames)
	if err := part.solid.validate(); err != nil {
		build.fail(fmt.Errorf("%w: the solid %q cannot be made: %w",
			cluster.ErrCluster, part.path, err))
	}
	build.solids = append(build.solids, part)
}

// mover is the joint a moving part is on, by the part's name. A part
// with none is a fault, and gets none.
func (build *gaugeBuilder) mover(id string) cluster.Mover {
	mover, found := build.movers[id]
	if !found {
		build.fail(fmt.Errorf("%w: the part %q has no joint among the "+
			"movers", cluster.ErrCluster, id))
	}
	return mover
}

// gaugeOrigin is where the frames, outermost first, put a solid's own
// origin on the instrument's plane, in millimetres.
func gaugeOrigin(frames []mechanismFrame) artwork.Point {
	at := maths.Vec{}
	for i := len(frames) - 1; i >= 0; i-- {
		at = frames[i].trans.Out(at)
	}
	return artwork.Point{X: at.X / gaugeMetre, Y: at.Y / gaugeMetre}
}

// gaugeAt is a frame that puts a solid at a place, in millimetres.
func gaugeAt(x, y, z float64) mechanismFrame {
	return mechanismFrame{trans: maths.NewSubspace(
		maths.V(x*gaugeMetre, y*gaugeMetre, z*gaugeMetre),
		maths.Identity, 1)}
}

// gaugeOn is a frame that puts a solid at a place, in millimetres, and
// carries the joint it moves by.
func gaugeOn(x, y, z float64, mover cluster.Mover) mechanismFrame {
	frame := gaugeAt(x, y, z)
	frame.joint = mover
	return frame
}

// gaugeBox is a painted box of the width, height and thickness given in
// millimetres, as a solid in metres.
func gaugeBox(wide, tall, thick float64) mechanismSolid {
	return mechanismSolid{Kind: "box", Finish: gaugePaint,
		Size: [3]float64{wide * gaugeMetre, tall * gaugeMetre,
			thick * gaugeMetre}}
}

// gaugeDisc is a painted cylinder of the radius and thickness given in
// millimetres, as a solid in metres.
func gaugeDisc(radius, thick float64) mechanismSolid {
	return mechanismSolid{Kind: "cylinder", Finish: gaugePaint,
		Radius: radius * gaugeMetre, Length: thick * gaugeMetre}
}

// gaugeOutline is the solid that fills a case less a rim all round and
// is as thick as asked: a cylinder for a round case, a box for a square
// one. Sizes are in millimetres.
func gaugeOutline(shell cluster.Case, rim, thick float64) mechanismSolid {
	if shell.Radius > 0 {
		return gaugeDisc(shell.Radius-rim, thick)
	}
	return gaugeBox(shell.Width-rim*gaugeSides,
		shell.Height-rim*gaugeSides, thick)
}

// gaugeMiddle is how far forward the middle of a plate is, in
// millimetres, when its back is as far forward as given.
func gaugeMiddle(back, thick float64) float64 {
	return back + thick*gaugeHalf
}

// gaugeFlat is how far forward the middle of a plate is whose back is at
// the given number of plates, in millimetres.
func gaugeFlat(plates float64) float64 {
	return gaugeMiddle(plates*gaugePlate, gaugePlate)
}

// framing lays out the case, the well and the face plate, and puts them
// in front of the solids laid out so far. The well is as deep as the
// deepest of those solids reaches behind z nought, plus a seat, and is
// nought when none does. A solid that reaches behind z nought and
// beyond the case's wall is a fault, found by confine.
func (build *gaugeBuilder) framing() {
	rest := build.solids
	build.solids = nil
	well := 0.0
	for _, part := range rest {
		well = max(well, gaugeBottom(part))
	}
	if well > 0 {
		well += gaugeSeat
	}
	build.casing(well)
	build.confine(rest)
	build.welling(well)
	build.facing()
	build.solids = slices.Concat(build.solids, rest)
}

// casing lays out the case, of an instrument set in nothing, as deep as
// the case's depth less the well's, with its front at the well's floor.
// A case left less than a floor deep is a fault.
func (build *gaugeBuilder) casing(well float64) {
	if build.level > 0 {
		return
	}
	shell := build.made.Case
	deep := shell.Depth - well
	if well > 0 && deep < gaugeFloor {
		build.fail(fmt.Errorf("%w: the instrument %q needs a well "+
			"%v mm deep, and its case is %v mm deep, which leaves "+
			"less than %v mm behind it", cluster.ErrCluster,
			build.made.Name, well, shell.Depth, gaugeFloor))
		return
	}
	back := gaugeAt(0, 0, -(well + deep*gaugeHalf))
	build.add(gaugeSolid{path: gaugeNameCase, role: build.caseRole(),
		solid:  gaugeOutline(shell, 0, deep),
		frames: []mechanismFrame{back}})
}

// confine refuses the first of the solids that reaches behind z nought
// and further from the case's middle than the well's wall lets it, in an
// instrument set in nothing. An inset's solids are counted in the outer
// case, for they are among the solids given.
func (build *gaugeBuilder) confine(solids []gaugeSolid) {
	if build.level > 0 {
		return
	}
	for _, part := range solids {
		if !(gaugeBottom(part) > 0) {
			continue
		}
		reach, may := gaugeReach(build.made.Case, gaugeResting(part))
		if reach > may {
			build.fail(fmt.Errorf(gaugeOutside, cluster.ErrCluster,
				part.path, build.made.Name, reach, may))
			return
		}
	}
}

// gaugeOutside is the sentence a solid too far from the case's middle
// is refused with: the package's sentinel, the solid, the instrument,
// and how far it reaches and may reach, in millimetres.
const gaugeOutside = "%w: the solid %q of the instrument %q reaches " +
	"%.2f mm from the middle of the case, and may reach %.2f mm, one " +
	"wall in from its outline"

// gaugeReach is how far a box reaches from the middle of a case, and
// how far it may, both in millimetres. For a round case that is the
// distance of the box's furthest corner against the radius less a wall.
// For a square one it is the box's reach along the side it is furthest
// over, against half that side less a wall: the side it overshoots most,
// or the width's when both fit.
func gaugeReach(shell cluster.Case, box maths.Box) (reach, may float64) {
	across := gaugeFar(box.Min.X, box.Max.X)
	up := gaugeFar(box.Min.Y, box.Max.Y)
	if shell.Radius > 0 {
		return math.Hypot(across, up), shell.Radius - gaugeWall
	}
	wide := shell.Width*gaugeHalf - gaugeWall
	tall := shell.Height*gaugeHalf - gaugeWall
	if across-wide >= up-tall {
		return across, wide
	}
	return up, tall
}

// gaugeFar is how far from nought the further end of a span reaches, in
// millimetres, when its ends are given in metres.
func gaugeFar(low, high float64) float64 {
	return max(math.Abs(low), math.Abs(high)) / gaugeMetre
}

// caseRole is the role of the case and the well: the bezel role when
// the scheme has one, and otherwise the face role.
func (build *gaugeBuilder) caseRole() string {
	if _, has := build.made.Scheme.Has(cluster.RoleBezel); has {
		return cluster.RoleBezel
	}
	return cluster.RoleFace
}

// welling lays out the well, of an instrument set in nothing that has
// one, as a ring or four boxes one wall thick, from the well's floor up
// to z nought.
func (build *gaugeBuilder) welling(well float64) {
	if build.level > 0 || !(well > 0) {
		return
	}
	build.rim(gaugeNameWell, build.caseRole(), gaugeWall, well, -well)
}

// facing lays out the face plate, with its back at z nought. It is a
// pierced plate with a hole for each opening when there are any.
func (build *gaugeBuilder) facing() {
	shell := build.made.Case
	plate := gaugeAt(0, 0, gaugeFlat(0))
	solid := gaugeOutline(shell, shell.Bezel, gaugePlate)
	if holes := build.made.Openings(); len(holes) > 0 {
		solid.Kind = mechanismPierced
		for _, hole := range holes {
			solid.Holes = append(solid.Holes, gaugeHole(hole))
		}
	}
	build.add(gaugeSolid{path: gaugeNameFace, role: cluster.RoleFace,
		solid: solid, print: printFlat,
		frames: []mechanismFrame{plate}})
}

// gaugeHole is an opening as a hole in a pierced plate, in metres.
func gaugeHole(hole cluster.Opening) mechanismHole {
	cut := mechanismHole{At: [2]float64{hole.At.X * gaugeMetre,
		hole.At.Y * gaugeMetre}}
	if hole.Radius > 0 {
		cut.Radius = hole.Radius * gaugeMetre
	} else {
		cut.Size = [2]float64{hole.Wide * gaugeMetre,
			hole.Tall * gaugeMetre}
	}
	return cut
}

// charts lays out each chart as a plate with its front a seat behind z
// nought, in its ground role, on no frame that moves: its print moves.
func (build *gaugeBuilder) charts() {
	for _, chart := range build.made.Charts {
		plate := gaugeAt(chart.At.X, chart.At.Y,
			gaugeMiddle(-gaugeSeat-gaugePlate, gaugePlate))
		build.add(gaugeSolid{path: chart.ID,
			role:  printRole(chart.Ground, cluster.RoleFace),
			solid: gaugeBox(chart.Wide, chart.Tall, gaugePlate),
			print: printChart, source: chart.ID,
			frames: []mechanismFrame{plate}})
	}
}

// readouts lays out each readout as a plate, a panel or a tube, with
// its front a seat behind z nought.
func (build *gaugeBuilder) readouts() {
	for _, readout := range build.made.Readouts {
		print := printPanel
		if readout.Tube != nil {
			print = printTube
		}
		plate := gaugeAt(readout.At.X, readout.At.Y,
			gaugeMiddle(-gaugeSeat-gaugePlate, gaugePlate))
		build.add(gaugeSolid{path: readout.ID, role: cluster.RoleFace,
			solid: gaugeBox(readout.Wide, readout.Tall, gaugePlate),
			print: print, source: readout.ID,
			frames: []mechanismFrame{plate}})
	}
}

// cards lays out each card as a disc on its turn.
func (build *gaugeBuilder) cards() {
	for _, card := range build.made.Cards {
		turn := gaugeOn(card.At.X, card.At.Y, gaugeFlat(1),
			build.mover(card.ID))
		build.add(gaugeSolid{path: card.ID, role: cluster.RoleFace,
			solid: gaugeDisc(card.Radius, gaugePlate),
			print: printFlat, source: card.ID,
			frames: []mechanismFrame{turn}})
	}
}

// horizons lays out each horizon as a ball on its joint, its cap
// standing through its opening: its middle a seat and its radius
// behind z nought, less how far its cap stands proud.
func (build *gaugeBuilder) horizons() {
	for _, horizon := range build.made.Horizons {
		ball := gaugeOn(horizon.At.X, horizon.At.Y,
			-gaugeSeat-horizon.Radius+horizon.Proud(),
			build.mover(horizon.ID))
		build.add(gaugeSolid{path: horizon.ID,
			role:  printRole(horizon.Ground, cluster.RoleGround),
			solid: gaugeBall(horizon.Radius), print: printBall,
			source: horizon.ID, frames: []mechanismFrame{ball}})
	}
}

// gaugeBall is a painted ball of the radius given in millimetres: a
// turned solid whose profile is a half circle of radius and height,
// from its bottom pole to its top.
func gaugeBall(radius float64) mechanismSolid {
	profile := make([][2]float64, gaugeBallPoints)
	for i := range profile {
		share := float64(i)/(gaugeBallPoints-1) - gaugeHalf
		sin, cos := math.Sincos(math.Pi * share)
		profile[i] = [2]float64{radius * gaugeMetre * cos,
			radius * gaugeMetre * sin}
	}
	// A pole is on the axis, whatever the rounding of the cosine says.
	profile[0][0], profile[len(profile)-1][0] = 0, 0
	return mechanismSolid{Kind: "turned", Finish: gaugePaint,
		Profile: profile}
}

// drums lays out each drum of each counter, wholly behind the plate: its
// axis a seat and its radius behind z nought. A counter is refused when
// its drums are too small for a chord as long as its window is tall.
func (build *gaugeBuilder) drums() {
	quarter := mechanismFrame{trans: maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.YAxis, math.Pi*gaugeHalf), 1)}
	for _, counter := range build.made.Counters {
		faces := counter.Faces
		if faces == 0 {
			faces = printTenFaces
		}
		radius := float64(faces) * counter.Tall / printTurn
		chord := counter.Tall * gaugeHalf
		if radius < chord {
			build.fail(fmt.Errorf("%w: counter %q has drums of %d "+
				"faces, too few for a chord as long as the "+
				"window is tall", cluster.ErrCluster,
				counter.ID, faces))
			continue
		}
		depth := -gaugeSeat - radius
		for place := range counter.Drums {
			id := cluster.PartID(counter.ID, strconv.Itoa(place))
			right := float64(counter.Drums-1)*gaugeHalf -
				float64(place)
			x := counter.At.X + right*counter.Wide
			roll := gaugeOn(x, counter.At.Y, depth, build.mover(id))
			build.add(gaugeSolid{path: id,
				role: printRole(counter.Ground,
					cluster.RoleFace),
				solid: gaugeDisc(radius, counter.Wide),
				print: printDrum, source: counter.ID,
				place:  place,
				frames: []mechanismFrame{roll, quarter}})
		}
	}
}

// cells lays out the three solids of each cell of each board.
func (build *gaugeBuilder) cells() {
	for _, board := range build.made.Boards {
		cells := float64(len(board.Signals))
		shape := gaugeSolid{source: board.ID,
			role: printRole(board.Ground, cluster.RoleFace)}
		for place := range board.Signals {
			id := cluster.PartID(board.ID, strconv.Itoa(place))
			shape.place = place
			across := float64(place) - (cells-1)*gaugeHalf
			x := board.At.X + across*(board.Wide+board.Gap)
			build.halves(shape, id, board, x)
			hinge := gaugeOn(x, board.At.Y,
				gaugeMiddle(gaugePlate+gaugePlate, gaugeLeaf),
				build.mover(id))
			up := gaugeAt(0, board.Tall*gaugeQuarter, 0)
			shape.path = cluster.PartID(id, gaugeNameLeaf)
			shape.print = printLeaf
			shape.solid = gaugeBox(board.Wide, board.Tall*gaugeHalf,
				gaugeLeaf)
			shape.frames = []mechanismFrame{hinge, up}
			build.add(shape)
		}
	}
}

// halves lays out the fixed upper and lower halves of one cell of a
// board, as the shape given, whose cell is named id and stands at x.
func (build *gaugeBuilder) halves(shape gaugeSolid, id string,
	board cluster.Board, x float64) {
	for _, half := range []struct {
		name  string
		print int
		sign  float64
	}{{gaugeNameUpper, printUpper, 1}, {gaugeNameLower, printLower, -1}} {
		y := board.At.Y + half.sign*board.Tall*gaugeQuarter
		shape.path = cluster.PartID(id, half.name)
		shape.print = half.print
		shape.solid = gaugeBox(board.Wide, board.Tall*gaugeHalf,
			gaugePlate)
		shape.frames = []mechanismFrame{gaugeAt(x, y, gaugeFlat(1))}
		build.add(shape)
	}
}

// tapes lays out each tape as a box on its slide.
func (build *gaugeBuilder) tapes() {
	for _, tape := range build.made.Tapes {
		slide := gaugeOn(tape.At.X, tape.At.Y, gaugeFlat(2),
			build.mover(tape.ID))
		build.add(gaugeSolid{path: tape.ID,
			role:   printRole(tape.Role, cluster.RoleNeedle),
			solid:  gaugeBox(tape.Wide, tape.Tall, gaugePlate),
			frames: []mechanismFrame{slide}})
	}
}

// lift is how far every needle of an instrument is raised, in
// millimetres: the most a horizon's cap reaches above the first hand's
// height less a seat, and nought when none does. A cap's top is its
// Proud less a seat, so that is the Proud less the first hand's height.
func (build *gaugeBuilder) lift() float64 {
	lift := 0.0
	for _, horizon := range build.made.Horizons {
		lift = max(lift, horizon.Proud()-gaugeFirstHand)
	}
	return lift
}

// needles lays out the hand, the tail when it has one, and the hub of
// each needle, each one a step in front of the one before, all raised
// over the highest cap of the instrument's horizons.
func (build *gaugeBuilder) needles() {
	lift := build.lift()
	for place, needle := range build.made.Needles {
		under := gaugeFirstHand + lift + float64(place)*gaugeStep
		turn := gaugeOn(needle.Pivot.X, needle.Pivot.Y,
			gaugeMiddle(under, gaugeHand), build.mover(needle.ID))
		shape := gaugeSolid{frames: []mechanismFrame{turn},
			role: printRole(needle.Role, cluster.RoleNeedle)}
		shape.path = cluster.PartID(needle.ID, gaugeNameHand)
		shape.solid = gaugeBox(needle.Width, needle.Length, gaugeHand)
		shape.solid.Kind = "blade"
		shape.solid.Taper = gaugeTaper
		build.add(shape)
		if needle.Tail > 0 {
			back := gaugeAt(0, -needle.Tail*gaugeHalf, 0)
			shape.path = cluster.PartID(needle.ID, gaugeNameTail)
			shape.solid = gaugeBox(needle.Width, needle.Tail,
				gaugeHand)
			shape.frames = []mechanismFrame{turn, back}
			build.add(shape)
		}
		shape.path = cluster.PartID(needle.ID, gaugeNameHub)
		shape.solid = gaugeDisc(gaugeHub*needle.Width, gaugeHand)
		shape.frames = []mechanismFrame{turn}
		build.add(shape)
	}
}

// gaugeInsetMovers is the movers of the instrument an inset holds: the
// outer movers found under PartID of the inset's name, with that name
// taken off.
func gaugeInsetMovers(inset cluster.Instrument,
	movers map[string]cluster.Mover) map[string]cluster.Mover {
	prefix := cluster.PartID(inset.Name, "")
	inner := map[string]cluster.Mover{}
	for name, mover := range movers {
		if rest, inside := strings.CutPrefix(name, prefix); inside {
			inner[rest] = mover
		}
	}
	return inner
}

// insets lays out each inset's own layout, one level deeper, under its
// name and moved to its place and sunk, so that the highest of its own
// solids at rest, its bezel included, is level with the front of this
// instrument's face plate. A fault in it is a fault here.
func (build *gaugeBuilder) insets() {
	for _, inset := range build.made.Insets {
		inner, err := gaugeLayout(inset.Of,
			gaugeInsetMovers(inset.Of, build.movers), build.level+1)
		build.fail(err)
		top := 0.0
		for _, part := range inner {
			top = max(top, gaugeTop(part))
		}
		moved := gaugeAt(inset.At.X, inset.At.Y, gaugePlate-top)
		for _, part := range inner {
			part.path = cluster.PartID(inset.Of.Name, part.path)
			part.frames = slices.Concat(
				[]mechanismFrame{moved}, part.frames)
			build.add(part)
		}
	}
}

// highest is how far in front of z nought the highest solid laid out so
// far reaches at rest, in millimetres.
func (build *gaugeBuilder) highest() float64 {
	top := 0.0
	for _, part := range build.solids {
		top = max(top, gaugeTop(part))
	}
	return top
}

// gaugeTop is how far in front of z nought a solid reaches when its
// joints are at rest, in millimetres.
func gaugeTop(part gaugeSolid) float64 {
	return gaugeResting(part).Max.Z / gaugeMetre
}

// gaugeBottom is how far behind z nought a solid reaches when its
// joints are at rest, in millimetres. It is below nought when the solid
// stays wholly in front of z nought.
func gaugeBottom(part gaugeSolid) float64 {
	return -gaugeResting(part).Min.Z / gaugeMetre
}

// gaugeResting is the box a solid fills when its joints are at rest.
func gaugeResting(part gaugeSolid) maths.Box {
	resting := mechanismPart{solid: part.solid,
		frames: make([]mechanismFrame, len(part.frames))}
	for i, frame := range part.frames {
		frame.joint = nil
		resting.frames[i] = frame
	}
	return resting.swept()
}

// bezel lays out the case's bezel, when it has one, up to the top of
// where the glass goes, or would go. An inset's bezel has no glass, so
// it stops at the clearance above the highest solid.
func (build *gaugeBuilder) bezel(highest float64) {
	shell := build.made.Case
	if !(shell.Bezel > 0) {
		return
	}
	top := highest + gaugeClear
	if build.level == 0 {
		top += gaugeGlass
	}
	build.rim(gaugeNameBezel, cluster.RoleBezel, shell.Bezel, top, 0)
}

// rim lays out a rim of the case, one wall thick, under the name given
// and in the role given, thick in z from the back given: for a round
// case a ring from the case's radius in by the wall, and for a square
// one four boxes, under PartID of the name and "top", "bottom", "left"
// and "right", the top and bottom as wide as the case. Sizes are in
// millimetres.
func (build *gaugeBuilder) rim(name, role string, wall, thick,
	back float64) {
	shell := build.made.Case
	middle := back + thick*gaugeHalf
	rim := gaugeSolid{role: role}
	if shell.Radius > 0 {
		rim.path = name
		rim.solid = mechanismSolid{Kind: "ring", Finish: gaugePaint,
			Radius: shell.Radius * gaugeMetre,
			Bore:   (shell.Radius - wall) * gaugeMetre,
			Length: thick * gaugeMetre}
		rim.frames = []mechanismFrame{gaugeAt(0, 0, middle)}
		build.add(rim)
		return
	}
	acrossX := (shell.Width - wall) * gaugeHalf
	acrossY := (shell.Height - wall) * gaugeHalf
	between := shell.Height - wall*gaugeSides
	for _, side := range []struct {
		name       string
		wide, tall float64
		x, y       float64
	}{
		{"top", shell.Width, wall, 0, acrossY},
		{"bottom", shell.Width, wall, 0, -acrossY},
		{"left", wall, between, -acrossX, 0},
		{"right", wall, between, acrossX, 0},
	} {
		rim.path = cluster.PartID(name, side.name)
		rim.solid = gaugeBox(side.wide, side.tall, thick)
		rim.frames = []mechanismFrame{gaugeAt(side.x, side.y, middle)}
		build.add(rim)
	}
}

// glass lays out the glass, when the instrument is set in nothing and
// has glass, the clearance above the highest solid.
func (build *gaugeBuilder) glass(highest float64) {
	if build.level > 0 || !build.made.Glass {
		return
	}
	shell := build.made.Case
	pane := gaugeOutline(shell, shell.Bezel, gaugeGlass)
	pane.Finish = gaugeFloat
	middle := gaugeMiddle(highest+gaugeClear, gaugeGlass)
	build.add(gaugeSolid{path: gaugeNameGlass, solid: pane,
		print:  printGlass,
		frames: []mechanismFrame{gaugeAt(0, 0, middle)}})
}

// gaugeWorn is the material a laid-out solid wears: the scheme's
// colour for its role, with the gloss picked for painted parts, and
// its print as the material's texture, or for a panel or a tube its
// shine. Glass wears the mechanism's float glass. Two solids of one
// role and no print share one material. A darkening panel is its
// paint over the ground and gives no shine.
//
// When the instrument's Lighting has a Level, its marks and needles
// shine as well as reflect. A solid printed flat, as a drum, as a
// ball or as a flap half or leaf shines where its ink is and nowhere
// else: its shine is its own print with every ground taken as black,
// times the Level, moving as the print moves.
//
// A chart wears its print as its texture, and with a Glow shines as its
// print does, ground included, times the Glow in the chart's own
// colours. The Lighting does not reach it, and with no Glow it has no
// shine.
//
// A needle's hand and tail shine all over, in the needle's colour
// times the Level; its hub does not. When the Lighting names a Role,
// every ink and every needle shines in that role's colour instead
// of its own. A panel or a tube keeps its own shine, and the case,
// the well, the bezel, a tape and the glass never shine.
//
// An inset's solids are lit by what its Lighting's Lit gives from
// the outer instrument's. Two solids of one role that shine alike
// may still share one material.
func gaugeWorn(made cluster.Instrument, part gaugeSolid,
	movers map[string]cluster.Mover, by artwork.Outliner,
	shared map[string]*thing.Material) (*thing.Material, error) {
	for _, inset := range made.Insets {
		rest, inside := strings.CutPrefix(part.path,
			cluster.PartID(inset.Of.Name, ""))
		if !inside {
			continue
		}
		// An inset's solids are worn as its own instrument makes them,
		// in its scheme, or the outer one's when it has none.
		inner := inset.Of
		if inner.Scheme.Name == "" {
			inner.Scheme = made.Scheme
		}
		inner.Lighting = inner.Lighting.Lit(made.Lighting)
		part.path = rest
		part.origin = artwork.Point{X: part.origin.X - inset.At.X,
			Y: part.origin.Y - inset.At.Y}
		return gaugeWorn(inner, part,
			gaugeInsetMovers(inner, movers), by, shared)
	}
	if part.print == printGlass {
		return gaugeGlassWorn(dressGlass)
	}
	lamp, err := gaugeLamped(made)
	if err != nil {
		return nil, err
	}
	glows := lamp.level > 0 && gaugeIsBlade(made, part)
	key := cluster.PartID(made.Scheme.Name, part.role)
	if glows {
		key = fmt.Sprintf("%s lit %v %q", key, lamp.level,
			made.Lighting.Role)
	}
	if worn, found := shared[key]; found && part.print == printNone {
		return worn, nil
	}
	worn, err := gaugePainted(made, part.role)
	if err != nil {
		return nil, err
	}
	if part.print == printNone {
		if glows {
			worn.Shine = gaugeGlow(lamp.of(worn.Colour))
		}
		shared[key] = worn
		return worn, nil
	}
	if err := gaugePrinted(made, part, movers, by, worn); err != nil {
		return nil, err
	}
	if shine := lamp.shone(worn.Texture); lamp.level > 0 && shine != nil {
		worn.Shine = shine
	}
	return worn, nil
}

// gaugeGlow is a shine that is one light at every point: a needle's,
// which shines all over.
type gaugeGlow maths.Light

// At is the light, wherever the point is.
func (glow gaugeGlow) At(maths.Vec) maths.Light { return maths.Light(glow) }

// gaugeLamped is the lamp an instrument's lighting gives: none for a
// lighting with no Level, and otherwise its Level and, when it names a
// role, that role's colour in the instrument's scheme. It is an error
// when the scheme lacks the role, as an inset's own scheme may lack the
// role of the lighting it takes from the instrument it is set into.
func gaugeLamped(made cluster.Instrument) (gaugeLamp, error) {
	light := made.Lighting
	if !(light.Level > 0) {
		return gaugeLamp{}, nil
	}
	lamp := gaugeLamp{level: light.Level}
	if light.Role == "" {
		return lamp, nil
	}
	role, err := made.Scheme.Light(light.Role)
	if err != nil {
		return gaugeLamp{}, err
	}
	lamp.role, lamp.named = role, true
	return lamp, nil
}

// gaugeIsBlade is whether a solid is the hand or the tail of one of
// the instrument's needles: the solids that shine all over.
func gaugeIsBlade(made cluster.Instrument, part gaugeSolid) bool {
	for _, needle := range made.Needles {
		for _, name := range []string{gaugeNameHand, gaugeNameTail} {
			if part.path == cluster.PartID(needle.ID, name) {
				return true
			}
		}
	}
	return false
}

// gaugeGlassWorn is the mechanism's float glass, as the dress it is
// handed puts it among a set of finishes. A dress that fails is an
// error, though the one the mechanism has never does.
func gaugeGlassWorn(dress func(looks) error) (*thing.Material, error) {
	finishes := looks{}
	if err := dress(finishes); err != nil {
		return nil, err
	}
	return finishes[mechanismFloatGlass], nil
}

// gaugePainted is a material of the scheme's colour for a role, with
// the gloss picked for paint. A role the scheme lacks is an error.
func gaugePainted(made cluster.Instrument,
	role string) (*thing.Material, error) {
	colour, err := made.Scheme.Light(role)
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: "instrument " + role, Colour: colour,
		Gloss: gaugeGloss, Satin: .36}, nil
}

// gaugeMissing is the error of a part whose print draws from something
// the instrument does not have.
func gaugeMissing(part gaugeSolid, what string) error {
	return fmt.Errorf("%w: the solid %q is printed from the %s %q, "+
		"which the instrument does not have", cluster.ErrCluster,
		part.path, what, part.source)
}

// gaugePrinted puts a solid's print on its material: a texture, or for
// a panel that does not darken and for a tube, a shine. Its source is
// looked for among the instrument's parts, and an error says which is
// missing.
func gaugePrinted(made cluster.Instrument, part gaugeSolid,
	movers map[string]cluster.Mover, by artwork.Outliner,
	worn *thing.Material) error {
	var err error
	switch part.print {
	case printFlat:
		worn.Texture, err = flatPrint(made, part, by)
	case printDrum:
		for _, counter := range made.Counters {
			if counter.ID == part.source {
				worn.Texture, err = drumPrint(made, counter, by)
				return err
			}
		}
		err = gaugeMissing(part, "counter")
	case printBall:
		for _, horizon := range made.Horizons {
			if horizon.ID == part.source {
				worn.Texture, err = gaugeBallPrint(made,
					horizon)
				return err
			}
		}
		err = gaugeMissing(part, "horizon")
	case printUpper, printLower, printLeaf:
		worn.Texture, err = gaugeFlapPrint(made, part, movers, by)
	case printPanel, printTube:
		err = gaugeReadoutPrint(made, part, worn)
	case printChart:
		err = gaugeChartPrint(made, part, movers, by, worn)
	default:
		err = fmt.Errorf("%w: the solid %q is printed in way %d, "+
			"which is none of the ways there are",
			cluster.ErrCluster, part.path, part.print)
	}
	return err
}

// gaugeBallPrint is a horizon's ball printed: its sky, ground and line
// in the roles it names, or the roles a ball falls back to.
func gaugeBallPrint(made cluster.Instrument,
	horizon cluster.Horizon) (printedBall, error) {
	lights, err := printLights(made.Scheme,
		printRole(horizon.Sky, cluster.RoleSky),
		printRole(horizon.Ground, cluster.RoleGround),
		printRole(horizon.Ink, cluster.RoleInk))
	if err != nil {
		return printedBall{}, err
	}
	return printedBall{sky: lights[0], ground: lights[1], ink: lights[2],
		radius: horizon.Radius * gaugeMetre}, nil
}

// gaugeFlapPrint is one solid of a flap cell printed, from the board
// the solid names and the flap that is the cell's joint.
func gaugeFlapPrint(made cluster.Instrument, part gaugeSolid,
	movers map[string]cluster.Mover,
	by artwork.Outliner) (printedFlap, error) {
	for _, board := range made.Boards {
		if board.ID != part.source {
			continue
		}
		id := cluster.PartID(board.ID, strconv.Itoa(part.place))
		flap, isFlap := movers[id].(valued.Flap)
		if !isFlap {
			return printedFlap{}, fmt.Errorf("%w: the cell %q is "+
				"on %T, not a flap", cluster.ErrCluster, id,
				movers[id])
		}
		return flapPrint(made, board, flap, part.print, by)
	}
	return printedFlap{}, gaugeMissing(part, "board")
}

// gaugeChartPrint puts a chart's print on a material as its texture,
// and with a Glow as its shine too. The chart is looked for among the
// instrument's, and its mover among the movers; an error says which is
// missing.
func gaugeChartPrint(made cluster.Instrument, part gaugeSolid,
	movers map[string]cluster.Mover, by artwork.Outliner,
	worn *thing.Material) error {
	for _, chart := range made.Charts {
		if chart.ID != part.source {
			continue
		}
		run := movers[chart.ID]
		if run == nil {
			return fmt.Errorf("%w: the chart %q has no mover "+
				"among the movers", cluster.ErrCluster,
				chart.ID)
		}
		print, err := chartPrint(made, chart, run, by)
		if err != nil {
			return err
		}
		worn.Texture = print
		if chart.Glow > 0 {
			worn.Shine = print.glowing(chart.Glow)
		}
		return nil
	}
	return gaugeMissing(part, "chart")
}

// gaugeReadoutPrint puts a readout's display on a material: the panel's
// paint over the ground when it darkens, and otherwise its shine, or
// the tube's shine.
func gaugeReadoutPrint(made cluster.Instrument, part gaugeSolid,
	worn *thing.Material) error {
	for _, readout := range made.Readouts {
		if readout.ID != part.source {
			continue
		}
		switch {
		case part.print == printPanel && readout.Panel == nil:
			return gaugeMissing(part, "panel readout")
		case part.print == printPanel && readout.Panel.Darkens:
			worn.Texture = readout.Panel.Paint(worn.Colour)
		case part.print == printPanel:
			worn.Shine = readout.Panel.Shine()
		case readout.Tube == nil:
			return gaugeMissing(part, "tube readout")
		default:
			worn.Shine = readout.Tube.Shine()
		}
		return nil
	}
	return gaugeMissing(part, "readout")
}

// valueSwept is the box a part fills through all the motion of one
// of package joint's joints, given the box it fills at rest, in the
// joint's own frame. A turn sweeps the box about z, to the circle
// its furthest corner in x and y reaches. A slide lengthens it along
// y from the least to the most of its scale's places.
//
// A roll and a flap sweep it about x, to the circle its furthest corner
// in y and z reaches. A ball sweeps it to the cube that holds the sphere
// its furthest corner reaches. Any other motion leaves the box as it is.
func valueSwept(box maths.Box, motion thing.Motion) maths.Box {
	switch moved := motion.(type) {
	case valued.Turn:
		reach := math.Hypot(gaugeFurthest(box.Min.X, box.Max.X),
			gaugeFurthest(box.Min.Y, box.Max.Y))
		return maths.NewBox(maths.V(-reach, -reach, box.Min.Z),
			maths.V(reach, reach, box.Max.Z))
	case valued.Slide:
		least := moved.Scale.At(moved.Scale.Least) * gaugeMetre
		most := moved.Scale.At(moved.Scale.Most) * gaugeMetre
		box.Min.Y += min(least, most)
		box.Max.Y += max(least, most)
	case valued.Roll, valued.Flap:
		reach := math.Hypot(gaugeFurthest(box.Min.Y, box.Max.Y),
			gaugeFurthest(box.Min.Z, box.Max.Z))
		return maths.NewBox(maths.V(box.Min.X, -reach, -reach),
			maths.V(box.Max.X, reach, reach))
	case valued.Ball:
		var reach float64
		for _, corner := range mechanismBoxCorners(box) {
			reach = max(reach, corner.Len())
		}
		cube := maths.V(reach, reach, reach)
		return maths.NewBox(cube.Scale(-1), cube)
	}
	return box
}

// gaugeFurthest is how far from nought the further of two places is.
func gaugeFurthest(low, high float64) float64 {
	return max(math.Abs(low), math.Abs(high))
}
