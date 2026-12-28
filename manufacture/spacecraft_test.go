// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture_test

import (
	_ "embed"
	"math"
	"strings"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// spacecraftNear is defined as the ray origin bound.
const spacecraftNear = 0

// spacecraftPositiveSign is defined as the positive sign of infinity.
const spacecraftPositiveSign = 1

//go:embed testdata/spacecraft.yaml
var spacecraftContractRaw []byte

type spacecraftProbe struct {
	Material string
	Ray      maths.Ray
	Hit      bool
}
type spacecraftProfile struct {
	Design      string
	Aperture    float64
	PrimaryAxis string `json:"primary-axis" yaml:"primary-axis"`
	Probes      []spacecraftProbe
}
type spacecraftContract struct {
	Seed             uint64
	Tolerance        float64
	MaximumFaces     int `json:"maximum-faces" yaml:"maximum-faces"`
	Profiles         []spacecraftProfile
	InvalidApertures []struct {
		Value   float64
		Message string
	} `json:"invalid-apertures" yaml:"invalid-apertures"`
}

func readSpacecraftContract(test *testing.T) spacecraftContract {
	test.Helper()
	var contract spacecraftContract
	if err := yamlfile.Read("testdata/spacecraft.yaml", spacecraftContractRaw, &contract); err != nil {
		test.Fatal(err)
	}
	return contract
}

func makeSpacecraft(test *testing.T, profile spacecraftProfile,
	seed uint64, detail string,
) ([]thing.Thing, maths.Box) {
	test.Helper()
	row, err := manufacture.Spacecraft(profile.Design, measure.Metres(profile.Aperture))
	if err != nil {
		test.Fatal(err)
	}
	specimen, err := manufacture.MakeWithComplexity(*row, manufacture.Sow(seed), detail)
	if err != nil {
		test.Fatal(err)
	}
	things, err := specimen.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	return things, specimen.Bounds()
}

// TestSpacecraftProfilesKeepClosedBoundedGeometryAtEveryDetail
//
//	tests: Complexities
//	behaviour: each spacecraft keeps one envelope at every detail, with closed meshes within a face budget
//	ft:id=manufacture.spacecraft.spacecraft_profiles_keep_closed_bounded_geometry_at_every_detail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestSpacecraftProfilesKeepClosedBoundedGeometryAtEveryDetail(test *testing.T) {
	contract := readSpacecraftContract(test)
	for _, profile := range contract.Profiles {
		var first maths.Box
		for index, detail := range manufacture.Complexities() {
			things, bounds := makeSpacecraft(test, profile, contract.Seed, detail)
			if index == spacecraftNear {
				first = bounds
			}
			if bounds != first {
				test.Fatal("physical envelope changed with detail", profile.Design, detail)
			}
			limits := meshContract{Tolerance: contract.Tolerance,
				MaximumFaces: contract.MaximumFaces}
			limits.assertMeshes(test, things, bounds)
			profile.assertPrimaryAndProbes(test, things, contract.Tolerance)
		}
	}
}

func (profile spacecraftProfile) assertPrimaryAndProbes(test *testing.T,
	things []thing.Thing, tolerance float64,
) {
	test.Helper()
	for _, object := range things {
		if object.Material.Name == "primary mirror" {
			bounds := object.Shape.Bounds()
			span := bounds.Max.X - bounds.Min.X
			if profile.PrimaryAxis == "y" {
				span = bounds.Max.Y - bounds.Min.Y
			}
			if !(math.Abs(span-profile.Aperture) <= tolerance) {
				test.Fatal("wrong primary extent", profile.Design, span, profile.Aperture)
			}
		}
	}
	for _, probe := range profile.Probes {
		found := false
		present := false
		for _, object := range things {
			if object.Material.Name != probe.Material {
				continue
			}
			present = true
			found = found || probed(test, object, probe.Ray)
		}
		if !present || found != probe.Hit {
			test.Fatal("wrong spacecraft silhouette", profile.Design, probe, found, present)
		}
	}
}

// probed says whether a ray meets a part of a spacecraft. A part is a mesh
// of its own, or a group of meshes where the maker shares one mesh among
// many places, as an array's cells are; anything else is refused.
func probed(test *testing.T, object thing.Thing, ray maths.Ray) bool {
	test.Helper()
	far := math.Inf(spacecraftPositiveSign)
	switch made := object.Shape.(type) {
	case *mesh.Mesh:
		_, hit := made.Hit(ray, spacecraftNear, far)
		return hit
	case *shape.MeshGroup:
		_, hit := made.Hit(ray, spacecraftNear, far)
		return hit
	}
	test.Fatal("expected a spacecraft mesh or a group of them",
		object.Material.Name)
	return false
}

// TestSpacecraftConstructorRefusesInvalidSizesAndUnknownDesigns
//
//	tests: Spacecraft
//	behaviour: a bad aperture is refused with its own message, and an unknown design is refused
//	ft:id=manufacture.spacecraft.spacecraft_constructor_refuses_invalid_sizes_and_unknown_designs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestSpacecraftConstructorRefusesInvalidSizesAndUnknownDesigns(test *testing.T) {
	contract := readSpacecraftContract(test)
	for _, invalid := range contract.InvalidApertures {
		_, err := manufacture.Spacecraft("spitzer", measure.Metres(invalid.Value))
		if err == nil || !strings.Contains(err.Error(), invalid.Message) {
			test.Fatal("wrong spacecraft aperture refusal", invalid, err)
		}
	}
	if _, err := manufacture.Spacecraft("unknown", measure.Metres(contract.Profiles[spacecraftNear].Aperture)); err == nil {
		test.Fatal("accepted unknown spacecraft")
	}
}
