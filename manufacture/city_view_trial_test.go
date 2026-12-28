// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestCityViewChoosesBeforeBuildingAndFailsClosed
//
//	tests: cityDetailView.detail
//	behaviour: only a far quick building at night is reduced, and a doubtful box or view leaves it quick
//	ft:id=manufacture.city_view_trial.city_view_chooses_before_building_and_fails_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewChoosesBeforeBuildingAndFailsClosed(t *testing.T) {
	near := CityBuilding{Bounds: maths.Box{Min: maths.V(-1, 0, -11), Max: maths.V(1, 4, -10)}}
	far := CityBuilding{Bounds: maths.Box{Min: maths.V(-1, 0, -101), Max: maths.V(1, 4, -100)}}
	view := cityDetailView{Eye: maths.Local(), Width: 1000, Wide: math.Pi / 2, SmallPixels: 25}
	if got := view.detail(near, "quick", true); got != "quick" {
		t.Fatalf("near = %s", got)
	}
	if got := view.detail(far, "quick", true); got != cityDistantLit {
		t.Fatalf("far = %s", got)
	}
	if got := view.detail(far, "demo", true); got != "demo" {
		t.Fatalf("street detail unexpectedly changed to %s", got)
	}
	if got := view.detail(far, "quick", false); got != "quick" {
		t.Fatalf("day detail unexpectedly changed to %s", got)
	}
	crossing := near
	crossing.Bounds.Max.Z = 1
	if got := view.detail(crossing, "quick", true); got != "quick" {
		t.Fatalf("camera-plane crossing = %s", got)
	}
	bad := view
	bad.Width = 0
	if got := bad.detail(far, "quick", true); got != "quick" {
		t.Fatalf("invalid view = %s", got)
	}
	bad = view
	bad.Wide = math.NaN()
	if got := bad.detail(far, "quick", true); got != "quick" {
		t.Fatalf("NaN view = %s", got)
	}
	bad = view
	bad.SmallPixels = math.Inf(1)
	if got := bad.detail(far, "quick", true); got != "quick" {
		t.Fatalf("invalid threshold = %s", got)
	}
}

// TestDistantNightProxyKeepsSeededLitGeometry
//
//	tests: districtBuildingParts
//	behaviour: the far night stand-in has quick's lit windows, hull's silhouette and no unlit panes
//	ft:id=manufacture.city_view_trial.distant_night_proxy_keeps_seeded_lit_geometry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestDistantNightProxyKeepsSeededLitGeometry(t *testing.T) {
	building := CityBuilding{Seed: 73, Kind: "city-tower", Place: maths.Local()}
	quick := districtBuildingParts(building, "quick", true)
	proxy := districtBuildingParts(building, cityDistantLit, true)
	hull := districtBuildingParts(building, "hull", true)
	byRole := func(parts []part, role slot) []part {
		var out []part
		for _, p := range parts {
			if p.of == role {
				out = append(out, p)
			}
		}
		return out
	}
	for _, role := range []slot{cityWarmWindow, cityCoolWindow} {
		a, b := byRole(quick, role), byRole(proxy, role)
		if len(a) == 0 || !reflect.DeepEqual(a, b) {
			t.Fatalf("seeded lit role %d differs", role)
		}
	}
	if len(byRole(proxy, cityGlass)) != 0 {
		t.Fatal("proxy still builds unlit panes")
	}
	for _, role := range []slot{0, 1, 2, 3, cityRoof} {
		if !reflect.DeepEqual(byRole(proxy, role), byRole(hull, role)) {
			t.Fatalf("silhouette role %d differs", role)
		}
	}
	if len(byRole(quick, cityGlass)) == 0 {
		t.Fatal("fixture has no unlit panes")
	}
}

// TestCityViewOptInMakesLessGeometryWithoutLosingLights
//
//	tests: DefaultClusteredCity, clusteredCityMaker.madeAt, ClusteredCity
//	behaviour: a far view drops all unlit pane faces and keeps the same lit window and roof faces
//	ft:id=manufacture.city_view_trial.city_view_opt_in_makes_less_geometry_without_losing_lights
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewOptInMakesLessGeometryWithoutLosingLights(t *testing.T) {
	spec := DefaultClusteredCity()
	spec.Grid.BlocksX, spec.Grid.BlocksZ = 2, 2
	spec.Process.Width = spec.Grid.BlockLength.Times(2)
	spec.Process.Depth = spec.Grid.BlockLength.Times(2)
	spec.Count = 8
	spec.Parks, spec.Highways, spec.Trees = nil, nil, nil
	spec.Night = true
	full, err := (clusteredCityMaker{spec}).madeAt(Sow(73), "quick")
	if err != nil {
		t.Fatal(err)
	}
	view := cityDetailView{Eye: maths.NewSubspace(maths.V(0, 0, 10000), maths.Identity, 1), Width: 1000, Wide: math.Pi / 2, SmallPixels: 20}
	spec.DetailView = &view
	kind, err := ClusteredCity(spec)
	if err != nil {
		t.Fatal(err)
	}
	view.SmallPixels = 0
	got, err := kind.how.(clusteredCityMaker).madeAt(Sow(73), "quick")
	if err != nil {
		t.Fatal(err)
	}
	faces := func(good good, role slot) int {
		if g := good.groups[role]; g != nil {
			return g.FaceCount()
		}
		return 0
	}
	t.Logf("unlit pane faces: full=%d view=%d; warm=%d cool=%d", faces(full, cityGlass), faces(got, cityGlass), faces(got, cityWarmWindow), faces(got, cityCoolWindow))
	if faces(full, cityGlass) == 0 || faces(got, cityGlass) != 0 {
		t.Fatalf("unlit faces full=%d trial=%d", faces(full, cityGlass), faces(got, cityGlass))
	}
	for _, role := range []slot{cityWarmWindow, cityCoolWindow, cityRoof} {
		if faces(full, role) != faces(got, role) {
			t.Fatalf("role %d full=%d trial=%d", role, faces(full, role), faces(got, role))
		}
	}
}

// TestCityViewUsesShotResolutionAndLens
//
//	tests: cityDetailView.detail
//	behaviour: a far building stays quick at 4000 pixels, through a narrow lens or from close by
//	ft:id=manufacture.city_view_trial.city_view_uses_shot_resolution_and_lens
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewUsesShotResolutionAndLens(t *testing.T) {
	b := CityBuilding{Bounds: maths.Box{Min: maths.V(-1, -1, -101), Max: maths.V(1, 1, -100)}}
	view := cityDetailView{Eye: maths.Local(), Width: 1000, Wide: math.Pi / 2, SmallPixels: 12}
	if got := view.detail(b, "quick", true); got != cityDistantLit {
		t.Fatalf("wide 1000px = %s", got)
	}
	view.Width = 4000
	if got := view.detail(b, "quick", true); got != "quick" {
		t.Fatalf("wide 4000px = %s", got)
	}
	view.Width = 1000
	view.Wide = math.Pi / 6
	if got := view.detail(b, "quick", true); got != "quick" {
		t.Fatalf("narrow lens = %s", got)
	}
	view.Wide = math.Pi / 2
	view.Eye = maths.NewSubspace(maths.V(0, 0, -99), maths.Identity, 1)
	if got := view.detail(b, "quick", true); got != "quick" {
		t.Fatalf("near eye = %s", got)
	}
}

// TestCityViewUnknownBoundsNeverReduceDetail
//
//	tests: cityDetailView.detail
//	behaviour: a box behind, across the eye, inverted or NaN stays quick, and a hull stays hull
//	ft:id=manufacture.city_view_trial.city_view_unknown_bounds_never_reduce_detail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewUnknownBoundsNeverReduceDetail(t *testing.T) {
	view := cityDetailView{Eye: maths.Local(), Width: 1000, Wide: math.Pi / 2, SmallPixels: 20}
	boxes := []maths.Box{
		{Min: maths.V(-1, -1, -11), Max: maths.V(1, 1, 1)},
		{Min: maths.V(-1, -1, 1), Max: maths.V(1, 1, 11)},
		{Min: maths.V(2, -1, -11), Max: maths.V(1, 1, -10)},
		{Min: maths.V(math.NaN(), -1, -11), Max: maths.V(1, 1, -10)},
	}
	for _, box := range boxes {
		if got := view.detail(CityBuilding{Bounds: box}, "quick", true); got != "quick" {
			t.Errorf("uncertain box %+v = %s", box, got)
		}
	}
	if got := view.detail(CityBuilding{Bounds: maths.Box{Min: maths.V(-1, -1, -101), Max: maths.V(1, 1, -100)}}, "hull", true); got != "hull" {
		t.Errorf("authored hull changed to %s", got)
	}
}

// TestCityViewRefusesInvalidFrames
//
//	tests: cityDetailView.detail
//	behaviour: a broken or mirrored eye frame leaves detail at quick, while a rolled one reduces it
//	ft:id=manufacture.city_view_trial.city_view_refuses_invalid_frames
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewRefusesInvalidFrames(t *testing.T) {
	box := CityBuilding{Bounds: maths.Box{Min: maths.V(-1, -1, -101), Max: maths.V(1, 1, -100)}}
	view := cityDetailView{Eye: maths.Local(), Width: 1000, Wide: math.Pi / 2, SmallPixels: 20}
	for _, turn := range []maths.Orientation{
		{X: maths.XAxis, Y: maths.YAxis},
		{X: maths.XAxis, Y: maths.XAxis, Z: maths.ZAxis},
		{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis.Scale(-1)},
		{X: maths.V(math.NaN(), 0, 0), Y: maths.YAxis, Z: maths.ZAxis},
	} {
		view.Eye.Orientation = turn
		if got := view.detail(box, "quick", true); got != "quick" {
			t.Errorf("invalid frame changed detail: %s", got)
		}
	}
	view.Eye.Orientation = maths.About(maths.ZAxis, math.Pi/4)
	if got := view.detail(box, "quick", true); got != cityDistantLit {
		t.Errorf("rotated frame: %s", got)
	}
}

// TestCityViewRefusesUnrepresentableProjection
//
//	tests: cityDetailView.detail
//	behaviour: a field of view as small as a float can be leaves the building quick
//	ft:id=manufacture.city_view_trial.city_view_refuses_unrepresentable_projection
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestCityViewRefusesUnrepresentableProjection(t *testing.T) {
	view := cityDetailView{Eye: maths.Local(), Width: 1000, Wide: math.SmallestNonzeroFloat64, SmallPixels: 20}
	box := CityBuilding{Bounds: maths.Box{Min: maths.V(-1, -1, -11), Max: maths.V(1, 1, -10)}}
	if got := view.detail(box, "quick", true); got != "quick" {
		t.Fatalf("overflow projection changed detail to %s", got)
	}
}
