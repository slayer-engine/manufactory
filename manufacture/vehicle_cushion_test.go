// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"gopkg.in/yaml.v3"
)

// cushionPieces are the pieces a cushion is drawn as.
func cushionPieces(spec vehiclePartSpec) []part {
	drawn := &showcaseBuild{}
	spec.cushion().draw(drawn, showcaseLeather)
	return drawn.object.parts
}

// panelMostFaces is the most triangles one quilted panel may have.
const panelMostFaces = 1_000_000

// upholstered is a panel 1.2 by 0.56 m, 0.14 deep, covered as given.
func upholstered(cover vehicleUpholstery) vehiclePartSpec {
	return vehiclePartSpec{Shape: "cushion", Size: [3]float64{1.2, .56, .14},
		Seed: 7, Upholstery: &cover}
}

// buttonedTo is a panel of deep buttons, as plush as given.
func buttonedTo(plush float64) vehiclePartSpec {
	return upholstered(vehicleUpholstery{Buttons: [2]int{10, 4}, Button: .018,
		Plush: &plush})
}

// quiltedIn is a thin panel quilted in a pattern.
func quiltedIn(pattern string, size float64) vehiclePartSpec {
	thin := .05
	return upholstered(vehicleUpholstery{Plush: &thin,
		Quilt:     &vehicleQuilt{Pattern: pattern, Size: size},
		Topstitch: &vehicleTopstitch{Edge: .014}})
}

// relief is how far the button nearest the middle lies under the crest of
// the puff beside it.
func relief(made cushion) float64 {
	// ten across and four up: a button at (0, 0), a crest half a diamond over
	return made.laid(made.wide/20, 0).Z - made.laid(0, 0).Z
}

// TestAPlushCoverHasFatterPuffs
//
//	tests: cushion.risen
//	behaviour: buttons in a cloud lie far deeper under their puffs than in thin foam
//	ft:id=manufacture.vehicle_cushion.a_plush_cover_has_fatter_puffs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if plush moved the whole face and not the puffs, so it is
// measured from a crest to the button beside it, on one cushion.
func TestAPlushCoverHasFatterPuffs(t *testing.T) {
	last := 0.
	for _, plush := range []float64{0, .5, 1} {
		got := relief(buttonedTo(plush).cushion())
		if got < last+.008 {
			t.Errorf("plush %g: puffs stand %.4f m, and %.4f before",
				plush, got, last)
		}
		last = got
	}
}

// TestThinFoamHasNoPuffs
//
//	tests: cushion.risen
//	behaviour: a quilted cover on thin foam rises and falls by its dimple and little more
//	anti-test of: TestAPlushCoverHasFatterPuffs
//	ft:id=manufacture.vehicle_cushion.thin_foam_has_no_puffs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the crown were measured with the pattern, so only the
// middle of the face is looked at.
func TestThinFoamHasNoPuffs(t *testing.T) {
	made := quiltedIn("diamond", .045).cushion().sewn()
	low, high := math.Inf(1), math.Inf(-1)
	for i := range 80 {
		for j := range 40 {
			z := made.laid(float64(i-40)*.004, float64(j-20)*.004).Z
			low, high = min(low, z), max(high, z)
		}
	}
	if high-low > 2*quiltDimple || high-low < quiltDimple/2 {
		t.Errorf("the face goes up and down by %.4f m, for a dimple of %.4f",
			high-low, quiltDimple)
	}
}

// buttonShows is how far a button's top stands over the cover it is on.
func buttonShows(made cushion) float64 {
	return made.buttonLift() + domeSquash*made.cover.buttonRadius()
}

// TestACloudHidesItsButtons
//
//	tests: cushion.buttonLift
//	behaviour: at plush one a button's top is under the cover
//	ft:id=manufacture.vehicle_cushion.a_cloud_hides_its_buttons
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the button were as deep as a small one needs and no
// deeper, so the largest is tried too.
func TestACloudHidesItsButtons(t *testing.T) {
	for _, across := range []float64{buttonLow, .018, buttonHigh} {
		spec := buttonedTo(1)
		spec.Upholstery.Button = across
		if shows := buttonShows(spec.cushion()); shows >= 0 {
			t.Errorf("a button %g m across shows by %.4f m", across, shows)
		}
	}
}

// TestThinFoamShowsItsButtons
//
//	tests: cushion.buttonLift
//	behaviour: at plush nought a button stands proud
//	anti-test of: TestACloudHidesItsButtons
//	ft:id=manufacture.vehicle_cushion.thin_foam_shows_its_buttons
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if buttons were hidden always, which would pass the other.
func TestThinFoamShowsItsButtons(t *testing.T) {
	if shows := buttonShows(buttonedTo(0).cushion()); shows < buttonProud {
		t.Errorf("a button on thin foam shows by %.4f m", shows)
	}
}

// TestEveryStitchLiesInItsDip
//
//	tests: sewnLine.stitches, cushion.dipped
//	behaviour: the cover dips all the way under the middle of every stitch, in every pattern
//	ft:id=manufacture.vehicle_cushion.every_stitch_lies_in_its_dip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the dips and stitches came from two lists, or if a
// piece were left out of a square that its dip reaches.
func TestEveryStitchLiesInItsDip(t *testing.T) {
	for _, pattern := range []string{"diamond", "hexagon", "fork"} {
		made := quiltedIn(pattern, .045).cushion().sewn()
		count := 0
		for _, line := range made.sewing.lines {
			for _, one := range line.stitches() {
				count++
				x, y := (one[0][0]+one[1][0])/2, (one[0][1]+one[1][1])/2
				if line.whole { // the middle of a bent thread is off its chord
					bend := line.path[forkBends/2]
					x, y = bend[0], bend[1]
				}
				if got := made.dipped(x, y); got < .98*line.deep {
					t.Fatalf("%s: a stitch at %.3f %.3f lies in a dip of %.5f, not %.5f",
						pattern, x, y, got, line.deep)
				}
			}
		}
		t.Logf("%s: %d stitches", pattern, count)
		if count < 1000 {
			t.Errorf("%s has only %d stitches", pattern, count)
		}
	}
}

// TestBetweenTheLinesTheCoverStands
//
//	tests: cushion.dipped
//	behaviour: in the middle of a diamond the cover has hardly dipped
//	anti-test of: TestEveryStitchLiesInItsDip
//	ft:id=manufacture.vehicle_cushion.between_the_lines_the_cover_stands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A cover drawn in everywhere would pass the other. Lines cross at the middle
// of the face, so half a diamond over from it is the middle of one.
func TestBetweenTheLinesTheCoverStands(t *testing.T) {
	made := quiltedIn("diamond", .045).cushion().sewn()
	if got := made.dipped(.0225, 0); got > .15*quiltDimple {
		t.Errorf("the middle of a diamond dips %.5f m", got)
	}
}

// TestACoverThatCannotBeMadeIsRefused
//
//	tests: cushion.check
//	behaviour: buttons too close for their size, buttons with a quilt, and unknown patterns and threads are refused
//	ft:id=manufacture.vehicle_cushion.a_cover_that_cannot_be_made_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if a refusal came from some other rule: each cover here is
// one step from a cover the anti-test finds good.
func TestACoverThatCannotBeMadeIsRefused(t *testing.T) {
	over := 1.2
	for name, cover := range map[string]vehicleUpholstery{
		"close": {Buttons: [2]int{24, 10}},
		"both": {Buttons: [2]int{10, 4},
			Quilt: &vehicleQuilt{Pattern: "diamond", Size: .045}},
		"pattern": {Quilt: &vehicleQuilt{Pattern: "square", Size: .045}},
		"fine":    {Quilt: &vehicleQuilt{Pattern: "diamond", Size: .004}},
		"thread": {Quilt: &vehicleQuilt{Pattern: "diamond", Size: .045,
			Thread: &threadLook{finish: "string"}}},
		"rows":  {Topstitch: &vehicleTopstitch{}},
		"plush": {Plush: &over},
	} {
		if upholstered(cover).cushion().check() == nil {
			t.Errorf("%s was not refused", name)
		}
	}
}

// TestACoverOneStepBackIsMade
//
//	tests: cushion.check
//	behaviour: the same covers put right are taken
//	anti-test of: TestACoverThatCannotBeMadeIsRefused
//	ft:id=manufacture.vehicle_cushion.a_cover_one_step_back_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A check that refused everything would pass the other. The close buttons are
// the same in number here, and smaller.
func TestACoverOneStepBackIsMade(t *testing.T) {
	whole := 1.
	for name, cover := range map[string]vehicleUpholstery{
		"close": {Buttons: [2]int{24, 10}, Button: .018},
		"quilt": {Quilt: &vehicleQuilt{Pattern: "diamond", Size: .045,
			Thread: &threadLook{finish: "brass"}}},
		"rows": {Buttons: [2]int{10, 4}, Topstitch: &vehicleTopstitch{Edge: .014,
			Seams: [][4]float64{{0, -1, 0, 1}}}},
		"plush": {Plush: &whole},
	} {
		if err := upholstered(cover).cushion().check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAQuiltedPanelIsUnderAMillion
//
//	tests: cushion.draw
//	behaviour: a panel 1.2 by 0.56 m, quilted and stitched, is under a million triangles
//	ft:id=manufacture.vehicle_cushion.a_quilted_panel_is_under_a_million
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-ceiling
//	added: 2026-12-22
//
// It could be wrong if only one size were tried: the finest there may be is.
// A stitch's mesh is held once, and counts once.
func TestAQuiltedPanelIsUnderAMillion(t *testing.T) {
	t.Parallel()
	for _, size := range []float64{.055, .045, .030, quiltLow} {
		cover, sewn := coverAndThread(t, quiltedIn("diamond", size))
		all := cover + sewn.StoredFaces()
		t.Logf("diamonds of %g m: %d triangles held, %d of them the cover; %d drawn",
			size, all, cover, cover+sewn.FaceCount())
		if all >= panelMostFaces {
			t.Errorf("diamonds of %g m come to %d triangles", size, all)
		}
	}
	cover := len(cushionPieces(buttonedTo(1))[0].shape.(bentSkin).surface)
	t.Logf("deep buttons, ten by four: %d triangles", cover)
	if cover >= panelMostFaces {
		t.Errorf("deep buttons come to %d triangles", cover)
	}
}

// coverAndThread is how many triangles a cushion's cover is, and the group
// that is its thread.
func coverAndThread(t *testing.T, spec vehiclePartSpec) (int, *shape.MeshGroup) {
	t.Helper()
	drawn := &showcaseBuild{}
	spec.cushion().draw(drawn, showcaseLeather)
	if drawn.trouble != nil {
		t.Fatal(drawn.trouble)
	}
	cover := len(drawn.object.parts[0].shape.(bentSkin).surface)
	return cover, drawn.object.native[0].Shape.(*shape.MeshGroup)
}

// TestAStitchIsHeldOnce
//
//	tests: cushion.thread, threadShape.mesh
//	behaviour: thousands of stitches, over two cushions, are one small mesh put down many times
//	ft:id=manufacture.vehicle_cushion.a_stitch_is_held_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if each cushion made its own, so two are asked and the
// very mesh compared.
func TestAStitchIsHeldOnce(t *testing.T) {
	_, one := coverAndThread(t, quiltedIn("diamond", .045))
	_, two := coverAndThread(t, quiltedIn("hexagon", .060))
	stitch := one.Members()[0].Mesh
	for _, group := range []*shape.MeshGroup{one, two} {
		for _, member := range group.Members() {
			if member.Mesh != stitch {
				t.Fatal("a stitch has a mesh of its own")
			}
		}
	}
	if one.FaceCount() < 1000*one.StoredFaces() {
		t.Errorf("%d drawn from %d held", one.FaceCount(), one.StoredFaces())
	}
}

// TestSharingAStitchThinsNoCover
//
//	tests: cushion.mesh
//	behaviour: the cover of a quilted panel has a place every 2 mm or so still
//	anti-test of: TestAStitchIsHeldOnce
//	ft:id=manufacture.vehicle_cushion.sharing_a_stitch_thins_no_cover
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A panel could be made light by coarsening what is seen; this is the count it
// had before any stitch was shared.
func TestSharingAStitchThinsNoCover(t *testing.T) {
	if cover, _ := coverAndThread(t, quiltedIn("diamond", .045)); cover < 341_280 {
		t.Errorf("the cover is only %d triangles", cover)
	}
}

// TestAForkIsThreeBentThreads
//
//	tests: vehicleQuilt.lines, bowed
//	behaviour: every mark is three threads from one middle, each bent to the same side
//	ft:id=manufacture.vehicle_cushion.a_fork_is_three_bent_threads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if arms were left out at an edge, so whole marks are asked
// for over all of the panel.
func TestAForkIsThreeBentThreads(t *testing.T) {
	arms := map[[2]float64]int{}
	for _, line := range quiltedIn("fork", .03).cushion().lines() {
		if !line.whole {
			continue
		}
		if len(line.stitches()) != 1 {
			t.Fatal("an arm is more than one thread")
		}
		arms[line.path[0]]++
		last := line.path[forkBends]
		wayX, wayY := last[0]-line.path[0][0], last[1]-line.path[0][1]
		half := line.path[forkBends/2]
		aside := wayX*(half[1]-line.path[0][1]) - wayY*(half[0]-line.path[0][0])
		if long := math.Hypot(wayX, wayY); aside/long < .1*long {
			t.Fatalf("an arm bends aside by %.5f m in %.5f", aside/long, long)
		}
	}
	for middle, many := range arms {
		if many != 3 {
			t.Errorf("the mark at %v has %d arms", middle, many)
		}
	}
	if len(arms) < 300 {
		t.Errorf("there are %d marks", len(arms))
	}
}

// TestADiamondsSideIsManyStraightStitches
//
//	tests: vehicleQuilt.lines
//	behaviour: a net's lines are straight, and sewn in short stitches
//	anti-test of: TestAForkIsThreeBentThreads
//	ft:id=manufacture.vehicle_cushion.a_diamonds_side_is_many_straight_stitches
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// Every line drawn as one thread would pass the other.
func TestADiamondsSideIsManyStraightStitches(t *testing.T) {
	line := quiltedIn("diamond", .045).cushion().lines()[0]
	if line.whole || len(line.path) != 2 {
		t.Error("a diamond's side is one thread, or bent")
	}
}

// outermost is how far out a cushion's pattern comes, where one is the inner
// of the two rows sewn along its edge.
func outermost(made cushion) float64 {
	rows := made.cover.Topstitch
	in := rows.Edge + rows.apart()
	far := 0.
	for _, line := range made.cover.Quilt.lines(made, threadLook{}) {
		for _, p := range line.path {
			far = max(far, made.level(p[0]/(made.wide/2-in), p[1]/(made.tall/2-in)))
		}
	}
	return far
}

// TestAPatternStaysInsideItsRows
//
//	tests: cushion.rounded
//	behaviour: no pattern crosses the rows along the edge, round corners and all
//	ft:id=manufacture.vehicle_cushion.a_pattern_stays_inside_its_rows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It was wrong at the corners, where a pattern cut to a square box ran out
// over the rows, so the outline is asked and not the box.
func TestAPatternStaysInsideItsRows(t *testing.T) {
	for _, pattern := range []string{"diamond", "hexagon", "fork"} {
		if far := outermost(quiltedIn(pattern, .055).cushion()); far >= 1 {
			t.Errorf("%s comes out to %.3f", pattern, far)
		}
	}
}

// TestAPatternComesUpToItsRows
//
//	tests: cushion.rounded
//	behaviour: a net of lines is cut where it meets the rows, and not short of them
//	anti-test of: TestAPatternStaysInsideItsRows
//	ft:id=manufacture.vehicle_cushion.a_pattern_comes_up_to_its_rows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// Dropping every line that came near an edge would pass the other.
func TestAPatternComesUpToItsRows(t *testing.T) {
	if far := outermost(quiltedIn("diamond", .055).cushion()); far < .96 {
		t.Errorf("the pattern stops at %.3f", far)
	}
}

// worstShading is the most, in degrees, that a mesh's own normals differ from
// the true way the cover faces, over the corners of all the faces whose
// middles lie within a few millimetres of a pleat.
func worstShading(made cushion, skin bentSkin) float64 {
	worst := 0.
	for i, f := range skin.surface {
		middle := f[0].Add(f[1]).Add(f[2]).Scale(1. / 3)
		at := made.among(middle.X, middle.Y)
		near := min(at.a, at.b)
		if near < .02 || near > .06 || at.past > .3 || skin.corners[i][0].Z < .05 {
			continue // on the fold itself there is no one way to face
		}
		true := made.facing(middle.X, middle.Y, probeStep/5)
		normal := skin.corners[i][0].Add(skin.corners[i][1]).Add(skin.corners[i][2])
		worst = max(worst, math.Acos(clamp(normal.Unit().Dot(true), -1, 1))/maths.Degree)
	}
	return worst
}

// TestAMeshFollowsItsPleats
//
//	tests: cushion.pleated
//	behaviour: beside every pleat the mesh is shaded as the cover truly faces
//	ft:id=manufacture.vehicle_cushion.a_mesh_follows_its_pleats
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if a corner were shaded by the puff over the fold, which
// is what left teeth. Angles are taken between 1.5 and 5 mm from a fold.
func TestAMeshFollowsItsPleats(t *testing.T) {
	made := buttonedTo(.95).cushion()
	got := worstShading(made, made.pleated())
	t.Logf("the worst is %.1f degrees", got)
	if got > 8 {
		t.Errorf("a face beside a pleat is shaded %.1f degrees out", got)
	}
}

// TestAStraightGridDoesNot
//
//	tests: cushion.mesh
//	behaviour: the same cover on a straight grid is shaded far out beside its pleats
//	anti-test of: TestAMeshFollowsItsPleats
//	ft:id=manufacture.vehicle_cushion.a_straight_grid_does_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// If the measure could not see teeth, any mesh would pass the other.
func TestAStraightGridDoesNot(t *testing.T) {
	made := buttonedTo(.95).cushion()
	got := worstShading(made, made.mesh())
	t.Logf("the worst is %.1f degrees", got)
	if got < 25 {
		t.Errorf("a straight grid is only %.1f degrees out", got)
	}
}

// TestAPleatedCoverIsClosed
//
//	tests: cushion.pleated
//	behaviour: every edge of the mesh is shared by two faces, so no light comes through
//	ft:id=manufacture.vehicle_cushion.a_pleated_cover_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong at a seam between patches, or for one row of buttons,
// where a puff has no point, so few and many are both tried. Corners are
// matched to a tenth of a micron.
func TestAPleatedCoverIsClosed(t *testing.T) {
	t.Parallel()
	for _, buttons := range [][2]int{{1, 1}, {4, 1}, {1, 3}, {10, 4}, {24, 10}} {
		spec := buttonedTo(.9)
		spec.Upholstery.Buttons = buttons
		if open := unsharedEdges(spec.cushion().pleated().surface); open != 0 {
			t.Errorf("%v buttons leave %d open edges", buttons, open)
		}
	}
}

// unsharedEdges is how many edges of a skin are not shared by an even number of
// faces. The band and the back meet the face's own edge.
func unsharedEdges(skin surface) int {
	place := func(p maths.Vec) [3]int64 {
		return [3]int64{int64(math.Round(p.X * 1e7)), int64(math.Round(p.Y * 1e7)),
			int64(math.Round(p.Z * 1e7))}
	}
	seen := map[[2][3]int64]int{}
	for _, f := range skin {
		for k := range 3 {
			p, q := place(f[k]), place(f[(k+1)%3])
			if p == q {
				continue
			}
			seen[[2][3]int64{p, q}]++
			seen[[2][3]int64{q, p}]--
		}
	}
	open := 0
	for _, many := range seen {
		if many != 0 {
			open++
		}
	}
	return open
}

// TestAHoleIsSeenToBeOpen
//
//	tests: cushion.pleated
//	behaviour: the same mesh with one face gone has three open edges
//	anti-test of: TestAPleatedCoverIsClosed
//	ft:id=manufacture.vehicle_cushion.a_hole_is_seen_to_be_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A count that never found an edge would pass the other.
func TestAHoleIsSeenToBeOpen(t *testing.T) {
	skin := buttonedTo(.9).cushion().pleated().surface
	if open := unsharedEdges(skin[1000:]); open < 3 {
		t.Errorf("a cover with a hole in it has %d open edges", open)
	}
}

// creaseDepth is how far apart the deepest and the highest of the creases on
// a cover's middle puffs are, and how unlike two puffs side by side are.
func creaseDepth(plush float64) (deep, unlike float64) {
	made := buttonedTo(plush).cushion()
	low, high := 0., 0.
	for i := range 60 {
		for j := range 60 {
			x, y := float64(i)*.002, float64(j-30)*.002
			one, two := made.creased(x, y), made.creased(x+.12, y)
			low, high = min(low, one), max(high, one)
			unlike = max(unlike, math.Abs(one-two))
		}
	}
	return high - low, unlike
}

// TestLeatherCreasesFromItsButtons
//
//	tests: cushion.creased
//	behaviour: a plush cover has creases a millimetre deep, and no two puffs have the same
//	ft:id=manufacture.vehicle_cushion.leather_creases_from_its_buttons
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if one puff's creases were used for all of them.
func TestLeatherCreasesFromItsButtons(t *testing.T) {
	if deep, unlike := creaseDepth(1); deep < .001 || unlike < deep/3 {
		t.Errorf("creases are %.5f m deep, and differ by %.5f", deep, unlike)
	}
}

// TestThinFoamHardlyCreases
//
//	tests: cushion.creased
//	behaviour: a cover on thin foam lies flat between its buttons
//	anti-test of: TestLeatherCreasesFromItsButtons
//	ft:id=manufacture.vehicle_cushion.thin_foam_hardly_creases
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// Creases that took no notice of plush would pass the other.
func TestThinFoamHardlyCreases(t *testing.T) {
	if deep, _ := creaseDepth(0); deep > .0003 {
		t.Errorf("creases are %.5f m deep on thin foam", deep)
	}
}

// turnBetween is how far a loose cushion's cover turns, in degrees, from one
// place on it to another.
func turnBetween(x, y, toX, toY float64) float64 {
	plush := .8
	made := cushion{wide: .6, tall: .6, deep: .165, seed: 3,
		square: cushionCorner, cover: vehicleUpholstery{Plush: &plush}}
	one, two := made.facing(x, y, probeStep), made.facing(toX, toY, probeStep)
	return math.Acos(clamp(one.Dot(two), -1, 1)) / maths.Degree
}

// TestALooseCushionHasNoMitre
//
//	tests: cushion.risen
//	behaviour: the cover turns gently across the line in from a corner
//	ft:id=manufacture.vehicle_cushion.a_loose_cushion_has_no_mitre
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong at one place only, so the line is walked.
func TestALooseCushionHasNoMitre(t *testing.T) {
	for i := range 9 {
		along := .10 + .02*float64(i)
		got := turnBetween(along+.0014, along-.0014, along-.0014, along+.0014)
		if got > 6 {
			t.Errorf("at %.2f m the cover turns %.1f degrees", along, got)
		}
	}
}

// TestAnEdgeTurnsOver
//
//	tests: cushion.risen
//	behaviour: over the last few millimetres to its edge the cover does turn sharply
//	anti-test of: TestALooseCushionHasNoMitre
//	ft:id=manufacture.vehicle_cushion.an_edge_turns_over
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A measure that never saw a turn would pass the other.
func TestAnEdgeTurnsOver(t *testing.T) {
	if got := turnBetween(.294, 0, .298, 0); got < 6 {
		t.Errorf("at its edge the cover turns %.1f degrees", got)
	}
}

// TestACamelsBackRisesInTheMiddle
//
//	tests: cushion.bent
//	behaviour: the top edge rises by what is asked in the middle, inside the box
//	ft:id=manufacture.vehicle_cushion.a_camels_back_rises_in_the_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the box were left as a plain cushion's.
func TestACamelsBackRisesInTheMiddle(t *testing.T) {
	spec := buttonedTo(1)
	spec.Upholstery.Camel = .15
	item := vehiclePart{spec: spec}
	box, err := item.localBounds()
	if err != nil {
		t.Fatal(err)
	}
	top := 0.
	for _, piece := range cushionPieces(spec) {
		for _, f := range piece.skin() {
			for _, p := range f {
				top = max(top, p.Y)
				if p.X < box.Min.X || p.Y < box.Min.Y || p.Z < box.Min.Z ||
					p.X > box.Max.X || p.Y > box.Max.Y || p.Z > box.Max.Z {
					t.Fatalf("%v lies outside %v", p, box)
				}
			}
		}
	}
	if math.Abs(top-(.28+.15)) > .003 {
		t.Errorf("the top is at %.4f m", top)
	}
}

// TestACamelsShouldersStayDown
//
//	tests: cushion.bent, cushion.unbent
//	behaviour: the foot and the ends of the top stay where they were, and unbending undoes the bend
//	anti-test of: TestACamelsBackRisesInTheMiddle
//	ft:id=manufacture.vehicle_cushion.a_camels_shoulders_stay_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A whole cushion lifted up would pass the other.
func TestACamelsShouldersStayDown(t *testing.T) {
	spec := buttonedTo(1)
	spec.Upholstery.Camel = .15
	made := spec.cushion()
	for _, p := range []maths.Vec{{Y: -.28}, {X: .55, Y: .28}, {X: -.55, Y: .28}} {
		if got := made.bent(p); got.Sub(p).Len() > 1e-9 {
			t.Errorf("%v moved to %v", p, got)
		}
	}
	p := maths.V(.12, .1, .05)
	if got := made.unbent(made.bent(p)); got.Sub(p).Len() > 1e-9 {
		t.Errorf("%v came back as %v", p, got)
	}
}

// napped is how light a nap is over a square of the face, at even steps.
func napped(skin hide, x, y, side float64) (mean, spread float64) {
	const steps = 40
	var squares float64
	for i := range steps {
		for j := range steps {
			got := skin.At(maths.V(x+side*float64(i)/steps,
				y+side*float64(j)/steps, .13)).R
			mean += got / (steps * steps)
			squares += got * got / (steps * steps)
		}
	}
	return mean, math.Sqrt(max(0, squares-mean*mean))
}

// TestANapHasNoBlots
//
//	tests: hide.brushed
//	behaviour: squares of 5 cm of a plain nap are all nearly as light as one another
//	ft:id=manufacture.vehicle_cushion.a_nap_has_no_blots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the squares were larger than the blots were: those were
// 8 to 13 cm, and set one square a fifth and more from the next.
func TestANapHasNoBlots(t *testing.T) {
	skin := hide{base: maths.Grey(.2), nap: true,
		over: upholstered(vehicleUpholstery{}).cushion()}
	low, high := math.Inf(1), 0.
	for i := range 10 {
		mean, _ := napped(skin, -.5+float64(i)*.1, 0, .05)
		low, high = min(low, mean), max(high, mean)
	}
	if high > 1.12*low {
		t.Errorf("one square is %.4f and another %.4f", low, high)
	}
}

// TestANapIsNotFlat
//
//	tests: hide.brushed
//	behaviour: within one square the pile still shows
//	anti-test of: TestANapHasNoBlots
//	ft:id=manufacture.vehicle_cushion.a_nap_is_not_flat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// One flat colour would pass the other.
func TestANapIsNotFlat(t *testing.T) {
	skin := hide{base: maths.Grey(.2), nap: true,
		over: upholstered(vehicleUpholstery{}).cushion()}
	if mean, spread := napped(skin, 0, 0, .05); spread < .02*mean {
		t.Errorf("a nap of %.4f varies by %.5f", mean, spread)
	}
}

// upholsteryFile is a vehicle of one cushion with the thread given.
func upholsteryFile(thread string) []byte {
	return []byte(`{version: 1, name: seat, paint: [0, 0, 0], trim: [0, 0, 0],
parts: [{name: seat, shape: cushion, finish: alcantara, size: [0.5, 0.5, 0.08],
  upholstery: {plush: 0.05, quilt: {pattern: fork, size: 0.03, thread: ` + thread + `},
    topstitch: {edge: 0.014, seams: [[-1, 0, 1, 0]]}}}]}`)
}

// TestAThreadIsAFinishOrAColour
//
//	tests: threadLook.UnmarshalYAML, vehiclePart.covered
//	behaviour: a thread may be named or given a colour, by the schema and the reader alike, and is drawn in it
//	ft:id=manufacture.vehicle_cushion.a_thread_is_a_finish_or_a_colour
//	ft:role=correctness
//	ft:inputs=inline;fixture:json
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if the colour were read and never reached the stitches, so
// the last piece of the made thing is asked what it is.
func TestAThreadIsAFinishOrAColour(t *testing.T) {
	schema, err := jsonschema.NewCompiler().
		Compile(filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for thread, want := range map[string]maths.Light{
		"brass": maths.RGB(.70, .45, .12), "[0.75, 0.42, 0.01]": maths.RGB(.75, .42, .01),
	} {
		raw := upholsteryFile(thread)
		var said any
		if err := yaml.Unmarshal(raw, &said); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(said); err != nil {
			t.Errorf("the schema refuses %s: %v", thread, err)
		}
		row, err := ReadVehicleProfile("seat.yaml", raw)
		if err != nil {
			t.Fatal(err)
		}
		made, err := Make(row, Sow(1))
		if err != nil {
			t.Fatal(err)
		}
		if got := made.native[len(made.native)-1].Material.Colour; got != want {
			t.Errorf("%s is drawn in %v", thread, got)
		}
	}
}

// TestAThreadOfNothingIsRefused
//
//	tests: threadLook.UnmarshalYAML, threadLook.check
//	behaviour: an unknown finish, two numbers and a colour past one are refused
//	anti-test of: TestAThreadIsAFinishOrAColour
//	ft:id=manufacture.vehicle_cushion.a_thread_of_nothing_is_refused
//	ft:role=correctness
//	ft:inputs=inline;fixture:json
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// A reader that took any word would pass the other and draw it pale.
func TestAThreadOfNothingIsRefused(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil || !json.Valid(raw) {
		t.Fatalf("the schema cannot be read: %v", err)
	}
	for _, thread := range []string{"string", "[0.5, 0.5]", "[0.5, 0.5, 1.5]"} {
		if _, err := ReadVehicleProfile("seat.yaml", upholsteryFile(thread)); err == nil {
			t.Errorf("%s was taken for a thread", thread)
		}
	}
}
