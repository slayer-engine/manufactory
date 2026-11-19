package cities

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// clusterSeeds are the seeds each cluster test is tried with.
var clusterSeeds = []Seed{1, 2, 3, 17, 99}

// piecesOfBoxes is a dozen pieces of boxes of different sizes, centred on
// their own origins, each of the volume of its box.
func piecesOfBoxes() []Piece {
	var pieces []Piece
	for index := range 12 {
		width, height := 3+float64(index%4), 2+float64(index%3)
		depth := 4 + float64(index%5)
		pieces = append(pieces, Piece{Name: "box",
			Box: maths.Box{Min: maths.V(-width/2, -height/2, -depth/2),
				Max: maths.V(width/2, height/2, depth/2)},
			Volume: width * height * depth})
	}
	return pieces
}

// theCluster is the dozen boxes docked from a seed, with the plan the data
// gives, or the test's end.
func theCluster(t *testing.T, seed Seed) (Plan, []Piece, Cluster) {
	t.Helper()
	plan, err := Scavenged()
	if err != nil {
		t.Fatal(err)
	}
	pieces := piecesOfBoxes()
	cluster, err := Accrete(plan, pieces, seed, "quick")
	if err != nil {
		t.Fatal(err)
	}
	return plan, pieces, cluster
}

// separation is how far apart two boxes are, nought if they touch or
// overlap.
func separation(first, second maths.Box) float64 {
	low, high := components(first.Min), components(first.Max)
	other, otherHigh := components(second.Min), components(second.Max)
	var squares float64
	for axis := range low {
		apart := math.Max(other[axis]-high[axis], low[axis]-otherHigh[axis])
		squares += math.Pow(math.Max(apart, 0), 2)
	}
	return math.Sqrt(squares)
}

// boxOfPart is the box of a rendered part after it is placed.
func boxOfPart(one Rendered) maths.Box {
	low, high := reach(one)
	return maths.Box{Min: low, Max: high}
}

func TestNoTwoPartsOfAClusterOverlap(t *testing.T) {
	for _, seed := range clusterSeeds {
		_, pieces, cluster := theCluster(t, seed)
		for first, one := range cluster.Joins {
			for _, other := range cluster.Joins[first+1:] {
				if Overlap(pieces[one.Piece].At(one.Offset),
					pieces[other.Piece].At(other.Offset), tolerance) {
					t.Fatalf("seed %d: parts %d and %d overlap", seed,
						one.Piece, other.Piece)
				}
			}
		}
	}
}

func TestEveryPartAfterTheCoreTouchesAnEarlierPart(t *testing.T) {
	for _, seed := range clusterSeeds {
		plan, pieces, cluster := theCluster(t, seed)
		boxes := map[int]maths.Box{}
		for place, join := range cluster.Joins {
			box := pieces[join.Piece].At(join.Offset)
			boxes[join.Piece] = box
			if place == 0 {
				continue
			}
			met, earlier := boxes[join.To]
			if !earlier {
				t.Fatalf("seed %d: part %d touches %d, which is not "+
					"earlier", seed, join.Piece, join.To)
			}
			if got := separation(box, met); math.Abs(got-plan.Lashing.Gap) >
				1e-6 {
				t.Errorf("seed %d: part %d is %v from the part it touches, "+
					"want the tether's %v", seed, join.Piece, got,
					plan.Lashing.Gap)
			}
		}
	}
}

func TestEveryPartAfterTheCoreHasATetherBetweenTheFacesItJoins(t *testing.T) {
	for _, seed := range clusterSeeds {
		_, pieces, cluster := theCluster(t, seed)
		if got := len(cluster.Lashings()); got != len(pieces)-1 {
			t.Fatalf("seed %d: %d tethers for %d parts", seed, got,
				len(pieces))
		}
		boxes := map[int]maths.Box{}
		for place, join := range cluster.Joins {
			boxes[join.Piece] = pieces[join.Piece].At(join.Offset)
			if place == 0 {
				continue
			}
			tie := boxOfPart(join.Tie)
			if separation(tie, boxes[join.Piece]) > 1e-6 ||
				separation(tie, boxes[join.To]) > 1e-6 {
				t.Errorf("seed %d: the tether of part %d does not reach "+
					"both faces", seed, join.Piece)
			}
		}
	}
}

func TestTheCoreIsTheLargestPartAndStandsAtTheOrigin(t *testing.T) {
	_, pieces, cluster := theCluster(t, 1)
	core := cluster.Joins[0]
	for _, piece := range pieces {
		if piece.Volume > pieces[core.Piece].Volume {
			t.Errorf("the core is %v and a part is %v", pieces[core.Piece].Volume,
				piece.Volume)
		}
	}
	if core.Offset != (maths.Vec{}) || core.To != -1 {
		t.Errorf("the core stands at %v touching %d", core.Offset, core.To)
	}
}

func TestTheCentreOfMassIsTheVolumeWeightedMiddle(t *testing.T) {
	_, pieces, cluster := theCluster(t, 1)
	var sum maths.Vec
	var volume float64
	for _, join := range cluster.Joins {
		middle := vector(centreOf(pieces[join.Piece].At(join.Offset)))
		sum = sum.Add(middle.Scale(pieces[join.Piece].Volume))
		volume += pieces[join.Piece].Volume
	}
	if got := sum.Scale(1 / volume); got.Sub(cluster.Centre).Len() > 1e-6 {
		t.Errorf("the centre is %v, the weighted middle %v", cluster.Centre,
			got)
	}
	if math.Abs(cluster.Volume-volume) > 1e-6 {
		t.Errorf("the cluster encloses %v, the parts %v", cluster.Volume,
			volume)
	}
}

func TestTheSameSeedMakesTheSameCluster(t *testing.T) {
	_, _, first := theCluster(t, 5)
	_, _, again := theCluster(t, 5)
	_, _, other := theCluster(t, 6)
	same, differs := true, false
	for index := range first.Joins {
		same = same && first.Joins[index].Offset == again.Joins[index].Offset &&
			first.Joins[index].To == again.Joins[index].To
		differs = differs ||
			first.Joins[index].Offset != other.Joins[index].Offset
	}
	if !same {
		t.Error("seed 5 made two clusters")
	}
	if !differs {
		t.Error("seeds 5 and 6 made one cluster")
	}
}

func TestTheEnclosedVolumeOfABoxIsItsVolume(t *testing.T) {
	for box, want := range map[Box]float64{{1, 1, 1}: 1, {2, 1, 1}: 2,
		{1, 3, 2}: 6} {
		mesh, err := box.Mesh("quick")
		if err != nil {
			t.Fatal(err)
		}
		got, err := EnclosedVolume(mesh)
		if err != nil || math.Abs(got-want) > tolerance {
			t.Errorf("%v encloses %v, %v; want %v", box, got, err, want)
		}
	}
}

func TestTheVolumeOfAPrismIsItsAreaOverItsHeight(t *testing.T) {
	mesh, err := Prism{Bottom: Circle{2}, Top: Circle{2},
		Height: 3}.Mesh("demo")
	if err != nil {
		t.Fatal(err)
	}
	sides := float64(mustChoose(t, "circle-sides-demo"))
	area := sides * math.Sin(fullTurn/sides) / 2 * 4
	if got, _ := EnclosedVolume(mesh); math.Abs(got-area*3) > tolerance {
		t.Errorf("the prism encloses %v, want %v", got, area*3)
	}
}

func TestAnInwardMeshHasANegativeVolumeAndIsRefused(t *testing.T) {
	mesh, err := Box{1, 1, 1}.Mesh("quick")
	if err != nil {
		t.Fatal(err)
	}
	for index, triangle := range mesh.Triangles {
		mesh.Triangles[index] = Triangle{triangle[0], triangle[2], triangle[1]}
	}
	if got := SignedVolume(mesh.Triangles); math.Abs(got+1) > tolerance {
		t.Errorf("a box wound inward has a volume of %v, want -1", got)
	}
	if _, err := EnclosedVolume(mesh); err == nil {
		t.Error("a mesh wound inward was taken as enclosing a volume")
	}
	if _, err := EnclosedVolume(&Mesh{}); err == nil {
		t.Error("a mesh of no faces was taken as enclosing a volume")
	}
}

func TestAnInteriorTurnsVolumeIntoFloorAndPeople(t *testing.T) {
	plan, err := Scavenged()
	if err != nil {
		t.Fatal(err)
	}
	have := plan.Interior.Occupancy(1000)
	floor := 1000 * plan.Interior.Share / plan.Interior.Storey
	if math.Abs(have.FloorArea-floor) > tolerance ||
		math.Abs(have.Occupants-floor/plan.Interior.PerPerson) > tolerance ||
		math.Abs(have.Density()-have.Occupants/1000) > tolerance {
		t.Errorf("1000 m^3 holds %v", have)
	}
	if double := plan.Interior.Occupancy(2000); math.Abs(double.Density()-
		have.Density()) > tolerance {
		t.Errorf("density changed with size: %v, %v", have.Density(),
			double.Density())
	}
}

func TestThePlanIsTheDatasAndItsListIsMostlyTanks(t *testing.T) {
	plan, err := Scavenged()
	if err != nil {
		t.Fatal(err)
	}
	if plan.Count != 12 {
		t.Fatalf("the plan is %+v", plan)
	}
	have := map[string]int{}
	for _, kind := range plan.Kinds {
		have[kind]++
	}
	if len(have) != 3 || have["sls-core-tank"]*2 <= len(plan.Kinds) ||
		have["alfa-hero"] == 0 || have["winnebago"] == 0 {
		t.Errorf("the list is %v, want mostly tanks, a few boats and a "+
			"few motorhomes", have)
	}
}

func TestYToTurnsUpAlongEachAxisEitherWay(t *testing.T) {
	_, _, cluster := theCluster(t, 1)
	if len(cluster.Joins) != 12 {
		t.Fatalf("%d parts, want a dozen", len(cluster.Joins))
	}
	for axis, along := range []maths.Vec{maths.XAxis, maths.YAxis,
		maths.ZAxis} {
		for _, sign := range []float64{-1, 1} {
			got := yTo(axis, sign).Out(maths.YAxis)
			if got.Sub(along.Scale(sign)).Len() > 1e-9 {
				t.Errorf("axis %d sign %v takes up to %v", axis, sign, got)
			}
		}
	}
}

func TestAClusterOfNothingOrOfAPartWithNoVolumeIsRefused(t *testing.T) {
	plan, _ := Scavenged()
	if _, err := Accrete(plan, nil, 1, "quick"); err == nil {
		t.Error("a cluster of no pieces was made")
	}
	pieces := piecesOfBoxes()
	pieces[3].Volume = 0
	if _, err := Accrete(plan, pieces, 1, "quick"); err == nil {
		t.Error("a part with no volume was docked")
	}
	pieces = piecesOfBoxes()
	pieces[2].Box = maths.Box{}
	if _, err := Accrete(plan, pieces, 1, "quick"); err == nil {
		t.Error("a part with no box was docked")
	}
	if _, err := Accrete(plan, piecesOfBoxes(), 1, "no such level"); err == nil {
		t.Error("a cluster was tethered at a level no data names")
	}
}

func TestAPlanThatCannotMakeAClusterIsRefused(t *testing.T) {
	good, err := Scavenged()
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Plan){
		"no parts":         func(plan *Plan) { plan.Count = 0 },
		"a size backwards": func(plan *Plan) { plan.SizeMost = plan.SizeLeast / 2 },
		"no tether":        func(plan *Plan) { plan.Lashing.Gap = 0 },
		"too much usable":  func(plan *Plan) { plan.Interior.Share = 1.5 },
		"no floor":         func(plan *Plan) { plan.Interior.PerPerson = 0 },
	} {
		plan := good
		change(&plan)
		if plan.sound() == nil {
			t.Errorf("a plan with %s was taken", name)
		}
	}
}
