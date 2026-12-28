// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/scene/texture"
)

// TestAtTheDemoLevelWallsArePlasterAndShuttersAndDoorsAreTimber
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: demo plaster is only on walls and masonry parts, and wood textures are named timber
//	ft:id=manufacture.facadesurface.at_the_demo_level_walls_are_plaster_and_shutters_and_doors_are_timber
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAtTheDemoLevelWallsArePlasterAndShuttersAndDoorsAreTimber(t *testing.T) {
	drawn := terraceAt(t, "portofino", 3, "demo")
	plaster, timber := 0, 0
	for _, one := range drawn {
		switch one.Material.Texture.(type) {
		case texture.Dusted:
			plaster++
			if !slices.Contains([]string{"wall", "cornice", "chimney", "balcony", "spandrel"},
				one.Mesh.Name) {
				t.Errorf("plaster on a %s", one.Mesh.Name)
			}
		case texture.Wood:
			timber++
			if !strings.HasSuffix(one.Material.Name, "timber") {
				t.Errorf("timber named %q", one.Material.Name)
			}
		}
	}
	if plaster == 0 || timber == 0 {
		t.Errorf("%d plaster parts and %d timber parts", plaster, timber)
	}
}

// TestPlasterHasABumpAndTheRevealIsDeeperThanTheFrame
//
//	tests: drawer.finish, drawer.fixed
//	behaviour: demo plaster is bumped and window lights sit a reveal behind the face, quick is smooth
//	ft:id=manufacture.facadesurface.plaster_has_a_bump_and_the_reveal_is_deeper_than_the_frame
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlasterHasABumpAndTheRevealIsDeeperThanTheFrame(t *testing.T) {
	fine := drawerOf(t, "portofino", 1).finish()
	drawn := terraceAt(t, "portofino", 3, "demo")
	bumped := 0
	for _, one := range drawn {
		if _, plaster := one.Material.Texture.(texture.Dusted); plaster &&
			one.Material.Crinkle != nil && one.Material.Crinkle.Slope > 0 {
			bumped++
		}
	}
	if bumped == 0 {
		t.Error("no plaster has a bump")
	}
	reveal := drawerOf(t, "portofino", 1).fixed("reveal-depth")
	for _, frame := range named(drawn, "frame") {
		low, high := reach(frame)
		if high.Z-low.Z > fine.FrameDepth+tolerance {
			t.Fatalf("a frame bar %v deep, set back %v", high.Z-low.Z,
				fine.FrameDepth)
		}
	}
	_, topFront := reach(named(drawn, "cornice")[0])
	front := topFront.Z - fine.CorniceProud
	for _, light := range named(drawn, "light") {
		if low, _ := reach(light); low.Z > front-reveal+tolerance {
			t.Fatalf("a light at z %v, the face at %v, the reveal %v deep",
				low.Z, front, reveal)
		}
	}
	for _, one := range terraceAt(t, "portofino", 3, "quick") {
		if one.Material.Crinkle != nil {
			t.Fatal("a quick surface has a bump")
		}
	}
}

// TestBelowTheDemoLevelNoSurfaceHasATexture
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: no hull or quick terrace surface has a texture
//	ft:id=manufacture.facadesurface.below_the_demo_level_no_surface_has_a_texture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestBelowTheDemoLevelNoSurfaceHasATexture(t *testing.T) {
	for _, level := range []Detail{"hull", "quick"} {
		for _, one := range terraceAt(t, "portofino", 3, level) {
			if one.Material.Texture != nil {
				t.Fatalf("a %s at %s has a texture", one.Mesh.Name, level)
			}
		}
	}
}

// TestPlasterIsTheWallsColourWithADarkerStain
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: demo plaster is the wall's own colour with a stain less red
//	ft:id=manufacture.facadesurface.plaster_is_the_walls_colour_with_a_darker_stain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlasterIsTheWallsColourWithADarkerStain(t *testing.T) {
	for _, one := range terraceAt(t, "portofino", 3, "demo") {
		dusted, plastered := one.Material.Texture.(texture.Dusted)
		if !plastered {
			continue
		}
		if dusted.Rock != one.Material.Colour ||
			!(dusted.Dust.R < dusted.Rock.R) {
			t.Fatalf("plaster %+v on a wall of colour %v", dusted,
				one.Material.Colour)
		}
		return
	}
	t.Error("no plaster at the demo level")
}
