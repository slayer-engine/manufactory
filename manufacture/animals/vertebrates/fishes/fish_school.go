package fishes

import (
	"math"
	"sort"
	"time"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/manufactory/manufacture/branching"
)

// A school: many fish of one species, packed as the row says schools
// pack, about one fish to a cube of body length, each heading near the
// school's heading.
//
// The school is a rounded body of fish three parts
// long to two wide to one high, as the row gives it. Only a few fish are
// made, each its own size, markings and phase of the stroke; every fish
// of the school is one of those, placed, a little larger or smaller. The
// meshes are shared, so the made geometry does not grow with the count;
// what grows is one placement a fish in each shared group.

// How the school is laid out and swims. Picked.
const (
	fishSchoolSwimming = 7   // defined: separate seeded draws for motion
	fishPlacing        = 6   // defined: the seed's place for the school
	fishSchoolSize     = .08 // picked: a fish's size, of its made one
	fishSchoolGrow     = 1.1 // picked: the school's growth, to fit all
)

// buildSchool makes one ordered set of shared mesh groups per variant.
func (row *Recipe) buildSchool(from branching.Seed, at time.Duration) (Result, error) {
	plan := fishPlan{name: row.name, species: row.profile, from: from}
	variants := plan.whole("school-variants")
	layoutTime := time.Duration(0)
	if row.options.SchoolMotion {
		layoutTime = at
	}
	places := plan.schoolPlaces(row.options.School, layoutTime)
	count := min(variants, len(places))
	var cached []*fishBody
	if row.options.VoxelSculpt {
		var err error
		cached, err = row.voxelBodies(from, count)
		if err != nil {
			return Result{}, err
		}
	}
	made := Result{}
	for v := 0; v < count; v++ {
		var mine []maths.Subspace
		for i := v; i < len(places); i += variants {
			mine = append(mine, places[i])
		}
		var body *fishBody
		if cached != nil {
			body = cached[v]
		} else {
			var err error
			body, err = buildFish(fishPlan{name: row.name, species: row.profile, from: from.Sprout(growing, v)})
			if err != nil {
				return Result{}, err
			}
		}
		parts, err := body.posed(body.strokeAt(body.plan.figure("amplitude"), at), false)
		if err != nil {
			return Result{}, err
		}
		looks := body.looks()
		for _, part := range parts {
			prototype, err := part.meshed(false)
			if err != nil {
				return Result{}, err
			}
			members := make([]shape.MeshMember, len(mine))
			for k, place := range mine {
				members[k] = shape.MeshMember{Mesh: prototype, Space: place}
			}
			group, err := shape.NewMeshGroup(members)
			if err != nil {
				return Result{}, err
			}
			made.Groups = append(made.Groups, Group{Mesh: group, Material: looks[part.look]})
		}
	}
	return made, nil
}

// schoolPlaces is where each of count fish stands in the school, and
// which way it heads: the cells of a lattice a body length and a spacing
// apart that lie nearest the middle of the school's rounded body, each
// fish strayed in its cell and turned a little from the school's heading.
// A nonzero clock also samples the moving formation.
func (plan fishPlan) schoolPlaces(count int, at time.Duration) []maths.Subspace {
	row := plan.species.Figures["length"]
	cell := plan.figure("school-spacing") * (row.Least + row.Most) / 2
	cells := plan.schoolCells(count, cell)
	places := make([]maths.Subspace, count)
	seconds := at.Seconds()
	gain := maths.Smooth(0, .65, math.Abs(seconds))
	phase := 1.45*seconds + fishTurn*plan.from.Draw(fishSchoolSwimming, 0, 0)
	for i := range places {
		place := plan.schoolPlace(i, cells[i], cell)
		if gain > 0 {
			place = plan.swimSchoolPlace(i, place, cells[i], cell, seconds, phase, gain)
		}
		places[i] = place
	}
	return places
}

// schoolCells is the middles of the count lattice cells nearest the
// middle of the school, grown until there are as many as fish.
func (plan fishPlan) schoolCells(count int, cell float64) []maths.Vec {
	long, wide := plan.figure("school-long"), plan.figure("school-wide")
	high := plan.figure("school-high")
	volume := float64(count) * cell * cell * cell
	scale := math.Cbrt(volume * 3 / (4 * math.Pi * long * wide * high))
	axes := maths.V(long*scale, high*scale, wide*scale)
	cells := fishLattice(axes, cell)
	for len(cells) < count {
		axes = axes.Scale(fishSchoolGrow)
		cells = fishLattice(axes, cell)
	}
	sort.SliceStable(cells, func(a, b int) bool {
		return fishOutness(cells[a], axes) < fishOutness(cells[b], axes)
	})
	return cells[:count]
}

// fishOutness is how far out a point lies in an ellipsoid of half axes
// axes, squared: one on its surface.
func fishOutness(p, axes maths.Vec) float64 {
	x, y, z := p.X/axes.X, p.Y/axes.Y, p.Z/axes.Z
	return x*x + y*y + z*z
}

// fishLattice is the middles of the cells, cell apart, inside the
// ellipsoid of half axes axes.
func fishLattice(axes maths.Vec, cell float64) []maths.Vec {
	var cells []maths.Vec
	steps := func(half float64) int { return int(math.Ceil(half / cell)) }
	for i := -steps(axes.X); i <= steps(axes.X); i++ {
		for j := -steps(axes.Y); j <= steps(axes.Y); j++ {
			for k := -steps(axes.Z); k <= steps(axes.Z); k++ {
				p := maths.V(float64(i), float64(j), float64(k)).Scale(cell)
				if fishOutness(p, axes) <= 1 {
					cells = append(cells, p)
				}
			}
		}
	}
	return cells
}

// schoolPlace is fish i's place in its cell: strayed by the school's
// scatter, turned from the heading by up to the school's heading figure
// across and half that up and down, and sized a little from its made fish.
func (plan fishPlan) schoolPlace(i int, middle maths.Vec,
	cell float64) maths.Subspace {
	from := plan.from
	stray := plan.figure("school-scatter") * cell
	at := middle.Add(maths.V(from.Swing(fishPlacing, i, 0),
		from.Swing(fishPlacing, i, 1), from.Swing(fishPlacing, i, 2)).
		Scale(stray))
	heading := plan.figure("school-heading") * math.Pi / 180
	yaw := heading * from.Swing(fishPlacing, i, 3)
	pitch := heading / 2 * from.Swing(fishPlacing, i, 4)
	turn := maths.About(maths.YAxis, yaw).Then(maths.About(maths.ZAxis, pitch))
	size := 1 + fishSchoolSize*from.Swing(fishPlacing, i, 5)
	return maths.NewSubspace(at, turn, size)
}

// swimSchoolPlace bends the formation from front to rear. The wave is
// measured relative to the centre so it does not replace the world route.
// Each fish also weaves within a small fraction of the school spacing.
func (plan fishPlan) swimSchoolPlace(index int, place maths.Subspace, middle maths.Vec,
	cell, seconds, phase, gain float64) maths.Subspace {
	rest := place.Origin
	turn, turnCos := math.Sincos(phase + .64*rest.X/cell)
	centreTurn, centreCos := math.Sincos(phase)
	swell, swellCos := math.Sincos(.57 * phase)
	rate := .95 + .50*plan.from.Draw(fishSchoolSwimming, index, 2)
	wander, wanderCos := math.Sincos(rate*seconds + fishTurn*plan.from.Draw(fishSchoolSwimming, index, 1))

	// Fish already close to a cell edge have less room for extra weave.
	scattered := rest.Sub(middle)
	room := func(axis, travel float64) float64 {
		return min(travel*cell, max(0, .34*cell-math.Abs(axis)))
	}
	weave := maths.V(room(scattered.X, .08), room(scattered.Y, .06), room(scattered.Z, .08))
	bend := turn - centreTurn
	offset := maths.V(.045*rest.X*swell+weave.X*wanderCos,
		.055*rest.Y*swell+weave.Y*wander,
		.07*rest.Z*swell+.38*cell*bend+weave.Z*wander)
	place.Origin = rest.Add(offset.Scale(gain))

	// Aim into the formation's local travel, allowing forward cruise
	// to dominate individual weave. Bank around the fish's long axis.
	swellSpeed := .57 * 1.45 * swellCos
	forward := max(1.2*cell, 2.65*cell+.045*rest.X*swellSpeed-weave.X*rate*wander)
	rise := .055*rest.Y*swellSpeed + weave.Y*rate*wanderCos
	across := .07*rest.Z*swellSpeed + .38*cell*1.45*(turnCos-centreCos) + weave.Z*rate*wanderCos
	yaw := maths.About(maths.YAxis, -gain*math.Atan2(across, forward))
	pitch := maths.About(maths.ZAxis, gain*math.Atan2(rise, math.Hypot(forward, across)))
	bank := maths.About(maths.XAxis, gain*(-.18*bend-.055*wander))
	place.Orientation = yaw.Then(pitch).Then(bank).Then(place.Orientation)
	return place
}
