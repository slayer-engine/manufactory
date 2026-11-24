package manufacture

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/plants/cacti"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// saguaro is authored desert scenery, not an age or water-storage model.
type saguaro struct{}

// cactusColumn retains the physical path independently of mesh detail.
type cactusColumn struct {
	stem cactusStem
	pose maths.Subspace
}

// cactusValue keeps all picked cactus controls in the shared Pzm number book.
func cactusValue(name string) float64 { return plantValue("cactus-" + name) }

// made supplies the ordinary quick specimen.
func (plant saguaro) made(from seed) (good, error) { return plant.madeAt(from, "quick") }

// madeAt keeps arms, caps and reserved spine extent stable across details.
func (plant saguaro) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, errGood
	}
	if err := validCactusChoices(); err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	columns := plant.columns(from)
	made := plant.body(columns, detail)
	return plant.spines(made, columns, detail)
}

// body builds the ordinary skin and reserves the finest physical envelope.
func (plant saguaro) body(columns []cactusColumn, detail string) good {
	made := good{dressed: looks{
		body: plain("cactus skin", cactusValue("green-r"), cactusValue("green-g"), cactusValue("green-b")),
		leaf: plain("cactus spines", cactusValue("spine-r"), cactusValue("spine-g"), cactusValue("spine-b")),
	}}
	first := columns[spaceZero]
	extent := transformed(first.stem.bounds(), first.pose)
	for _, column := range columns {
		stem, fine := column.surface(detail)
		made.parts = append(made.parts, part{shape: stem, fine: fine, space: column.pose, of: body})
		box := transformed(column.stem.bounds(), column.pose)
		extent = enclosing(extent, box)
	}
	made.extent = &extent
	return made
}

// columns selects zero or more arms around a single upright stem.
func (plant saguaro) columns(from seed) []cactusColumn {
	height := cactusPick(from, "height", spaceZero)
	radius := cactusPick(from, "radius", spaceOne)
	columns := []cactusColumn{{stem: cactusStem{run: height, radius: radius,
		ribs: int(cactusValue("ribs")), depth: cactusValue("pleat-depth")}, pose: maths.Local()}}
	counts := span{least: cactusValue("arms-minimum"), most: cactusValue("arms-maximum")}
	count := counts.count(from.draw(picking, spaceZero, intPairCount))
	for index := range count {
		columns = append(columns, plant.arm(from, index, count, height, radius))
	}
	return columns
}

// cactusPick samples a named, picked physical range without coupling channels.
func cactusPick(from seed, name string, index int) float64 {
	rangeOf := span{least: cactusValue(name + "-minimum"), most: cactusValue(name + "-maximum")}
	return rangeOf.pick(from.draw(picking, index, spaceZero))
}

// arm begins inside the trunk and curves out into a separate upright column.
func (plant saguaro) arm(from seed, index, count int, height, radius float64) cactusColumn {
	branch := from.sprout(index, spaceOne)
	turn := fullTurn * (float64(index)/float64(count) +
		cactusValue("arm-turn-variation")*branch.swing(growing, index, spaceZero))
	sine, cosine := math.Sincos(turn)
	attachment := cactusPick(branch, "attachment", spaceZero) * height
	inset := radius * cactusValue("root-radius-share")
	at := maths.V(inset*cosine, attachment, -inset*sine)
	pose := maths.NewSubspace(at, maths.Rotation(maths.YAxis, turn), spaceOne)
	return cactusColumn{stem: cactusStem{run: cactusPick(branch, "arm-run", spaceOne),
		radius: radius * cactusValue("arm-radius-share"),
		bend:   cactusPick(branch, "bend", intPairCount),
		ribs:   int(cactusValue("ribs")), depth: cactusValue("pleat-depth")}, pose: pose}
}

// surface changes path sampling and pleat resolution, never arm dimensions.
func (column cactusColumn) surface(detail string) (cactusStem, cut) {
	stem := column.stem
	stem.curve = int(cactusValue("curve-" + detail))
	stem.cap = int(cactusValue("cap-" + detail))
	sides := int(cactusValue("sides-" + detail))
	if detail == "hull" || detail == "clumps" {
		stem.depth = spaceZero
	}
	return stem, cut{around: sides}
}

// cactusStem carries a columnar cactus part through manufacture's mesh API.
type cactusStem struct {
	run, radius, bend, depth float64
	ribs                     int
	curve, cap               int
}

func (stem cactusStem) part() cacti.Stem {
	return cacti.Stem{Run: stem.run, Radius: stem.radius, Bend: stem.bend,
		Depth: stem.depth, Ribs: stem.ribs, Curve: stem.curve, Cap: stem.cap}
}

func (stem cactusStem) skin(fine cut) surface {
	var skin surface
	stem.part().Skin(fine.around,
		func(a, b, c maths.Vec) { skin = append(skin, face{a, b, c}) },
		func(a, b, c, d maths.Vec) { skin = quad(skin, a, b, c, d) })
	return skin
}

func (stem cactusStem) bounds() maths.Box {
	return stem.part().Bounds(cactusValue("spine-length"))
}

// errUncountedSpines is a stem whose spines along it are not a count: a
// run or a spacing of nought, or one that is not a number.
var errUncountedSpines = errors.New("manufacture: a stem's spines along it " +
	"are not a count")

// cactusSpineCache has only the two supported physical-spine detail keys.
var cactusSpineCache sync.Map

// cactusSpine shares one physical cone without scaling it to plant size.
func cactusSpine(detail string) (*mesh.Mesh, error) {
	if known, found := cactusSpineCache.Load(detail); found {
		return known.(*mesh.Mesh), nil
	}
	length := measure.Metres(cactusValue("spine-length"))
	radius := measure.Metres(cactusValue("spine-radius"))
	cone, err := newTube(length, radius, measure.Metres(spaceZero))
	if err != nil {
		return nil, err
	}
	fine := cut{around: int(cactusValue("spine-sides-" + detail))}
	made, err := cone.skin(fine).meshed()
	if err != nil {
		return nil, err
	}
	actual, _ := cactusSpineCache.LoadOrStore(detail, made)
	return actual.(*mesh.Mesh), nil
}

// spines adds bounded instances to the upright runs, leaving bends and caps
// bare.
func (plant saguaro) spines(made good, columns []cactusColumn, detail string) (good, error) {
	if detail != "quick" && detail != "demo" {
		return made, nil
	}
	prototype, err := cactusSpine(detail)
	if err != nil {
		// Its caller refuses the incomplete cactus.
		//ninja:vow feint maker needs a value
		return good{}, err
	}
	var members []shape.MeshMember
	for _, column := range columns {
		members, err = column.spines(members, prototype)
		if err != nil {
			// Its caller refuses the incomplete cactus.
			//ninja:vow feint maker needs a value
			return good{}, err
		}
	}
	group, err := shape.NewMeshGroup(members)
	if err != nil {
		// Its caller refuses the incomplete cactus.
		//ninja:vow feint maker needs a value
		return good{}, err
	}
	made.groups = map[slot]*shape.MeshGroup{leaf: group}
	return made, nil
}

// spines places short radial cones at the pleat crests of an upright column.
func (column cactusColumn) spines(members []shape.MeshMember,
	prototype *mesh.Mesh,
) ([]shape.MeshMember, error) {
	stem := column.stem
	ratio := stem.run / cactusValue("spine-spacing")
	if !positive(ratio) {
		return nil, errUncountedSpines
	}
	count := int(ratio)
	for row := range count {
		share := float64(row+spaceOne) / float64(count+spaceOne)
		centre := maths.V(stem.bend, stem.bend+stem.run*share, spaceZero)
		for rib := range stem.ribs {
			angle := fullTurn * float64(rib) / float64(stem.ribs)
			sine, cosine := math.Sincos(angle)
			out := maths.V(cosine, spaceZero, -sine)
			root := centre.Add(out.Scale(stem.radius * cactusValue("spine-root-share")))
			local := maths.NewSubspace(root, maths.Upright(out), spaceOne)
			members = append(members, shape.MeshMember{Mesh: prototype, Space: local.Within(column.pose)})
		}
	}
	return members, nil
}

// validCactusChoices bounds private data edits before integer loops and sweeps.
func validCactusChoices() error {
	for _, name := range []string{"height", "radius", "arm-run", "bend", "attachment"} {
		low, high := cactusValue(name+"-minimum"), cactusValue(name+"-maximum")
		if !positive(low) || !positive(high) || high < low ||
			high > plantValue("maximum-cactus-metres") {
			return fmt.Errorf("manufacture: invalid cactus range %s", name)
		}
	}
	for _, name := range []string{"ribs", "maximum-spines", "arms-minimum", "arms-maximum"} {
		value := cactusValue(name)
		if !cactusBetween(value, spaceZero, plantValue("maximum-cactus-count")) ||
			value != math.Trunc(value) {
			return fmt.Errorf("manufacture: invalid cactus count %s", name)
		}
	}
	if err := validCactusShape(); err != nil {
		return err
	}
	return validCactusDetail()
}

// cactusBetween explicitly refuses NaN as well as infinities outside a range.
func cactusBetween(value, low, high float64) bool { return value >= low && value <= high }

// validCactusShape prevents an arm's inner bend from folding over itself.
func validCactusShape() error {
	if cactusValue("arms-minimum") > cactusValue("arms-maximum") ||
		cactusValue("arms-maximum") > plantValue("maximum-stems") ||
		cactusValue("ribs") < leastAround || cactusValue("ribs") > mostAround ||
		cactusValue("maximum-spines") < spaceOne {
		return fmt.Errorf("manufacture: excessive cactus construction")
	}
	armRadius := cactusValue("radius-maximum") * cactusValue("arm-radius-share")
	rootEnvelope := math.Hypot(cactusValue("root-radius-share"), cactusValue("arm-radius-share"))
	innerSkin := spaceOne - 2*cactusValue("pleat-depth")
	if !positive(armRadius) || armRadius >= cactusValue("bend-minimum") ||
		!(rootEnvelope < innerSkin) ||
		cactusValue("attachment-maximum") >= spaceOne ||
		!cactusBetween(cactusValue("pleat-depth"), spaceZero, plantValue("maximum-pleat-depth")) ||
		!cactusBetween(cactusValue("root-radius-share"), spaceZero, spaceOne) ||
		!cactusBetween(cactusValue("arm-turn-variation"), spaceZero, spaceHalf) {
		return fmt.Errorf("manufacture: invalid cactus arm or pleat")
	}
	return validCactusSpines()
}

// validCactusSpines checks fixed physical microgeometry and its painted
// colours.
func validCactusSpines() error {
	for _, name := range []string{"spine-length", "spine-radius", "spine-spacing"} {
		if !positive(cactusValue(name)) || cactusValue(name) > plantValue("maximum-cactus-metres") {
			return fmt.Errorf("manufacture: invalid cactus %s", name)
		}
	}
	if !cactusBetween(cactusValue("spine-root-share"), spaceZero, spaceOne) {
		return fmt.Errorf("manufacture: invalid cactus spine root")
	}
	for _, name := range []string{"green-r", "green-g", "green-b", "spine-r", "spine-g", "spine-b"} {
		if !cactusBetween(cactusValue(name), spaceZero, spaceOne) {
			return fmt.Errorf("manufacture: invalid cactus colour %s", name)
		}
	}
	return nil
}

// validCactusDetail bounds all path and ring subdivisions before allocation.
func validCactusDetail() error {
	for _, detail := range Complexities() {
		for _, field := range []string{"curve-", "cap-", "sides-"} {
			value := cactusValue(field + detail)
			if !cactusBetween(value, spaceOne, mostAround) || value != math.Trunc(value) {
				return fmt.Errorf("manufacture: invalid cactus detail %s%s", field, detail)
			}
		}
		if cactusValue("sides-"+detail) < leastAround {
			return fmt.Errorf("manufacture: cactus ring cannot close")
		}
	}
	for _, detail := range []string{"quick", "demo"} {
		value := cactusValue("spine-sides-" + detail)
		if !cactusBetween(value, leastAround, mostAround) || value != math.Trunc(value) {
			return fmt.Errorf("manufacture: invalid cactus spine detail %s", detail)
		}
	}
	return nil
}
