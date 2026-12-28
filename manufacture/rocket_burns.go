package manufacture

import (
	"cmp"
	_ "embed"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
)

//go:embed rocket_burns.yaml
var burnsRaw []byte

// burnRing is engines standing evenly round a bare foot.
type burnRing struct {
	Count          int
	At, Exit, Turn float64
}

// footBurn is what the feet of one column of a stack burn.
type footBurn struct {
	Propellant string
	Rings      []burnRing
}

// burnRow is how one kind burns.
type burnRow struct {
	Kind         string
	Main, Beside *footBurn
	Parts        *struct {
		Propellant string
		Names      []string
	}
	Lips *struct{ Propellant, Suffix string }
}

var burnRows = sync.OnceValues(func() (map[string]burnRow, error) {
	var read struct{ Burns []burnRow }
	if err := yamlfile.Read("rocket_burns.yaml", burnsRaw, &read); err != nil {
		return nil, err
	}
	rows := map[string]burnRow{}
	for _, row := range read.Burns {
		rows[row.Kind] = row
	}
	return rows, nil
})

// litNozzles is the exits that burn one propellant.
type litNozzles struct {
	propellant string
	exits      []NozzleExit
}

// firing is a kind with its engines lit.
type firing struct {
	row    burnRow
	base   Kind
	thrust Thrust
}

// Firing is the named thing with its engines lit: the same made thing,
// with a plume on every nozzle it has. The thrust's Propellant, when
// empty, is what rocket_burns.yaml says the thing burns. A Throttle of
// nought is the thing at rest. A thing with no row there cannot burn.
//
// The thing's size is unchanged. Its framing takes in the near plume,
// so that a camera that frames it sees the flame.
func Firing(name string, thrust Thrust) (Kind, error) {
	rows, err := burnRows()
	if err != nil {
		return Kind{}, err
	}
	row, found := rows[name]
	if !found {
		return Kind{}, fmt.Errorf("%w: %s has no engines to light",
			errRocketPlume, name)
	}
	base, err := KindNamed(name)
	if err != nil {
		return Kind{}, err
	}
	asked := thrust
	asked.Propellant = cmp.Or(asked.Propellant, "kerosene")
	if err := asked.check(); err != nil {
		return Kind{}, err
	}
	return Kind{name: name, how: firing{row: row, base: base,
		thrust: thrust}}, nil
}

// extent is the thing's own box: a plume does not make it bigger.
func (row firing) extent(from seed) (maths.Box, error) {
	return row.base.extent(from)
}

// seen is how much of the cold thing an eye sees.
func (row firing) seen(from seed, at maths.Subspace,
	by strategies.Eye) (strategies.Seen, error) {
	return row.base.seen(from, at, by)
}

// made is the thing lit, at the quick detail.
func (row firing) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt is the thing at a detail, with a plume on each of its nozzles.
func (row firing) madeAt(from seed, detail string) (good, error) {
	made, err := MakeWithComplexity(row.base, from, detail)
	if err != nil || row.thrust.Throttle == 0 {
		return made, err
	}
	groups, err := row.nozzles(made)
	if err != nil {
		return good{}, err
	}
	framing := made.Bounds()
	for index, group := range groups {
		thrust := row.thrust
		thrust.Propellant = cmp.Or(thrust.Propellant, group.propellant)
		thrust.Seed += from.number + uint64(index)
		volumes, err := RocketPlume(group.exits, thrust)
		if err != nil {
			return good{}, err
		}
		made.volumes = append(made.volumes, volumes...)
		// the near part of the plume is the first volume
		if len(volumes) > 0 {
			framing = enclosing(framing, transformed(
				volumes[0].Medium.Bounds(), volumes[0].Motion.At(0)))
		}
	}
	made.framing = &framing
	return made, nil
}

// nozzles finds the exits of a made thing, as its row says how.
func (row firing) nozzles(made good) ([]litNozzles, error) {
	var groups []litNozzles
	var err error
	switch {
	case row.row.Parts != nil:
		var exits []NozzleExit
		exits, err = partExits(row.base, row.row.Parts.Names)
		groups = []litNozzles{{row.row.Parts.Propellant, exits}}
	case row.row.Lips != nil:
		groups = []litNozzles{{row.row.Lips.Propellant,
			lipExits(made, row.row.Lips.Suffix)}}
	default:
		groups = footExits(made, row.row)
	}
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if len(group.exits) == 0 {
			return nil, fmt.Errorf("%w: no nozzle found on %s",
				errRocketPlume, row.row.Kind)
		}
	}
	return groups, nil
}

// exitOf is the exit of a nozzle whose surface fills a box and faces
// along one axis: the middle of the box's aft face, and the radius of
// the narrower way across it.
func exitOf(box maths.Box, aft maths.Vec) NozzleExit {
	middle := box.Min.Add(box.Max).Scale(.5)
	half := box.Max.Sub(box.Min).Scale(.5)
	across := [3]float64{half.X, half.Y, half.Z}
	along := [3]float64{math.Abs(aft.X), math.Abs(aft.Y), math.Abs(aft.Z)}
	radius := math.Inf(1)
	out := 0.0
	for axis := range across {
		out += along[axis] * across[axis]
		if along[axis] < .5 {
			radius = math.Min(radius, across[axis])
		}
	}
	return NozzleExit{At: middle.Add(aft.Scale(out)), Aft: aft,
		Radius: radius}
}

// partExits are the exits at the named parts of a vehicle, which face
// along their own +Z, aft.
func partExits(base Kind, names []string) ([]NozzleExit, error) {
	vehicle, ok := base.how.(*builtinVehicle)
	if !ok {
		return nil, fmt.Errorf("%w: %s is no vehicle", errRocketPlume,
			base.name)
	}
	profile, err := vehicle.load()
	if err != nil {
		return nil, err
	}
	var exits []NozzleExit
	for _, name := range names {
		before := len(exits)
		for _, item := range profile.parts {
			if item.spec.Name != name {
				continue
			}
			things, err := profile.solidThings(item)
			if err != nil {
				return nil, err
			}
			box := maths.EmptyBounds()
			for _, piece := range things {
				box = enclosing(box, transformed(piece.Shape.Bounds(),
					piece.Motion.At(0)))
			}
			exits = append(exits, exitOf(box,
				item.frame.Orientation.Out(maths.ZAxis)))
		}
		if len(exits) == before {
			return nil, fmt.Errorf("%w: %s has no part %s", errRocketPlume,
				base.name, name)
		}
	}
	return exits, nil
}

// lipExits are the exits at an assembly's named pieces, which face along
// their own +Z. The gas leaves inside the bell's wall.
func lipExits(made good, suffix string) []NozzleExit {
	var exits []NozzleExit
	for index, name := range made.called {
		if index >= len(made.native) || !strings.HasSuffix(name, suffix) {
			continue
		}
		piece := made.native[index]
		space := piece.Motion.At(0)
		exit := exitOf(transformed(piece.Shape.Bounds(), space),
			space.Orientation.Out(maths.ZAxis))
		exit.Radius *= 1 - bellWall
		exits = append(exits, exit)
	}
	return exits
}

// foot is the bottom of one part: its middle, its radius there, and
// whether it is a nozzle by name.
type foot struct {
	at     maths.Vec
	radius float64
	bell   bool
}

// feet are the lowest ring of each column of a thing's parts: of the
// parts over one spot of the ground, the lowest. A named bell or nozzle
// stands for whatever bare base is over it.
func feet(made good) []foot {
	var lowest []foot
	for _, piece := range made.parts {
		box := partBounds([]part{piece})
		middle := box.Min.Add(box.Max).Scale(.5)
		one := foot{at: maths.V(middle.X, box.Min.Y, middle.Z)}
		for _, triangle := range piece.skin() {
			for _, point := range triangle {
				if point.Y < box.Min.Y+1e-6 {
					one.radius = math.Max(one.radius, math.Hypot(
						point.X-middle.X, point.Z-middle.Z))
				}
			}
		}
		if look := made.dressed[piece.of]; look != nil {
			one.bell = strings.Contains(look.Name, "bell") ||
				strings.Contains(look.Name, "nozzle")
		}
		placed := false
		for index, other := range lowest {
			if math.Hypot(other.at.X-one.at.X, other.at.Z-one.at.Z) < 1e-3 {
				if one.at.Y < other.at.Y {
					lowest[index] = one
				}
				placed = true
				break
			}
		}
		if !placed {
			lowest = append(lowest, one)
		}
	}
	var kept []foot
	for _, one := range lowest {
		covered := false
		for _, other := range lowest {
			covered = covered || !one.bell && other.bell &&
				math.Hypot(other.at.X-one.at.X,
					other.at.Z-one.at.Z) < one.radius
		}
		if !covered {
			kept = append(kept, one)
		}
	}
	return kept
}

// builtNozzlePrefix begins the name of the look of a part that is a
// nozzle built as a thing of its own, its exit at its lowest.
const builtNozzlePrefix = "nozzle "

// builtNozzles are the exits of a thing's built nozzles that are burning
// at lift off: beside, those further from the axis than the widest thing
// on it, and main, the rest; and of each, only the lowest, so that an
// upper stage's engines stay cold.
func builtNozzles(made good) (main, beside []NozzleExit) {
	core := 0.0
	var all []foot
	for _, piece := range made.parts {
		box := partBounds([]part{piece})
		middle := box.Min.Add(box.Max).Scale(.5)
		half := (box.Max.X - box.Min.X) * .5
		look := made.dressed[piece.of]
		switch {
		case look != nil && strings.HasPrefix(look.Name, builtNozzlePrefix):
			all = append(all, foot{at: maths.V(middle.X, box.Min.Y, middle.Z),
				radius: half})
		case math.Hypot(middle.X, middle.Z) < 1e-3:
			core = math.Max(core, half)
		}
	}
	lowest := func(off bool) []NozzleExit {
		floor := math.Inf(1)
		for _, one := range all {
			if off == (math.Hypot(one.at.X, one.at.Z) > core) {
				floor = math.Min(floor, one.at.Y)
			}
		}
		var exits []NozzleExit
		for _, one := range all {
			if off == (math.Hypot(one.at.X, one.at.Z) > core) &&
				one.at.Y < floor+one.radius {
				exits = append(exits, NozzleExit{At: one.at,
					Aft: maths.V(0, -1, 0), Radius: one.radius})
			}
		}
		return exits
	}
	return lowest(false), lowest(true)
}

// footExits are the exits under a stack: main under the column on the
// axis, and beside under the rest.
func footExits(made good, row burnRow) []litNozzles {
	var main, beside litNozzles
	if row.Main != nil {
		main.propellant = row.Main.Propellant
	}
	if row.Beside != nil {
		beside.propellant = row.Beside.Propellant
	}
	var found []foot
	if built, off := builtNozzles(made); len(built)+len(off) > 0 {
		main.exits, beside.exits = built, off
	} else {
		found = feet(made)
	}
	// a bell off the axis belongs to the main column when nothing
	// stands beside it
	for _, one := range found {
		group, burn := &main, row.Main
		if row.Beside != nil && math.Hypot(one.at.X, one.at.Z) > 1e-3 {
			group, burn = &beside, row.Beside
		}
		if burn == nil {
			continue
		}
		if one.bell || len(burn.Rings) == 0 {
			group.exits = append(group.exits, NozzleExit{At: one.at,
				Aft: maths.V(0, -1, 0), Radius: one.radius})
			continue
		}
		for _, ring := range burn.Rings {
			for engine := range ring.Count {
				angle := ring.Turn*maths.Degree +
					2*math.Pi*float64(engine)/float64(ring.Count)
				out := ring.At * one.radius
				group.exits = append(group.exits, NozzleExit{
					At: one.at.Add(maths.V(out*math.Cos(angle), 0,
						out*math.Sin(angle))),
					Aft: maths.V(0, -1, 0), Radius: ring.Exit * one.radius})
			}
		}
	}
	groups := []litNozzles{}
	if row.Main != nil {
		groups = append(groups, main)
	}
	if row.Beside != nil {
		groups = append(groups, beside)
	}
	return groups
}
