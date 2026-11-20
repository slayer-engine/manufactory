package cities

import (
	"math"
	"testing"
)

// drawnYurt is the yurt drawn for a level, or the test's end.
func drawnYurt(t *testing.T, level Detail) []Rendered {
	t.Helper()
	design, err := YurtAt(level)
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := design.Rendered(level)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

func TestTheDemoYurtIsDrawnInMorePartsThanTheQuickOne(t *testing.T) {
	quick, demo := drawnYurt(t, "quick"), drawnYurt(t, "demo")
	if len(demo) <= len(quick) {
		t.Errorf("%d parts at the demo level and %d quick", len(demo),
			len(quick))
	}
}

func TestTheYurtBelowTheDemoLevelIsTheYurtAsItWas(t *testing.T) {
	old, err := Yurt()
	if err != nil {
		t.Fatal(err)
	}
	for _, level := range []Detail{"hull", "clumps", "quick"} {
		before, err := old.Rendered(level)
		if err != nil {
			t.Fatal(err)
		}
		if digest(before) != digest(drawnYurt(t, level)) {
			t.Errorf("the %s level changed", level)
		}
		if len(before) != len(yurtRoles) {
			t.Errorf("%d parts at the %s level, want %d", len(before),
				level, len(yurtRoles))
		}
		for index, role := range yurtRoles {
			want, err := Material(role)
			if err != nil {
				t.Fatal(err)
			}
			if before[index].Material != want {
				t.Errorf("%s: part %d is not of the %s role", level, index,
					role)
			}
		}
	}
}

// yurtRoles are the roles of the four parts a yurt has below the demo
// level, in order: the wall, the roof, the crown and the door.
var yurtRoles = []Role{RoleFrame, RoleCover, RoleCrown, RoleDoor}

func TestEveryPartOfTheDemoYurtIsInsideTheYurtsEnvelope(t *testing.T) {
	out := mustChoose(t, "wall-radius") + mustChoose(t, "yurt-reach")
	top := mustChoose(t, "roof-top") + mustChoose(t, "crown-rise")
	for index, one := range drawnYurt(t, "demo") {
		low, high := reach(one)
		if low.Y < -tolerance || high.Y > top+tolerance {
			t.Errorf("part %d (%s) spans %v to %v up, want 0 to %v", index,
				one.Mesh.Name, low.Y, high.Y, top)
		}
		for _, triangle := range one.Mesh.Triangles {
			for _, corner := range triangle {
				placed := one.Place.Out(corner)
				if math.Hypot(placed.X, placed.Z) > out+tolerance {
					t.Fatalf("part %d (%s) reaches %v out, past %v", index,
						one.Mesh.Name, math.Hypot(placed.X, placed.Z), out)
				}
			}
		}
	}
}

func TestTheSameYurtIsDrawnEachTime(t *testing.T) {
	if digest(drawnYurt(t, "demo")) != digest(drawnYurt(t, "demo")) {
		t.Error("two draws of the demo yurt differ")
	}
}

func TestTheDemoYurtHasEveryPartOfItsDecomposition(t *testing.T) {
	drawn := drawnYurt(t, "demo")
	stations := int(math.Round(2 * math.Pi * mustChoose(t, "wall-radius") /
		mustChoose(t, "lattice-slat-pitch")))
	for part, want := range map[string]int{
		"slat": 2 * stations, "pole": int(mustChoose(t, "pole-count")),
		"toono":  int(mustChoose(t, "toono-segments")),
		"spoke":  int(mustChoose(t, "toono-spokes")),
		"hub":    1,
		"rope":   int(mustChoose(t, "rope-count")),
		"band":   int(mustChoose(t, "band-count")) + 1,
		"felt":   int(mustChoose(t, "felt-layers")),
		"rail":   1,
		"jamb":   2,
		"lintel": 1,
		"panel":  int(mustChoose(t, "door-panels")),
	} {
		if got := len(named(drawn, part)); got != want {
			t.Errorf("%d %s parts, want %d", got, part, want)
		}
	}
}

func TestEveryPartOfTheDemoYurtIsAClosedSolidWoundOutward(t *testing.T) {
	for index, one := range drawnYurt(t, "demo") {
		if !closed(one.Mesh) || volume(one.Mesh) <= 0 {
			t.Errorf("part %d (%s) is not a closed solid wound outward",
				index, one.Mesh.Name)
		}
	}
}

func TestTheSlatsOfTheKhanaStayInsideTheWallsHeightAndCrossInTwoLeans(
	t *testing.T) {
	height := mustChoose(t, "wall-height")
	var leans [2]int
	for _, slat := range named(drawnYurt(t, "demo"), "slat") {
		low, high := reach(slat)
		if low.Y < -tolerance || high.Y > height+tolerance {
			t.Fatalf("a slat spans %v to %v up, in a wall %v high", low.Y,
				high.Y, height)
		}
		leans[leanOf(slat)]++
	}
	if leans[0] == 0 || leans[0] != leans[1] {
		t.Errorf("%d slats lean one way and %d the other", leans[0], leans[1])
	}
}

// leanOf is 0 or 1: which way a slat leans, from where its top corner
// stands against its bottom corner, going round the wall.
func leanOf(slat Rendered) int {
	low, high := math.Inf(1), math.Inf(-1)
	var foot, head float64
	for _, triangle := range slat.Mesh.Triangles {
		for _, corner := range triangle {
			placed := slat.Place.Out(corner)
			if placed.Y < low {
				low, foot = placed.Y, math.Atan2(placed.X, placed.Z)
			}
			if placed.Y > high {
				high, head = placed.Y, math.Atan2(placed.X, placed.Z)
			}
		}
	}
	if math.Remainder(head-foot, 2*math.Pi) > 0 {
		return 1
	}
	return 0
}

func TestTheRoofPolesRunFromTheWallsTopToTheCrown(t *testing.T) {
	thickness := mustChoose(t, "pole-thickness")
	for _, pole := range named(drawnYurt(t, "demo"), "pole") {
		low, high := reach(pole)
		if math.Abs(high.Y-mustChoose(t, "roof-top")) > thickness ||
			low.Y > mustChoose(t, "wall-height") ||
			low.Y < mustChoose(t, "wall-height")-mustChoose(t, "pole-overhang") {
			t.Fatalf("a pole spans %v to %v up", low.Y, high.Y)
		}
	}
}

func TestTheFeltIsLaidInSheetsEachStandingOutOfTheLast(t *testing.T) {
	last := math.Inf(-1)
	for _, sheet := range named(drawnYurt(t, "demo"), "felt") {
		foot, _ := reach(sheet)
		if foot.Y <= last {
			t.Fatalf("a sheet of felt begins %v up, after one beginning %v",
				foot.Y, last)
		}
		last = foot.Y
	}
	if got := len(partsOf(t, drawnYurt(t, "demo"), RoleCover)); got !=
		2+int(mustChoose(t, "felt-layers")) {
		t.Errorf("%d parts of felt, want the lining, the roof and the sheets",
			got)
	}
}

func TestAYurtsDoorHasAFrameAndPaintedPanelsOfTheirOwnRoles(t *testing.T) {
	drawn := drawnYurt(t, "demo")
	if got := len(partsOf(t, drawn, RoleDoorFrame)); got != 3 {
		t.Errorf("%d parts of the door frame, want two jambs and a lintel",
			got)
	}
	if got := len(partsOf(t, drawn, RolePaint)); got !=
		int(mustChoose(t, "door-panels")) {
		t.Errorf("%d painted panels", got)
	}
}
