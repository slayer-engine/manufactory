package assess

import (
	_ "embed"

	"github.com/slayer-engine/manufactory/manufacture/plants/citrus"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// GuideCitrus is the guide to the citrus trees and to what goes wrong with
// a tree that is built and not grown.
const GuideCitrus = "citrus"

//go:embed citrus_guide.md
var citrusText string

// citrusGuide is what a row of the citrus book takes, by its own keys.
func citrusGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideCitrus,
			Summary: citrusText,
			Params: []sassess.ParamSpec{
				number("trunk.clear", "m", .05, 2, .40,
					"soil to the lowest fork; short, as it was headed low"),
				number("trunk.girth", "m", .004, .2, .021,
					"the trunk's radius over the graft"),
				number("head.wide", "m", .08, 3, .37,
					"half the width it was once clipped to"),
				number("head.tall", "m", .08, 3, .42,
					"half the height it was once clipped to"),
				number("head.grown-out", "m", 0, 1, .115,
					"how far shoots have run past the clipping; nought is a ball"),
				number("head.crowding", "m", 0, .5, .034,
					"how near twigs may grow; more makes more gaps"),
				number("leaf.internode", "m", .004, .1, .0185,
					"from leaf to leaf along a twig; less is a thicker head"),
				number("fruit.width", "of its length", .4, 1.3, .70,
					"a lemon is .7, a calamondin a little over 1"),
				number("fruit.nipple", "of its length", 0, .25, .105,
					"how far a lemon's point stands; nought for a round fruit"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "lemon", Summary: "the book's own row, citrus-limon",
					Values: sassess.SpecValues{"trunk.clear": .40,
						"trunk.girth": .021, "fruit.width": .70,
						"fruit.nipple": .105}},
				{Name: "calamondin",
					Summary: "doc/examples/citrus-calamondin.yaml, whole",
					Values: sassess.SpecValues{"trunk.clear": .22,
						"trunk.girth": .013, "head.wide": .24,
						"head.tall": .27, "head.grown-out": .06,
						"head.crowding": .020, "leaf.internode": .012,
						"fruit.width": 1.06, "fruit.nipple": 0.0}},
			}},
		Usual: []Usual{
			{"trunk.clear", .15, .9, .40,
				"in a tub it is headed low; taller is a street tree (picked)"},
			{"head.crowding", .012, .08, .034,
				"none is a hedge and more is a bare tree (picked)"},
			{"fruit.width", .55, 1.15, .70,
				"narrower is a pepper and wider a pumpkin (picked)"},
		},
	}
}

// CrownFindings are the faults of a tree that is built and not grown, as
// findings: its leaves like scales or in rows, its fruit pinned on, and
// nothing inside it. Any tree may be asked, whoever made it.
func CrownFindings(path string, stand citrus.Stand) []sassess.Finding {
	var found []sassess.Finding
	for _, one := range citrus.Faults(stand) {
		found = append(found, sassess.Finding{Code: one.Name,
			Severity: sassess.SeverityWarning, PartPath: path,
			Region:  sassess.Region{Area: crownOf(stand)},
			Message: one.String(), Hint: one.Do})
	}
	return found
}

// crownOf is the box of a tree's leaves.
func crownOf(stand citrus.Stand) maths.Box {
	if len(stand.Leaves) == 0 {
		return maths.NewBox(stand.Foot, stand.Foot)
	}
	low, high := stand.Leaves[0].Base, stand.Leaves[0].Base
	for _, one := range stand.Leaves {
		at := one.Base
		low = maths.V(min(low.X, at.X), min(low.Y, at.Y), min(low.Z, at.Z))
		high = maths.V(max(high.X, at.X), max(high.Y, at.Y),
			max(high.Z, at.Z))
	}
	return maths.NewBox(low, high)
}
