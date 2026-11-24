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
type saguaro struct {
	name        string
	values      map[string]float64
	spinesCache *sync.Map
}

// value chooses immutable authored species data, with shared detail policies
// from the number book. A zero-value saguaro keeps the transitional default.
func (plant saguaro) value(name string) float64 {
	if value, found := plant.values[name]; found {
		return value
	}
	return cactusValue(name)
}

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
	if err := plant.validCactusChoices(); err != nil {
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
		body: plain("cactus skin", plant.value("green-r"), plant.value("green-g"), plant.value("green-b")),
		leaf: plain("cactus spines", plant.value("spine-r"), plant.value("spine-g"), plant.value("spine-b")),
	}}
	first := columns[spaceZero]
	extent := transformed(first.stem.bounds(plant.value("spine-length")), first.pose)
	for _, column := range columns {
		stem, fine := plant.surface(column, detail)
		made.parts = append(made.parts, part{shape: stem, fine: fine, space: column.pose, of: body})
		box := transformed(column.stem.bounds(plant.value("spine-length")), column.pose)
		extent = enclosing(extent, box)
	}
	made.extent = &extent
	return made
}

// columns selects zero or more arms around a single upright stem.
func (plant saguaro) columns(from seed) []cactusColumn {
	height := plant.pick(from, "height", spaceZero)
	radius := plant.pick(from, "radius", spaceOne)
	columns := []cactusColumn{{stem: cactusStem{run: height, radius: radius,
		ribs: int(plant.value("ribs")), depth: plant.value("pleat-depth")}, pose: maths.Local()}}
	counts := span{least: plant.value("arms-minimum"), most: plant.value("arms-maximum")}
	count := counts.count(from.draw(picking, spaceZero, intPairCount))
	for index := range count {
		columns = append(columns, plant.arm(from, index, count, height, radius))
	}
	return columns
}

// cactusPick samples a named, picked physical range without coupling channels.
func (plant saguaro) pick(from seed, name string, index int) float64 {
	rangeOf := span{least: plant.value(name + "-minimum"), most: plant.value(name + "-maximum")}
	return rangeOf.pick(from.draw(picking, index, spaceZero))
}

// arm begins inside the trunk and curves out into a separate upright column.
func (plant saguaro) arm(from seed, index, count int, height, radius float64) cactusColumn {
	branch := from.sprout(index, spaceOne)
	turn := fullTurn * (float64(index)/float64(count) +
		plant.value("arm-turn-variation")*branch.swing(growing, index, spaceZero))
	sine, cosine := math.Sincos(turn)
	attachment := plant.pick(branch, "attachment", spaceZero) * height
	inset := radius * plant.value("root-radius-share")
	at := maths.V(inset*cosine, attachment, -inset*sine)
	pose := maths.NewSubspace(at, maths.Rotation(maths.YAxis, turn), spaceOne)
	return cactusColumn{stem: cactusStem{run: plant.pick(branch, "arm-run", spaceOne),
		radius: radius * plant.value("arm-radius-share"),
		bend:   plant.pick(branch, "bend", intPairCount),
		ribs:   int(plant.value("ribs")), depth: plant.value("pleat-depth")}, pose: pose}
}

// surface changes path sampling and pleat resolution, never arm dimensions.
func (plant saguaro) surface(column cactusColumn, detail string) (cactusStem, cut) {
	stem := column.stem
	stem.curve = int(plant.value("curve-" + detail))
	stem.cap = int(plant.value("cap-" + detail))
	sides := int(plant.value("sides-" + detail))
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

func (stem cactusStem) bounds(spineLength float64) maths.Box {
	return stem.part().Bounds(spineLength)
}

// errUncountedSpines is a stem whose spines along it are not a count: a
// run or a spacing of nought, or one that is not a number.
var errUncountedSpines = errors.New("manufacture: a stem's spines along it " +
	"are not a count")

// cactusSpineCache has only the two supported physical-spine detail keys.
var cactusSpineCache sync.Map

// cactusSpine shares one physical cone without scaling it to plant size.
func (plant saguaro) spine(detail string) (*mesh.Mesh, error) {
	cache := plant.spinesCache
	if cache == nil {
		cache = &cactusSpineCache
	}
	key := struct{ name, detail string }{plant.name, detail}
	if known, found := cache.Load(key); found {
		return known.(*mesh.Mesh), nil
	}
	length := measure.Metres(plant.value("spine-length"))
	radius := measure.Metres(plant.value("spine-radius"))
	cone, err := newTube(length, radius, measure.Metres(spaceZero))
	if err != nil {
		return nil, err
	}
	fine := cut{around: int(plant.value("spine-sides-" + detail))}
	made, err := cone.skin(fine).meshed()
	if err != nil {
		return nil, err
	}
	actual, _ := cache.LoadOrStore(key, made)
	return actual.(*mesh.Mesh), nil
}

// spines adds bounded instances to the upright runs, leaving bends and caps
// bare.
func (plant saguaro) spines(made good, columns []cactusColumn, detail string) (good, error) {
	if detail != "quick" && detail != "demo" {
		return made, nil
	}
	prototype, err := plant.spine(detail)
	if err != nil {
		// Its caller refuses the incomplete cactus.
		//ninja:vow feint maker needs a value
		return good{}, err
	}
	var members []shape.MeshMember
	for _, column := range columns {
		members, err = plant.columnSpines(column, members, prototype)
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
func (plant saguaro) columnSpines(column cactusColumn, members []shape.MeshMember,
	prototype *mesh.Mesh,
) ([]shape.MeshMember, error) {
	stem := column.stem
	ratio := stem.run / plant.value("spine-spacing")
	if !positive(ratio) || ratio > plant.value("maximum-spines") {
		return nil, errUncountedSpines
	}
	count := int(ratio)
	remaining := int(plant.value("maximum-spines")) - len(members)
	if remaining < 0 || stem.ribs <= 0 || count > remaining/stem.ribs {
		return nil, fmt.Errorf("manufacture: cactus exceeds spine budget")
	}
	for row := range count {
		share := float64(row+spaceOne) / float64(count+spaceOne)
		centre := maths.V(stem.bend, stem.bend+stem.run*share, spaceZero)
		for rib := range stem.ribs {
			angle := fullTurn * float64(rib) / float64(stem.ribs)
			sine, cosine := math.Sincos(angle)
			out := maths.V(cosine, spaceZero, -sine)
			root := centre.Add(out.Scale(stem.radius * plant.value("spine-root-share")))
			local := maths.NewSubspace(root, maths.Upright(out), spaceOne)
			members = append(members, shape.MeshMember{Mesh: prototype, Space: local.Within(column.pose)})
		}
	}
	return members, nil
}

// validCactusChoices bounds private data edits before integer loops and sweeps.
func (plant saguaro) validCactusChoices() error {
	// Tiny positive dimensions can collapse after rounding when a stem is
	// meshed. These are numerical margins, not botanical measurements.
	largest := math.Max(plant.value("height-maximum"), math.Max(plant.value("radius-maximum"), plant.value("arm-run-maximum")))
	minimum := math.Max(1e-9, largest*1e-9)
	for _, name := range []string{"height", "radius", "arm-run", "bend", "attachment"} {
		low, high := plant.value(name+"-minimum"), plant.value(name+"-maximum")
		if !positive(low) || low < minimum || !positive(high) || high < low ||
			high > plantValue("maximum-cactus-metres") {
			return fmt.Errorf("manufacture: invalid cactus range %s", name)
		}
	}
	for _, name := range []string{"ribs", "maximum-spines", "arms-minimum", "arms-maximum"} {
		value := plant.value(name)
		if !cactusBetween(value, spaceZero, plantValue("maximum-cactus-count")) ||
			value != math.Trunc(value) {
			return fmt.Errorf("manufacture: invalid cactus count %s", name)
		}
	}
	if err := plant.validCactusShape(); err != nil {
		return err
	}
	return plant.validCactusDetail()
}

// cactusBetween explicitly refuses NaN as well as infinities outside a range.
func cactusBetween(value, low, high float64) bool { return value >= low && value <= high }

// validCactusShape prevents an arm's inner bend from folding over itself.
func (plant saguaro) validCactusShape() error {
	if plant.value("arms-minimum") > plant.value("arms-maximum") ||
		plant.value("arms-maximum") > plantValue("maximum-stems") ||
		plant.value("ribs") < leastAround || plant.value("ribs") > mostAround ||
		plant.value("maximum-spines") < spaceOne {
		return fmt.Errorf("manufacture: excessive cactus construction")
	}
	armRadius := plant.value("radius-maximum") * plant.value("arm-radius-share")
	rootEnvelope := math.Hypot(plant.value("root-radius-share"), plant.value("arm-radius-share"))
	innerSkin := spaceOne - 2*plant.value("pleat-depth")
	if !positive(armRadius) || armRadius >= plant.value("bend-minimum") ||
		!(rootEnvelope < innerSkin) ||
		plant.value("attachment-maximum") >= spaceOne ||
		!cactusBetween(plant.value("pleat-depth"), spaceZero, plantValue("maximum-pleat-depth")) ||
		!cactusBetween(plant.value("root-radius-share"), spaceZero, spaceOne) ||
		!cactusBetween(plant.value("arm-turn-variation"), spaceZero, spaceHalf) {
		return fmt.Errorf("manufacture: invalid cactus arm or pleat")
	}
	return plant.validCactusSpines()
}

// validCactusSpines checks fixed physical microgeometry and its painted
// colours.
func (plant saguaro) validCactusSpines() error {
	for _, name := range []string{"spine-length", "spine-radius", "spine-spacing"} {
		if !positive(plant.value(name)) || plant.value(name) > plantValue("maximum-cactus-metres") {
			return fmt.Errorf("manufacture: invalid cactus %s", name)
		}
	}
	// The cone's cap has area proportional to radius squared; finite but
	// vanishing radii otherwise become zero-area triangles.
	if plant.value("spine-radius") < math.Max(1e-9, plant.value("spine-length")*1e-9) || plant.value("spine-length") < 1e-9 {
		return fmt.Errorf("manufacture: cactus spine is too small to mesh")
	}
	if !cactusBetween(plant.value("spine-root-share"), spaceZero, spaceOne) {
		return fmt.Errorf("manufacture: invalid cactus spine root")
	}
	// Check the worst possible selected size and arm count before converting
	// ratios to integers or allocating any spine instances.
	rows := math.Floor(plant.value("height-maximum")/plant.value("spine-spacing")) +
		plant.value("arms-maximum")*math.Floor(plant.value("arm-run-maximum")/plant.value("spine-spacing"))
	if math.IsNaN(rows) || math.IsInf(rows, 0) ||
		rows > plant.value("maximum-spines")/plant.value("ribs") {
		return fmt.Errorf("manufacture: cactus exceeds spine budget")
	}
	for _, name := range []string{"green-r", "green-g", "green-b", "spine-r", "spine-g", "spine-b"} {
		if !cactusBetween(plant.value(name), spaceZero, spaceOne) {
			return fmt.Errorf("manufacture: invalid cactus colour %s", name)
		}
	}
	return nil
}

// validCactusDetail bounds all path and ring subdivisions before allocation.
func (plant saguaro) validCactusDetail() error {
	for _, detail := range Complexities() {
		for _, field := range []string{"curve-", "cap-", "sides-"} {
			value := plant.value(field + detail)
			if !cactusBetween(value, spaceOne, mostAround) || value != math.Trunc(value) {
				return fmt.Errorf("manufacture: invalid cactus detail %s%s", field, detail)
			}
		}
		if plant.value("sides-"+detail) < leastAround {
			return fmt.Errorf("manufacture: cactus ring cannot close")
		}
	}
	for _, detail := range []string{"quick", "demo"} {
		value := plant.value("spine-sides-" + detail)
		if !cactusBetween(value, leastAround, mostAround) || value != math.Trunc(value) {
			return fmt.Errorf("manufacture: invalid cactus spine detail %s", detail)
		}
	}
	return nil
}
