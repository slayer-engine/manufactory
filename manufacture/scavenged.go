package manufacture

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/janearc/slayer/manufacture/cities"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// scavengedKind is the name of the kind scavenged-cluster. A cluster is
// never a part of a cluster.
const scavengedKind = "scavenged-cluster"

// scavengedStream is the stream of draws a cluster takes its parts from,
// which no other use of its seed shares.
const scavengedStream = 7

// scavengedRow is the kind scavenged-cluster: whole things the manufactory
// already makes, joined where they touch, as package cities describes. It
// draws the parts, makes each, asks package cities where they dock and
// what lashes them, and gathers the lot into one good. It is made in orbit,
// where nothing settles.
type scavengedRow struct{}

// scavengedPart is a part drawn: the good made of its kind, and what
// accretion needs to know of it.
type scavengedPart struct {
	kind  string
	made  good
	piece cities.Piece
}

// scavenged is a cluster laid out: the plan it was drawn by, its parts as
// drawn, and where each docks.
type scavenged struct {
	plan    cities.Plan
	parts   []scavengedPart
	cluster cities.Cluster
}

// made is the cluster at the quick detail level.
func (row scavengedRow) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt is the cluster at the named detail level. It returns errGood when
// the seed is not made.
func (scavengedRow) madeAt(from seed, detail string) (good, error) {
	laid, err := laidOut(from, detail)
	if err != nil {
		return good{}, err
	}
	return laid.assembled()
}

// laidOut draws a cluster's parts from the seed and docks them. It
// returns errGood when the seed is not made.
func laidOut(from seed, detail string) (scavenged, error) {
	if !from.made() {
		return scavenged{}, errGood
	}
	plan, err := cities.Scavenged()
	if err != nil {
		return scavenged{}, err
	}
	rng := rand.New(rand.NewPCG(from.number, scavengedStream))
	laid := scavenged{plan: plan}
	var pieces []cities.Piece
	for range plan.Count {
		part, err := drawPart(plan, rng, detail)
		if err != nil {
			return scavenged{}, err
		}
		laid.parts = append(laid.parts, part)
		pieces = append(pieces, part.piece)
	}
	laid.cluster, err = cities.Accrete(plan, pieces,
		cities.Seed(from.number), cities.Detail(detail))
	return laid, err
}

// assembled is the cluster as one good: each part placed where it docks,
// and the tethers, all gathered.
func (laid scavenged) assembled() (good, error) {
	var goods []good
	for _, join := range laid.cluster.Joins {
		placed, err := laid.parts[join.Piece].made.placed(
			maths.NewSubspace(join.Offset, maths.Identity, 1))
		if err != nil {
			return good{}, err
		}
		goods = append(goods, placed)
	}
	if ties := laid.cluster.Lashings(); len(ties) > 0 {
		lashed, err := goodOfRendered(ties)
		if err != nil {
			return good{}, err
		}
		goods = append(goods, lashed)
	}
	return gather(goods...)
}

// report is what the cluster holds: its parts by kind, the volume they
// enclose and the people that makes room for.
func (laid scavenged) report() string {
	kinds := make([]string, len(laid.parts))
	for index, part := range laid.parts {
		kinds[index] = part.kind
	}
	return fmt.Sprintf("%d parts %v: %v", len(kinds), kinds,
		laid.plan.Interior.Occupancy(laid.cluster.Volume))
}

// drawPart draws one part: a kind, by the plan's list or from the whole
// catalogue, and a seed for it, and makes it. A kind drawn from the
// catalogue is tried again if it cannot be made or does not fit the size
// range; one the list names must be made. It says so if no kind fits in
// the tries the plan allows.
func drawPart(plan cities.Plan, rng *rand.Rand, detail string,
) (scavengedPart, error) {
	for range plan.DrawTries {
		name := drawKind(plan, rng)
		part, err := partOf(name, rng.Uint64(), detail)
		if len(plan.Kinds) > 0 {
			return part, err
		}
		if err == nil && fitsSize(plan, part.piece) {
			return part, nil
		}
	}
	return scavengedPart{}, fmt.Errorf("manufacture: no kind of a size "+
		"from %v to %v m was made in %d draws", plan.SizeLeast,
		plan.SizeMost, plan.DrawTries)
}

// drawKind is a kind name drawn from the plan's list if it has one, and
// otherwise from the catalogue, less the cluster itself.
func drawKind(plan cities.Plan, rng *rand.Rand) string {
	if len(plan.Kinds) > 0 {
		return plan.Kinds[rng.IntN(len(plan.Kinds))]
	}
	var names []string
	for _, name := range kindNames() {
		if name != scavengedKind {
			names = append(names, name)
		}
	}
	return names[rng.IntN(len(names))]
}

// fitsSize is whether the largest dimension of a piece is in the plan's
// size range.
func fitsSize(plan cities.Plan, piece cities.Piece) bool {
	size := piece.Box.Max.Sub(piece.Box.Min)
	largest := math.Max(size.X, math.Max(size.Y, size.Z))
	return largest >= plan.SizeLeast && largest <= plan.SizeMost
}

// partOf is one of a kind made from a number at a detail level, as a
// part: its box, and the volume it encloses. A part that encloses nothing
// cannot be lived in or weighed, and is refused.
func partOf(name string, number uint64, detail string) (scavengedPart,
	error,
) {
	if name == scavengedKind {
		return scavengedPart{}, fmt.Errorf("manufacture: a cluster is not "+
			"a part of a cluster, and %s was drawn", name)
	}
	row, err := kindNamed(name)
	if err != nil {
		return scavengedPart{}, err
	}
	made, err := MakeWithComplexity(row, sow(number), detail)
	if err != nil {
		return scavengedPart{}, fmt.Errorf("manufacture: part %s: %w", name,
			err)
	}
	volume := enclosedBy(made)
	if !(volume > 0) {
		return scavengedPart{}, fmt.Errorf("manufacture: part %s encloses "+
			"%v, which is nothing to live in", name, volume)
	}
	return scavengedPart{kind: name, made: made, piece: cities.Piece{
		Name: name, Box: made.Bounds(), Volume: volume}}, nil
}

// enclosedBy is the volume a good encloses: the signed volume of each of
// its parts' faces and of each member of its repeated meshes, summed. An
// open surface adds about nothing and a part wound inward takes away. The
// matters are summed in their order, so that the same good always has
// the same volume to the last digit.
func enclosedBy(made good) float64 {
	var total float64
	skins := made.skins()
	for _, of := range made.slots() {
		if group := made.groups[of]; group != nil {
			for _, member := range group.Members() {
				total += cities.SignedVolume(memberTriangles(member))
			}
			continue
		}
		triangles := make([]cities.Triangle, len(skins[of]))
		for index, each := range skins[of] {
			triangles[index] = cities.Triangle(each)
		}
		total += cities.SignedVolume(triangles)
	}
	return total
}

// memberTriangles is the faces of one member of a mesh group, in the
// space the group is in. A member that is not a triangle mesh has none.
func memberTriangles(member shape.MeshMember) []cities.Triangle {
	made, isMesh := member.Mesh.(*mesh.Mesh)
	if !isMesh {
		return nil
	}
	triangles := make([]cities.Triangle, made.FaceCount())
	for index := range triangles {
		first, second, third := made.Corners(index)
		triangles[index] = cities.Triangle{member.Space.Out(first),
			member.Space.Out(second), member.Space.Out(third)}
	}
	return triangles
}
