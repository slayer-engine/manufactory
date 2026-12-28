package manufacture

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"path"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// A turbine's recipe places a row of blades as a root radius, a span, a
// chord and a stagger. A bladed row says what the row is for, and the
// shared stage gives it the rest: how many blades, how they twist and
// bow, and the rims, shrouds and drum that hold them.

// mechanismRow names blade nodes by the last steps of their path, and
// what their row does.
type mechanismRow struct {
	Row string `yaml:"row"`
	As  string `yaml:"as"`
}

// bladeDuty is how one kind of row is built.
type bladeDuty struct {
	// solidity is chord over the gap between blades at mid span.
	solidity float64
	// chord multiplies the authored chord.
	chord float64
	// thick is the section's thickness as a share of chord; none
	// keeps the authored thickness.
	thick float64
	// camber bows the section, as a share of chord, signed by the
	// stagger.
	camber float64
	// twist is the change of stagger from root to tip, in degrees,
	// signed by the stagger.
	twist float64
	// lean adds to the authored stagger, away from the axis.
	lean                   float64
	rotor, stator, turbine bool
}

// The duties a row may name. Real aerofoils are thinner than these, from
// 3 to 8 parts in a hundred of chord in a compressor; they are kept
// thicker here so that they read at the size an engine is seen at.
var bladeDuties = map[string]bladeDuty{
	// A compressor turns the flow back toward the axis, gently, and
	// its blade stands more across the flow at the tip.
	"compressor-rotor": {solidity: 1.15, chord: 1.3, thick: .10,
		camber: .05, twist: 26, rotor: true},
	// A stator's chord is authored slim; a real one is near its rotor.
	"compressor-stator": {solidity: 1.1, chord: 1.9, thick: .09,
		camber: .05, twist: -10, stator: true},
	// A turbine turns the flow hard and away from the axis: fat,
	// deeply bowed blades.
	"turbine-rotor": {solidity: 1.3, chord: 1, thick: .20,
		camber: -.14, twist: 22, rotor: true, turbine: true},
	"turbine-stator": {solidity: 1.2, chord: 1, thick: .20,
		camber: -.14, twist: -10, stator: true, turbine: true},
	// A propeller keeps its few authored blades; they twist far more,
	// coarse at the root and flat to the flight at the tip.
	"propeller": {chord: 1, camber: .05, twist: 36, lean: 22},
	// A spinner is a pointed fairing, not a drum.
	"spinner": {},
}

const (
	// bladedMost is the most blades a dressed row takes: real rows
	// reach about a hundred, and more is not seen apart.
	bladedMost = 72
	// vaneClearance is how far a vane's root stands outside the rotor
	// root beside it, as a share of the vane's span.
	vaneClearance = .06
	// rimLift is how far a rim or shroud reaches over a blade's end,
	// as a share of its span.
	rimLift = .035
	// shroudBand is a tip shroud's length as a share of the axial chord.
	shroudBand = .3
	// rimDepth is a rotor rim's bore as a share of its root radius.
	rimDepth = .84
	// drumWall is a drum's wall as a share of its radius.
	drumWall = .04
	// drumReach is the widest gap a drum spans, in axial chords; the
	// combustor's gap is wider and takes a shaft, not a drum.
	drumReach = 6
	// noseLength is a nose cone's length as a multiple of its radius.
	noseLength = 1.7
	// noseSteps is the lengths a nose cone's curve is drawn in.
	noseSteps = 12
	// sectionSweep is what a cutaway leaves of a stator: the lower
	// half, in degrees.
	sectionSweep = 180
)

// errRowDuty is a row that names no duty, or no pattern.
var errRowDuty = errors.New("a bladed row takes a row pattern and a " +
	"known duty")

// bladedStage is one node that holds a matched row, found in a tree.
type bladedStage struct {
	node   *mechanismNode
	leaf   int
	duty   bladeDuty
	parent string
	at     maths.Vec
}

// root is the radius a stage's row starts at.
func (stage bladedStage) root() float64 {
	return stage.node.Parts[stage.leaf].At[1]
}

// solid is the stage's blade.
func (stage bladedStage) solid() *mechanismSolid {
	return stage.node.Parts[stage.leaf].Solid
}

// axial is how long the stage's row is along the axis.
func (stage bladedStage) axial() float64 {
	node := stage.node.Parts[stage.leaf]
	return node.Solid.Size[2] * math.Cos(node.Rotate[1]*maths.Degree)
}

// add stands a ring or a turned solid in the stage, on its axis.
func (stage bladedStage) add(id string, z float64, solid mechanismSolid) {
	stage.node.Parts = append(stage.node.Parts, mechanismNode{ID: id,
		At: [3]float64{0, 0, z}, Solid: &solid})
}

// check is why a row cannot be read.
func (row mechanismRow) check() error {
	if _, known := bladeDuties[row.As]; !known || row.Row == "" {
		return fmt.Errorf("%w: %q as %q", errRowDuty, row.Row, row.As)
	}
	_, err := path.Match(row.Row, "")
	return err
}

// matches is whether the last steps of a node's path fit the pattern.
func (row mechanismRow) matches(at string) bool {
	want, have := strings.Split(row.Row, "/"), strings.Split(at, "/")
	if len(have) < len(want) {
		return false
	}
	for i, step := range have[len(have)-len(want):] {
		if fits, _ := path.Match(want[i], step); !fits {
			return false
		}
	}
	return true
}

// copyNodes is a tree of nodes that can be changed without changing the
// recipe it was read from.
func copyNodes(nodes []mechanismNode) []mechanismNode {
	made := slices.Clone(nodes)
	for i := range made {
		made[i].Parts = copyNodes(made[i].Parts)
		if made[i].Solid != nil {
			solid := *made[i].Solid
			made[i].Solid = &solid
		}
		if made[i].Repeat != nil {
			repeat := *made[i].Repeat
			made[i].Repeat = &repeat
		}
	}
	return made
}

// findStages is every node holding a leaf some row names.
func findStages(rows []mechanismRow, node *mechanismNode, parent, at string,
	centre maths.Vec) []bladedStage {
	var found []bladedStage
	for i := range node.Parts {
		child := &node.Parts[i]
		below := strings.TrimPrefix(at+"/"+child.ID, "/")
		if child.Solid == nil {
			found = append(found, findStages(rows, child, at, below,
				centre.Add(mechanismVec(child.At)))...)
			continue
		}
		for _, row := range rows {
			if row.matches(below) {
				found = append(found, bladedStage{node: node, leaf: i,
					duty: bladeDuties[row.As], parent: parent, at: centre})
				break
			}
		}
	}
	return found
}

// dressRows is a copy of a recipe's parts with every named row built as
// its duty says. Sectioned, it opens the stators for a cutaway.
func dressRows(rows []mechanismRow, parts []mechanismNode,
	sectioned bool) ([]mechanismNode, error) {
	for _, row := range rows {
		if err := row.check(); err != nil {
			return nil, err
		}
	}
	tree := mechanismNode{Parts: copyNodes(parts)}
	stages := findStages(rows, &tree, "", "", maths.Vec{})
	// Vanes are fitted to rotors as the recipe wrote them.
	for _, stage := range stages {
		if stage.duty.stator {
			stage.reachDown(stages)
		}
	}
	for _, stage := range stages {
		stage.shape()
		stage.hold()
		if sectioned && stage.duty.stator {
			stage.open()
		}
	}
	drumStages(stages)
	if !hasPropeller(parts) {
		noseStage(stages)
	}
	return tree.Parts, nil
}

// hasPropeller is whether the engine drives a propeller, whose gearbox
// stands where an inlet's nose would.
func hasPropeller(parts []mechanismNode) bool {
	return slices.ContainsFunc(parts, func(node mechanismNode) bool {
		return strings.Contains(node.ID, "propeller")
	})
}

// reachDown takes a vane's root in to the rotor nearest it, as a real
// vane spans the same gas path as the blades it feeds.
func (stage bladedStage) reachDown(stages []bladedStage) {
	best, root := math.Inf(1), stage.root()
	for _, other := range stages {
		if far := other.at.Sub(stage.at).Len(); other.duty.rotor &&
			far < best {
			best, root = far, other.root()
		}
	}
	node := &stage.node.Parts[stage.leaf]
	span := node.Solid.Size[1]
	low := root + vaneClearance*span
	if low >= node.At[1] {
		return
	}
	node.Solid.Size[1] = node.At[1] + span - low
	node.At[1] = low
}

// shape gives a row its chord, thickness, bow, twist and count.
func (stage bladedStage) shape() {
	node, duty := &stage.node.Parts[stage.leaf], stage.duty
	solid := node.Solid
	if solid.Kind != "blade" {
		stage.point()
		return
	}
	way := 1.0
	if node.Rotate[1] < 0 {
		way = -1
	}
	solid.Size[2] *= duty.chord
	if duty.thick > 0 {
		solid.Size[0] = duty.thick * solid.Size[2]
	}
	solid.Camber, solid.TwistDeg = way*duty.camber, way*duty.twist
	node.Rotate[1] += way * duty.lean
	if duty.solidity == 0 || node.Repeat == nil {
		return
	}
	middle := node.At[1] + solid.Size[1]/2
	count := int(math.Round(duty.solidity * fullTurn * middle /
		solid.Size[2]))
	count = max(node.Repeat.Count, min(count, bladedMost))
	node.Repeat.Count, node.Repeat.TurnDeg = count, 360/float64(count)
}

// point makes a spinner's drum a pointed fairing, its nose forward.
func (stage bladedStage) point() {
	solid := stage.solid()
	*solid = noseSolid(solid.Finish, solid.Radius, solid.Length,
		-solid.Length/2)
}

// noseSolid is an ogive from a point at nose to radius a length aft.
func noseSolid(finish string, radius, length, nose float64) mechanismSolid {
	profile := [][2]float64{{0, nose}}
	for i := 1; i <= noseSteps; i++ {
		along := float64(i) / noseSteps
		profile = append(profile, [2]float64{
			radius * math.Sqrt(along*(2-along)), nose + along*length})
	}
	profile = append(profile, [2]float64{0, nose + length})
	return mechanismSolid{Kind: "turned", Finish: finish, Profile: profile,
		round: true}
}

// hold adds the rim and shroud a stage's row ends in: a rotor's rim and,
// past the first turbine stage, its tip shroud; a stator's inner ring.
func (stage bladedStage) hold() {
	solid, root, long := stage.solid(), stage.root(), stage.axial()
	if solid.Kind != "blade" || !stage.duty.rotor && !stage.duty.stator {
		return
	}
	lift := rimLift * solid.Size[1]
	ring := mechanismSolid{Kind: "ring", Finish: solid.Finish,
		Radius: root + lift, Bore: root * rimDepth, Length: long * 1.1}
	if stage.duty.stator {
		ring.Bore = root - lift
		stage.add("inner-shroud", 0, ring)
		return
	}
	stage.add("platform", 0, ring)
	if !stage.duty.turbine || stage.node.ID == "turbine-stage-1" {
		return
	}
	// A real shroud covers the chord; this one is a narrow band, so
	// that the blades under it are still seen.
	tip := root + solid.Size[1]
	ring.Radius, ring.Bore = tip+lift/2, tip-lift/2
	ring.Length = long * shroudBand
	stage.add("tip-shroud", 0, ring)
}

// open marks a stator's parts to be cut away above the axis.
func (stage bladedStage) open() {
	for i := range stage.node.Parts {
		node := &stage.node.Parts[i]
		node.section = true
		if node.Solid != nil && node.Solid.Kind == "ring" {
			node.Rotate[2] += sectionSweep
		}
	}
}

// drumStages joins each spool's rotor stages into a drum, rim to rim.
func drumStages(stages []bladedStage) {
	rotors := slices.DeleteFunc(slices.Clone(stages),
		func(stage bladedStage) bool { return !stage.duty.rotor })
	slices.SortFunc(rotors, func(a, b bladedStage) int {
		return cmp.Or(strings.Compare(a.parent, b.parent),
			cmp.Compare(a.at.Z, b.at.Z))
	})
	for i := 1; i < len(rotors); i++ {
		fore, aft := rotors[i-1], rotors[i]
		gap := aft.at.Z - fore.at.Z
		if fore.parent != aft.parent || gap <= 0 ||
			gap > drumReach*fore.axial() {
			continue
		}
		near, far := fore.root(), aft.root()
		fore.add("drum", 0, mechanismSolid{Kind: "turned",
			Finish: fore.solid().Finish, Profile: [][2]float64{
				{near * (1 - drumWall), 0}, {near, 0},
				{far, gap}, {far * (1 - drumWall), gap}}})
	}
}

// noseStage gives the foremost compressor stage a spinning nose cone.
func noseStage(stages []bladedStage) {
	first := -1
	for i, stage := range stages {
		if stage.duty.rotor && !stage.duty.turbine &&
			(first < 0 || stage.at.Z < stages[first].at.Z) {
			first = i
		}
	}
	if first < 0 {
		return
	}
	stage := stages[first]
	radius, face := stage.root(), -stage.axial()/2
	length := noseLength * radius
	stage.add("nose", 0, noseSolid("steel", radius, length, face-length))
}

// sectionParts cuts the marked stators down to their lower half: their
// rings to half sweep, and their vanes above the axis left out.
func sectionParts(parts []mechanismPart) []mechanismPart {
	return slices.DeleteFunc(parts, func(part mechanismPart) bool {
		return part.section && part.solid.Kind == "blade" &&
			part.frames[len(part.frames)-1].trans.Origin.Y > 0
	})
}

// halveRings cuts the marked rings, after any seat has closed them.
func halveRings(parts []mechanismPart) {
	for i := range parts {
		if parts[i].section && parts[i].solid.Kind == "ring" {
			parts[i].solid.SweepDeg = sectionSweep
		}
	}
}
