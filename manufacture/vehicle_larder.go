package manufacture

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// What a ship's larder and cellar are stowed with, as parts of a vehicle. The
// larder package makes the things; what is here puts them where a file says.

// vehicleStowed is how a row of copies has been put away by somebody, and
// used since: no two face quite one way, and some are half gone.
type vehicleStowed struct {
	// TurnDeg is how far each may be turned, either way.
	TurnDeg float64 `yaml:"turn-deg"`
	// Back is how far each may be pushed back from the front, in metres.
	Back float64 `yaml:"back"`
	// Full are how full vessels are, one after another and round again.
	Full []float64 `yaml:"full"`
	// Gone are the copies that are not there, counted from nought.
	Gone []int `yaml:"gone"`
	// Sorts is how many different fillings there are of one thing, in this row
	// and any other. Nought is two. It takes few: each jar's is turned its own
	// way round, so that a different side of it is to the front.
	Sorts int `yaml:"sorts"`
}

// vehicleRow is a number of copies and the step from one to the next.
type vehicleRow struct {
	Count int        `yaml:"count"`
	Step  [3]float64 `yaml:"step"`
}

// checkRows refuses rows of too many or of none.
func (spec vehiclePartSpec) checkRows() error {
	const most, limit = 1024, 100 // copies, and metres
	if spec.On != nil && len(spec.Rows) > 0 {
		return fmt.Errorf("on a skin a part has repeat and step, not rows")
	}
	for _, one := range spec.Rows {
		if one.Count < 1 || one.Count > most ||
			!vehicleValues(one.Step[:], limit) {
			return fmt.Errorf("rows are each a count, from 1, and a step")
		}
	}
	if spec.copies() > most {
		return fmt.Errorf("repeat and rows make %d copies; %d is the most",
			spec.copies(), most)
	}
	return nil
}

// copies is how many of the part there are on one hand.
func (spec vehiclePartSpec) copies() int {
	all := max(1, spec.Repeat)
	for _, one := range spec.Rows {
		all *= one.Count
	}
	return all
}

// strides is how far a copy is from the first: its repeat's steps first, then
// each row's.
func (spec vehiclePartSpec) strides(index int) [3]float64 {
	var off [3]float64
	step := func(count int, by [3]float64) {
		for axis := range off {
			off[axis] += float64(index%count) * by[axis]
		}
		index /= count
	}
	step(max(1, spec.Repeat), spec.Step)
	for _, one := range spec.Rows {
		step(one.Count, one.Step)
	}
	return off
}

// errStowed is a row that cannot be stowed as it says.
var errStowed = errors.New("stowed is for a vessel or a ware that repeats: " +
	"turn-deg up to 180, back under half a metre, full only for a vessel, " +
	"and up to 16 sorts")

// checkStowed refuses what a row cannot be.
func (spec vehiclePartSpec) checkStowed() error {
	by := spec.Stowed
	if by == nil {
		return nil
	}
	const turn, back, sorts = 180, .5, 16
	if spec.Shape != "vessel" && spec.Shape != "ware" || spec.copies() < 2 ||
		!(by.TurnDeg >= 0 && by.TurnDeg <= turn) ||
		!(by.Back >= 0 && by.Back <= back) || by.Sorts < 0 ||
		by.Sorts > sorts || len(by.Full) > 0 && spec.Shape != "vessel" {
		return fmt.Errorf("%q: %w", spec.Name, errStowed)
	}
	for _, full := range by.Full {
		vessel := *spec.Vessel
		vessel.Full = full
		if _, _, _, err := vessel.read(); err != nil {
			return fmt.Errorf("%q: %w", spec.Name, err)
		}
	}
	return nil
}

// put is a copy as it was put away: what it is, and where it stands.
func (by vehicleStowed) put(spec vehiclePartSpec, at maths.Subspace,
	index int) (vehiclePartSpec, maths.Subspace) {
	const usual = 2
	sorts := by.Sorts
	if sorts == 0 {
		sorts = usual
	}
	draw := func(which int64) float64 {
		return noise.Hash2(spec.Seed+5, int64(index), which)
	}
	turn := by.TurnDeg * maths.Degree * (2*draw(1) - 1)
	back := maths.V(0, 0, -by.Back*draw(2))
	stood := maths.NewSubspace(back, maths.Rotation(maths.YAxis, turn), 1)
	if len(by.Full) > 0 {
		vessel := *spec.Vessel
		vessel.Full = by.Full[index%len(by.Full)]
		spec.Vessel = &vessel
	}
	spec.turnedBy = fullTurn * draw(3)
	// the same few seeds for every row, so that rows share what they hold
	spec.Seed = 1 + uint64(index%sorts)*1009
	return spec, stood.Within(at)
}

// provisioned is what a ware holds: something dry out of the larder's own
// book, or what a jar could hold too.
func provisioned(holds string) (larder.Contents, error) {
	if dry, known := larder.Provision(holds); known {
		return dry, nil
	}
	inside, err := contained(holds)
	if err != nil {
		err = fmt.Errorf("%w; dry, there is %s", err,
			strings.Join(larder.Provisions(), ", "))
	}
	return inside, err
}

// checkStowage is the box of a ware, a rope, a cradle or a bar, or what is
// wrong with it.
func (spec vehiclePartSpec) checkStowage() (maths.Box, error) {
	missing := fmt.Errorf("shape %s wants its own %s: block, and a cradle its "+
		"vessel: too", spec.Shape, spec.Shape)
	var box maths.Box
	var err error
	switch {
	case spec.Shape == "ware" && spec.Ware != nil:
		if box, err = spec.Ware.Box(); err == nil {
			_, err = provisioned(spec.Ware.Holds)
		}
	case spec.Shape == "rope" && spec.Rope != nil:
		box, err = spec.Rope.Box()
	case spec.Shape == "stay-bar" && spec.StayBar != nil:
		box, err = spec.StayBar.Box(), spec.StayBar.Check()
	case spec.Shape == "cradle" && spec.Cradle != nil && spec.Vessel != nil:
		box, err = spec.checkCradle()
	default:
		return box, missing
	}
	if err != nil {
		return box, fmt.Errorf("%q: %w", spec.Name, err)
	}
	return box, nil
}

// stowage draws one of them.
func (spec vehiclePartSpec) stowage(b *showcaseBuild) error {
	var made []thing.Thing
	var err error
	switch spec.Shape {
	case "ware":
		inside, known := provisioned(spec.Ware.Holds)
		if known != nil {
			return known
		}
		if b.kept == nil {
			b.kept = newLarderStore()
		}
		made, err = b.kept.things(spec.Ware.Alike(spec.Seed),
			func() ([]thing.Thing, error) {
				return spec.Ware.Make(inside, spec.Seed)
			})
	case "rope":
		made, err = spec.Rope.Make(spec.Seed)
	case "stay-bar":
		made, err = spec.StayBar.Make(b.object.dressed[showcasePolishedBrass])
	default:
		return spec.cradled(b)
	}
	b.object.native = append(b.object.native, made...)
	return err
}

// chocks are where a lying bottle is held: a third of the way up its belly,
// and up its neck, short of the lip.
func (form vesselForm) chocks() []larder.Chock {
	const belly, neck = .30, .885
	at := func(share float64) larder.Chock {
		up := share * form.high()
		return larder.Chock{Along: up, Radius: form.out(up)}
	}
	return []larder.Chock{at(belly), at(neck)}
}

// checkCradle is the box of a bottle in its cradle.
func (spec vehiclePartSpec) checkCradle() (maths.Box, error) {
	if !spec.Vessel.Lying {
		return maths.Box{}, fmt.Errorf("%w: a cradle holds a bottle that is "+
			"lying: true", errVessel)
	}
	box, err := spec.checkVessel()
	if err != nil {
		return maths.Box{}, err
	}
	form, _, _, err := spec.Vessel.read()
	if err != nil {
		return maths.Box{}, err
	}
	const least = .003 // the leather
	for _, one := range form.chocks() {
		if !(spec.Cradle.Foot > one.Radius+least) {
			return maths.Box{}, fmt.Errorf("%w: its foot has to be over "+
				"%.3f m under the bottle's middle", errVessel,
				one.Radius+least)
		}
	}
	return maths.NewBox(maths.V(box.Min.X,
		min(-spec.Cradle.Foot, box.Min.X), 0),
		maths.V(box.Max.X, box.Max.X, box.Max.Y)), nil
}

// cradled is a bottle lying along z, its foot at nought, and its chocks.
func (spec vehiclePartSpec) cradled(b *showcaseBuild) error {
	form, _, _, err := spec.Vessel.read()
	if err != nil {
		return err
	}
	made, err := spec.Cradle.Make(form.chocks(), spec.Seed)
	if err != nil {
		return err
	}
	b.object.native = append(b.object.native, made...)
	natives, parts := len(b.object.native), len(b.object.parts)
	if err := spec.vessel(b); err != nil {
		return err
	}
	down := maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.XAxis, math.Pi/2), 1)
	for i := natives; i < len(b.object.native); i++ {
		b.object.native[i].Motion = thing.PlaceMotion(
			b.object.native[i].Motion, down)
	}
	for i := parts; i < len(b.object.parts); i++ {
		b.object.parts[i].space = b.object.parts[i].space.Within(down)
	}
	return nil
}
