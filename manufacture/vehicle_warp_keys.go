package manufacture

import (
	"fmt"
	"slices"
	"strings"
)

// warpKey is a key that only some shapes read, and whether a part gives it.
type warpKey struct {
	name   string
	given  bool
	shapes []string
}

// warpKeys are the keys of a part that only Warp shapes, or some of them,
// read. The schema says the same.
func (spec *vehiclePartSpec) warpKeys() []warpKey {
	none := [3]float64{}
	tube := []string{"warp-tube"}
	hollow := []string{"warp-tube", "warp-sweep"}
	along := []string{"warp-sweep", "warp-profile"}
	profile := []string{"warp-profile"}
	solids := []string{"warp-tube", "warp-sweep", "warp-profile", "warp-coons"}
	return []warpKey{
		{"end", spec.End != none, tube},
		{"start-radius", spec.StartRadius != 0, tube},
		{"end-radius", spec.EndRadius != 0, tube},
		{"inner-end-radius", spec.InnerEndRadius != 0, tube},
		{"inner-start-radius", spec.InnerStartRadius != 0, hollow},
		{"open-ends", spec.OpenEnds, hollow},
		{"knots", len(spec.Knots) > 0, along},
		{"start-profile", spec.StartProfile != none, profile},
		{"end-profile", spec.EndProfile != none, profile},
		{"twist-deg", spec.TwistDeg != 0, profile},
		{"start-rake", spec.StartRake != none, profile},
		{"end-rake", spec.EndRake != none, profile},
		{"coons", spec.Coons != nil, []string{"warp-coons"}},
		{"combine", len(spec.Combine) > 0, solids},
		{"subtract", len(spec.Subtract) > 0, solids},
	}
}

// checkWarpKeys refuses a key that the part's shape does not read, so that a
// cut or a radius is never dropped without a word.
func (spec *vehiclePartSpec) checkWarpKeys() error {
	for _, key := range spec.warpKeys() {
		if !key.given || slices.Contains(key.shapes, spec.Shape) {
			continue
		}
		hint := ""
		switch {
		case key.name == "subtract" && spec.Shape == "body":
			hint = "; cut a body with openings"
		case strings.HasSuffix(key.name, "-radius") && spec.Shape == "warp-sweep":
			hint = "; a sweep takes radius"
		}
		return fmt.Errorf("%s does nothing on shape %s, only on %s%s",
			key.name, spec.Shape, strings.Join(key.shapes, ", "), hint)
	}
	return nil
}
