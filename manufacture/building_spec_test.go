package manufacture

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// Captured from the pre-building-vocabulary Griffith maker at seed 5, quick
// detail. It hashes material names and every ordered mesh point and face.
const griffithGeometryWitness = "0c6b65c679819a39c219f72e0b640bd67186e96f3a4708fa46c16a86f09cf1d3"

func TestGriffithBuildingVocabularyPreservesIndependentGeometryWitness(test *testing.T) {
	kind, err := KindNamed("griffith")
	if err != nil {
		test.Fatal(err)
	}
	object, err := MakeWithComplexity(kind, Sow(5), "quick")
	if err != nil {
		test.Fatal(err)
	}
	things, err := object.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	if got := buildingGeometryDigest(test, things); got != griffithGeometryWitness {
		test.Fatalf("Griffith geometry changed: got %s want %s", got, griffithGeometryWitness)
	}
	if len(things) != 4 {
		test.Fatalf("Griffith material groups changed: got %d", len(things))
	}
	wantMaterials := []string{"civic walls", "refractor tube", "copper dome proxy", "Zeiss objective proxy"}
	for index, want := range wantMaterials {
		if things[index].Material.Name != want {
			test.Fatalf("material group %d = %q, want %q", index, things[index].Material.Name, want)
		}
	}
}

func TestBuildingSpecMakesDifferentPavilionFromSharedParts(test *testing.T) {
	kind, err := building(pavilionSpec())
	if err != nil {
		test.Fatal(err)
	}
	wantBounds := maths.Box{Min: maths.V(-6, 0, -5), Max: maths.V(6, 8, 5)}
	for _, detail := range Complexities() {
		test.Run(detail, func(test *testing.T) {
			object, err := MakeWithComplexity(kind, Sow(19), detail)
			if err != nil {
				test.Fatal(err)
			}
			if got := object.Bounds(); got != wantBounds {
				test.Fatalf("pavilion bounds = %+v, want %+v", got, wantBounds)
			}
			things, err := object.Things(maths.Local())
			if err != nil {
				test.Fatal(err)
			}
			materials := map[string]bool{}
			for _, thing := range things {
				materials[thing.Material.Name] = true
			}
			for _, name := range []string{"pavilion stone", "pavilion copper", "pavilion door"} {
				if !materials[name] {
					test.Errorf("pavilion is missing configured material %q", name)
				}
			}
		})
	}
}

func TestBuildingCopiesSpecSlices(test *testing.T) {
	spec := pavilionSpec()
	kind, err := building(spec)
	if err != nil {
		test.Fatal(err)
	}
	before, err := MakeWithComplexity(kind, Sow(19), "quick")
	if err != nil {
		test.Fatal(err)
	}
	beforeThings, err := before.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	want := buildingGeometryDigest(test, beforeThings)
	spec.Materials[0].Name = "mutated wall"
	spec.Materials[0].Colour = maths.RGB(1, 0, 1)
	spec.Parts[0].Position = maths.V(20, 20, 20)
	spec.Parts[0].Width = measure.Metres(1)
	object, err := MakeWithComplexity(kind, Sow(19), "quick")
	if err != nil {
		test.Fatal(err)
	}
	things, err := object.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	if got := buildingGeometryDigest(test, things); got != want {
		test.Fatalf("mutating source slices changed recipe geometry: got %s want %s", got, want)
	}
	for _, thing := range things {
		if thing.Material.Name == "mutated wall" {
			test.Fatal("recipe retained the caller's material slice")
		}
	}
	if got, want := object.Bounds(), (maths.Box{Min: maths.V(-6, 0, -5), Max: maths.V(6, 8, 5)}); got != want {
		test.Fatalf("mutating source spec changed bounds: %+v", got)
	}
}

func TestBuildingRejectsInvalidSpecs(test *testing.T) {
	valid := pavilionSpec()
	tests := []struct {
		name   string
		change func(*buildingSpec)
	}{
		{"empty name", func(spec *buildingSpec) { spec.Name = "" }},
		{"nonpositive envelope", func(spec *buildingSpec) { spec.Width = measure.Metres(0) }},
		{"nonfinite envelope", func(spec *buildingSpec) { spec.Height = measure.Metres(math.Inf(1)) }},
		{"unknown form", func(spec *buildingSpec) { spec.Parts[0].Form = "spire" }},
		{"mismatched dimensions", func(spec *buildingSpec) { spec.Parts[0].Radius = measure.Metres(1) }},
		{"outside envelope", func(spec *buildingSpec) { spec.Parts[0].Position.X = -7 }},
		{"missing material role", func(spec *buildingSpec) { spec.Parts[0].Surface = "glass" }},
		{"duplicate role", func(spec *buildingSpec) { spec.Materials = append(spec.Materials, spec.Materials[0]) }},
		{"invalid reflectance", func(spec *buildingSpec) { spec.Materials[0].Colour.R = math.NaN() }},
		{"slit too thick", func(spec *buildingSpec) {
			spec.Parts = append(spec.Parts, buildingPart{Form: buildingSlitDome,
				Position: maths.V(0, 7, 0), Radius: measure.Metres(1), Thickness: measure.Metres(1),
				Opening: measure.Degrees(30), Surface: buildingRoof})
		}},
		{"too many parts", func(spec *buildingSpec) {
			for len(spec.Parts) <= 512 {
				spec.Parts = append(spec.Parts, spec.Parts[0])
			}
		}},
	}
	for _, row := range tests {
		test.Run(row.name, func(test *testing.T) {
			spec := valid
			spec.Materials = append([]buildingMaterial(nil), valid.Materials...)
			spec.Parts = append([]buildingPart(nil), valid.Parts...)
			row.change(&spec)
			if _, err := building(spec); err == nil {
				test.Fatal("invalid building spec was accepted")
			}
		})
	}
}

func pavilionSpec() buildingSpec {
	return buildingSpec{
		Name: "courtyard pavilion", Width: measure.Metres(12), Depth: measure.Metres(10), Height: measure.Metres(8),
		Materials: []buildingMaterial{
			{Surface: buildingWalls, Name: "pavilion stone", Colour: maths.RGB(.55, .52, .45)},
			{Surface: buildingRoof, Name: "pavilion copper", Colour: maths.RGB(.42, .21, .13), Gloss: .2, Index: 1.4},
			{Surface: buildingAccent, Name: "pavilion door", Colour: maths.RGB(.12, .08, .05)},
		},
		Parts: []buildingPart{
			{Form: buildingBox, Position: maths.V(-6, 0, -5), Width: measure.Metres(12), Height: measure.Metres(1), Depth: measure.Metres(10), Surface: buildingWalls},
			{Form: buildingDrum, Position: maths.V(0, 1, 0), Radius: measure.Metres(3), InnerRadius: measure.Metres(2.7), Height: measure.Metres(4), Surface: buildingWalls},
			{Form: buildingDomeForm, Position: maths.V(0, 5, 0), Radius: measure.Metres(3), Height: measure.Metres(2), DomeCutsPerLevel: 4, Surface: buildingRoof},
			{Form: buildingBox, Position: maths.V(-2, 1, -5), Width: measure.Metres(4), Height: measure.Metres(2), Depth: measure.Metres(1), Surface: buildingAccent},
		},
	}
}

func buildingGeometryDigest(test *testing.T, things []thing.Thing) string {
	test.Helper()
	hash := sha256.New()
	var word [8]byte
	write := func(value uint64) {
		binary.LittleEndian.PutUint64(word[:], value)
		_, _ = hash.Write(word[:])
	}
	for _, thing := range things {
		_, _ = hash.Write([]byte(thing.Material.Name))
		_, _ = hash.Write([]byte{0})
		polygon, ok := thing.Shape.(*mesh.Mesh)
		if !ok {
			test.Fatalf("unexpected shape type %T", thing.Shape)
		}
		points, faces := polygon.Points(), polygon.Faces()
		write(uint64(len(points)))
		for _, point := range points {
			write(math.Float64bits(point.X))
			write(math.Float64bits(point.Y))
			write(math.Float64bits(point.Z))
		}
		write(uint64(len(faces)))
		for _, face := range faces {
			write(uint64(face[0]))
			write(uint64(face[1]))
			write(uint64(face[2]))
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}
