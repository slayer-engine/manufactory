package cities

import (
	_ "embed"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/maths"
)

// Scavenged is a way of building whose units are whole things that
// something else already makes: a boat, a motorhome, a ger. Nothing in it
// is designed as a whole. A cluster is the largest of its parts, which is
// its core, and the rest, each docked against what is already there and
// lashed to the part it touches, the way a people with a few hulls and a
// need for room might tie them together.
//
// This is version 1, in orbit, where nothing rests on anything. Each part
// docks to the cluster from a direction drawn by the seed, as close to the
// cluster's centre of mass as it fits, which is where it first meets the
// cluster as it slides in.
//
// Parts are boxes to one another: two parts never overlap in their boxes.
// Every part after the core is joined to the part it touches by a tether,
// a thin prism between their nearest faces; the two are a little apart, by
// the tether's length, so that the tether shows.
//
// A part's mass is the volume it encloses, and its room is some share of
// that volume, from which the cluster says how many people it holds and
// how crowded that is. Wear, dents, bending and water are not in version 1.
//
// Every number is in scavenged.yaml and the kinds the parts are drawn from
// are in scavenged-parts.yaml. The manufactory makes the parts and puts them
// where this package says; this package knows only their boxes and volumes.

//go:embed scavenged-parts.yaml
var scavengedParts []byte

// RoleLashing is the tether that joins two parts.
const RoleLashing Role = "lashing"

// parallel is how near to zero a component of a direction is to be
// taken as no motion along that axis.
const parallel = 1e-12

// Piece is what accretion needs of one part: its name, its box in its own
// space, and the volume it encloses, which is its mass.
type Piece struct {
	Name   string
	Box    maths.Box
	Volume float64
}

// At is the piece's box when its own origin stands at an offset.
func (piece Piece) At(offset maths.Vec) maths.Box {
	return maths.Box{Min: piece.Box.Min.Add(offset),
		Max: piece.Box.Max.Add(offset)}
}

// Lashing is the tether between two parts: how far apart they stand, which
// is how long it is, and how thick it is, both in metres.
type Lashing struct{ Gap, Diameter float64 }

// Interior is how room is made from volume: the share of a part's enclosed
// volume that people use, the height of one storey, and the floor each
// person has.
type Interior struct{ Share, Storey, PerPerson float64 }

// Plan is everything a scavenged cluster takes from data: how many parts,
// the size range of a part drawn from any kind, how many tries a draw
// has, the kinds to draw from instead if the data names any, and the
// tether and the interior.
type Plan struct {
	Count                     int
	SizeLeast, SizeMost       float64
	DrawTries, DirectionTries int
	Kinds                     []string
	Lashing                   Lashing
	Interior                  Interior
}

// Occupancy is how many people an enclosed volume holds and how much
// floor that is.
type Occupancy struct{ Volume, FloorArea, Occupants float64 }

// Density is the occupants a cubic metre of enclosed volume holds.
func (occupancy Occupancy) Density() float64 {
	return occupancy.Occupants / occupancy.Volume
}

// String is the occupancy in a line, for a report.
func (occupancy Occupancy) String() string {
	return fmt.Sprintf("%.0f m^3 enclosed, %.0f m^2 of floor, %.1f people, "+
		"%.4f people a m^3", occupancy.Volume, occupancy.FloorArea,
		occupancy.Occupants, occupancy.Density())
}

// Join is one part of a cluster: which piece it is, where its own origin
// stands in the cluster, which earlier piece it touches and the tether
// that joins them. The core touches nothing and has no tether.
type Join struct {
	Piece  int
	Offset maths.Vec
	To     int
	Tie    Rendered
}

// Cluster is pieces docked: the joins in the order they were made, the
// core first, and the centre of mass and the enclosed volume of the lot.
type Cluster struct {
	Joins  []Join
	Centre maths.Vec
	Volume float64
}

// Lashings are the tethers, one for every part after the core, in order.
func (cluster Cluster) Lashings() []Rendered {
	var ties []Rendered
	for _, join := range cluster.Joins {
		if join.Tie.Mesh != nil {
			ties = append(ties, join.Tie)
		}
	}
	return ties
}

// SignedVolume is the volume of the triangles' solid by the divergence
// theorem, summed about the origin: positive for faces wound outward and
// negative for faces wound inward.
func SignedVolume(triangles []Triangle) float64 {
	var sum float64
	for _, triangle := range triangles {
		sum += triangle[0].Dot(triangle[1].Cross(triangle[2])) / signedSixth
	}
	return sum
}

// signedSixth is six, the factor between a triple product and the volume
// of the tetrahedron it spans from the origin.
const signedSixth = 6

// EnclosedVolume is the volume a mesh encloses. A mesh wound inward has a
// negative volume and one that encloses nothing has none, and both are
// refused.
func EnclosedVolume(mesh *Mesh) (float64, error) {
	volume := SignedVolume(mesh.Triangles)
	if !(volume > 0) {
		return 0, fmt.Errorf("cities: mesh %q encloses %v, so it is wound "+
			"inward or encloses nothing", mesh.Name, volume)
	}
	return volume, nil
}

// Occupancy is the people a volume holds: its usable share, over a
// storey, is floor, and floor over what each has is people.
func (interior Interior) Occupancy(volume float64) Occupancy {
	floor := volume * interior.Share / interior.Storey
	return Occupancy{Volume: volume, FloorArea: floor,
		Occupants: floor / interior.PerPerson}
}

// Scavenged is the plan the data gives, or why it does not.
func Scavenged() (Plan, error) {
	reader := &choiceReader{}
	plan := Plan{Count: reader.whole("scavenged-part-count"),
		SizeLeast:      reader.of("scavenged-size-least"),
		SizeMost:       reader.of("scavenged-size-most"),
		DrawTries:      reader.whole("scavenged-draw-tries"),
		DirectionTries: reader.whole("scavenged-direction-tries"),
		Lashing: Lashing{Gap: reader.of("scavenged-lashing-gap"),
			Diameter: reader.of("scavenged-lashing-diameter")},
		Interior: Interior{Share: reader.of("scavenged-usable-share"),
			Storey:    reader.of("scavenged-storey-height"),
			PerPerson: reader.of("scavenged-floor-per-person")}}
	if reader.trouble != nil {
		return Plan{}, reader.trouble
	}
	var listed struct {
		Kinds []string `yaml:"kinds"`
	}
	if err := yamlfile.Read("scavenged-parts.yaml", scavengedParts,
		&listed); err != nil {
		return Plan{}, err
	}
	plan.Kinds = listed.Kinds
	return plan, plan.sound()
}

// sound refuses a plan that cannot make a cluster: no parts, a size range
// that is not one, or a tether or an interior of no size.
func (plan Plan) sound() error {
	switch {
	case plan.Count < 1 || plan.DrawTries < 1 || plan.DirectionTries < 1:
		return fmt.Errorf("cities: a cluster needs a part and a try at "+
			"each draw, not %+v", plan)
	case !(plan.SizeLeast > 0 && plan.SizeMost >= plan.SizeLeast):
		return fmt.Errorf("cities: a part's size runs from %v to %v, "+
			"which is no range", plan.SizeLeast, plan.SizeMost)
	case !(plan.Lashing.Gap > 0 && plan.Lashing.Diameter > 0):
		return fmt.Errorf("cities: a tether has a length and a thickness, "+
			"not %+v", plan.Lashing)
	case !(plan.Interior.Share > 0 && plan.Interior.Share <= 1 &&
		plan.Interior.Storey > 0 && plan.Interior.PerPerson > 0):
		return fmt.Errorf("cities: an interior is a share of a volume, a "+
			"storey and a floor a person, not %+v", plan.Interior)
	}
	return nil
}

// components is a vector as its three components, so an axis can be a
// number.
func components(point maths.Vec) [3]float64 {
	return [3]float64{point.X, point.Y, point.Z}
}

// vector is three components as a vector.
func vector(of [3]float64) maths.Vec { return maths.V(of[0], of[1], of[2]) }

// centreOf and halfOf are the middle of a box and half its size, by axis.
func centreOf(box maths.Box) [3]float64 {
	return components(box.Min.Add(box.Max).Scale(0.5))
}

// halfOf is half the size of a box, by axis.
func halfOf(box maths.Box) [3]float64 {
	return components(box.Max.Sub(box.Min).Scale(0.5))
}

// Overlap is whether the insides of two boxes meet, by more than a
// tolerance of the same unit as the boxes'.
func Overlap(first, second maths.Box, tolerance float64) bool {
	low, high := components(first.Min), components(first.Max)
	other, otherHigh := components(second.Min), components(second.Max)
	for axis := range low {
		if math.Min(high[axis], otherHigh[axis])-
			math.Max(low[axis], other[axis]) <= tolerance {
			return false
		}
	}
	return true
}

// docking is the state of a cluster as it is built: the boxes of what is
// placed, whose they are, the centre of mass and the mass so far, and the
// draws that choose directions.
type docking struct {
	plan   Plan
	pieces []Piece
	tether Rendered
	rng    *rand.Rand
	boxes  []maths.Box
	owners []int
	centre [3]float64
	mass   float64
}

// contact is where a sliding piece first meets the cluster: how far along
// its direction, the box it meets and the axis it meets it across.
type contact struct {
	along float64
	with  int
	axis  int
}

// direction is a direction drawn evenly over a sphere: its height from
// minus one to one, and its turn about the vertical a whole circle.
func direction(rng *rand.Rand) maths.Vec {
	up := 2*rng.Float64() - 1
	round := fullTurn * rng.Float64()
	flat := math.Sqrt(1 - up*up)
	return maths.V(flat*math.Cos(round), up, flat*math.Sin(round))
}

// passes is how far along a heading, from a point, a box of the given half
// sizes first leaves another box that is a given way off, which is where it
// stops overlapping that box on its way in, and across which axis. The
// room is the other box's middle less the point, and the sums are the two
// boxes' halves and the gap, by axis. It says false when the two never
// overlap along the heading.
func passes(heading, away, sums [3]float64) (leaves float64, axis int,
	hits bool,
) {
	low, high, last := math.Inf(-1), math.Inf(1), -1
	for each := range heading {
		if math.Abs(heading[each]) < parallel {
			if math.Abs(away[each]) >= sums[each] {
				return 0, 0, false
			}
			continue
		}
		first := (away[each] - sums[each]) / heading[each]
		second := (away[each] + sums[each]) / heading[each]
		low = math.Max(low, math.Min(first, second))
		if far := math.Max(first, second); far < high {
			high, last = far, each
		}
	}
	return high, last, last >= 0 && low < high
}

// slide is where a piece, sliding in along a way to the centre of mass,
// first meets the cluster: where it comes to rest on the farthest box it
// passes through. It says false when it misses the whole cluster.
func (dock *docking) slide(piece Piece, way maths.Vec) (contact, bool) {
	heading, own := components(way), halfOf(piece.Box)
	found := contact{along: math.Inf(-1)}
	for index, box := range dock.boxes {
		away, half := centreOf(box), halfOf(box)
		var sums [3]float64
		for each := range sums {
			away[each] -= dock.centre[each]
			sums[each] = own[each] + half[each]
		}
		leaves, axis, hits := passes(heading, away, sums)
		if hits && leaves > found.along {
			found = contact{along: leaves, with: index, axis: axis}
		}
	}
	return found, found.along >= 0
}

// yTo is the turn that takes a prism's own up, its y axis, along one axis
// of the cluster, either way.
func yTo(axis int, sign float64) maths.Orientation {
	switch axis {
	case 0:
		return maths.Rotation(maths.ZAxis, -sign*quarterTurn)
	case 2:
		return maths.Rotation(maths.XAxis, sign*quarterTurn)
	}
	if sign < 0 {
		return maths.Rotation(maths.XAxis, 2*quarterTurn)
	}
	return maths.Identity
}

// tie is the tether between a new box and the box it met, across the axis
// they met on: from the met box's face to the new one's, at the middle of
// where the two overlap in the other two axes.
func (dock *docking) tie(placed maths.Box, met contact) Rendered {
	other, own := dock.boxes[met.with], centreOf(placed)
	at := centreOf(other)
	sign := math.Copysign(1, own[met.axis]-at[met.axis])
	start := at
	start[met.axis] += sign * halfOf(other)[met.axis]
	for axis := range start {
		if axis != met.axis {
			low := math.Max(components(placed.Min)[axis],
				components(other.Min)[axis])
			high := math.Min(components(placed.Max)[axis],
				components(other.Max)[axis])
			start[axis] = (low + high) / 2
		}
	}
	tie := dock.tether
	tie.Place = maths.NewSubspace(vector(start), yTo(met.axis, sign), 0)
	return tie
}

// adopt keeps a placed piece: its box, whose it is, and the centre of
// mass with its volume added in, at its box's middle.
func (dock *docking) adopt(index int, placed maths.Box) {
	middle, mass := centreOf(placed), dock.pieces[index].Volume
	for axis := range dock.centre {
		dock.centre[axis] = (dock.centre[axis]*dock.mass +
			middle[axis]*mass) / (dock.mass + mass)
	}
	dock.mass += mass
	dock.boxes = append(dock.boxes, placed)
	dock.owners = append(dock.owners, index)
}

// crowded is whether a box overlaps any box already placed.
func (dock *docking) crowded(placed maths.Box) bool {
	for _, box := range dock.boxes {
		if Overlap(placed, box, 0) {
			return true
		}
	}
	return false
}

// join docks a piece to the cluster: from the first direction the seed
// draws that meets it and leaves it clear, as close to the centre of mass
// as it fits, and the length of a tether off the part it meets, so the
// tether can be seen. The first piece is the core and is left where it was
// made.
func (dock *docking) join(index int) (Join, error) {
	piece := dock.pieces[index]
	if len(dock.boxes) == 0 {
		dock.adopt(index, piece.Box)
		return Join{Piece: index, To: -1}, nil
	}
	for range dock.plan.DirectionTries {
		way := direction(dock.rng)
		met, hit := dock.slide(piece, way)
		if !hit {
			continue
		}
		middle := components(way.Scale(met.along))
		for axis := range middle {
			middle[axis] += dock.centre[axis]
		}
		away := math.Copysign(1, middle[met.axis]-
			centreOf(dock.boxes[met.with])[met.axis])
		middle[met.axis] += away * dock.plan.Lashing.Gap
		offset := vector(middle).Sub(vector(centreOf(piece.Box)))
		placed := piece.At(offset)
		if dock.crowded(placed) {
			continue
		}
		tie := dock.tie(placed, met)
		owner := dock.owners[met.with]
		dock.adopt(index, placed)
		return Join{Piece: index, Offset: offset, To: owner, Tie: tie}, nil
	}
	return Join{}, fmt.Errorf("cities: %s met the cluster from none of %d "+
		"directions", piece.Name, dock.plan.DirectionTries)
}

// tether is the one tether every join shares: a prism the length of the
// gap, of the diameter, in the lashing role.
func (plan Plan) tether(level Detail) (Rendered, error) {
	round := Circle{Radius: plan.Lashing.Diameter / 2}
	mesh, err := Prism{Bottom: round, Top: round,
		Height: plan.Lashing.Gap}.Mesh(level)
	if err != nil {
		return Rendered{}, err
	}
	material, err := Material(RoleLashing)
	if err != nil {
		return Rendered{}, err
	}
	mesh.Name = string(RoleLashing)
	return Rendered{Mesh: mesh, Material: material}, nil
}

// order is the pieces in the order they dock: the one of the most volume
// first, the core, and the rest in the order they were drawn.
func order(pieces []Piece) []int {
	core := 0
	for index, piece := range pieces {
		if piece.Volume > pieces[core].Volume {
			core = index
		}
	}
	docked := []int{core}
	for index := range pieces {
		if index != core {
			docked = append(docked, index)
		}
	}
	return docked
}

// Accrete docks pieces into a cluster: the largest by volume is the core
// at the origin, and each next piece, in the order drawn, is placed
// touching the cluster, a tether's length from the part it meets and
// overlapping no part, from a direction the seed draws, as near the
// centre of mass as it fits. It refuses an empty list of pieces, and a
// piece that encloses nothing or has no box.
func Accrete(plan Plan, pieces []Piece, seed Seed, level Detail) (Cluster,
	error,
) {
	if len(pieces) == 0 {
		return Cluster{}, fmt.Errorf("cities: a cluster needs a piece")
	}
	for _, piece := range pieces {
		size := piece.Box.Max.Sub(piece.Box.Min)
		if !(piece.Volume > 0 && size.X > 0 && size.Y > 0 && size.Z > 0) {
			return Cluster{}, fmt.Errorf("cities: %s needs a volume and a "+
				"box to be a part, not %v in %v", piece.Name, piece.Volume,
				piece.Box)
		}
	}
	tether, err := plan.tether(level)
	if err != nil {
		return Cluster{}, err
	}
	dock := &docking{plan: plan, pieces: pieces, tether: tether,
		rng: rand.New(rand.NewPCG(uint64(seed), 3))}
	var cluster Cluster
	for _, index := range order(pieces) {
		join, err := dock.join(index)
		if err != nil {
			return Cluster{}, err
		}
		cluster.Joins = append(cluster.Joins, join)
		cluster.Volume += pieces[index].Volume
	}
	cluster.Centre = vector(dock.centre)
	return cluster, nil
}
