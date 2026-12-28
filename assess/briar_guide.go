package assess

import (
	"github.com/slayer-engine/manufactory/manufacture/briar"
	sassess "github.com/slayer-engine/scrith/assess"
)

// GuidePipe is the guide to the briar pipe.
const GuidePipe = "briar-pipe"

// pipeGuide is what the briar pipe takes. What real pipes have is recalled,
// not read; the captain's sizes are picked from a photograph. The keys are
// briar.FromValues'.
func pipeGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuidePipe,
			Summary: "A briar pipe with two gold bands. Its nought is the middle of the button, " +
				"the bowl forward along -Z and up +Y, so set it at the teeth. In a set, kind: " +
				"briar-pipe is the captain's; other shapes are built in Go with briar.FromValues.",
			Params: []sassess.ParamSpec{
				number(briar.KeyLength, "m", .095, .25, .145,
					"bowl's front to the button's end; 0.14 is an ordinary pipe (recalled)"),
				number(briar.KeyHeight, "m", .035, .07, .05,
					"heel to the top of the rim band; 0.05 is a full bowl (recalled)"),
				number(briar.KeyWidth, "m", .03, .056, .042,
					"across the belly; the chamber is about half of it (recalled)"),
				number(briar.KeyBend, "deg", 0, 45, 30,
					"how the shank rises; 0 is a straight billiard, 30 hangs from the teeth"),
				number(briar.KeyFill, "share", 0, 1, .5,
					"tobacco left in the chamber; 0 is smoked out and empty"),
				number(briar.KeyWear, "share", 0, 1, .5,
					"0 is new; 1 has rubbed the gold's high places low and browned the stem"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "captain", Summary: "the photograph's full bent billiard, half smoked",
					Values: sassess.SpecValues{briar.KeyLength: .145, briar.KeyHeight: .05,
						briar.KeyWidth: .042, briar.KeyBend: 30.0, briar.KeyFill: .5}},
				{Name: "straight-billiard", Summary: "the plain straight pipe (recalled)",
					Values: sassess.SpecValues{briar.KeyLength: .14, briar.KeyHeight: .048,
						briar.KeyWidth: .038, briar.KeyBend: 0.0, briar.KeyFill: .5}},
				{Name: "nosewarmer", Summary: "short and stubby, smoked close (recalled)",
					Values: sassess.SpecValues{briar.KeyLength: .105, briar.KeyHeight: .042,
						briar.KeyWidth: .04, briar.KeyBend: 0.0, briar.KeyFill: .5}},
			}},
		Usual: []Usual{
			{briar.KeyLength, .10, .17, .145, "shorter burns the nose and longer is a churchwarden (recalled)"},
			{briar.KeyHeight, .038, .058, .05, "a hand holds a bowl about this tall (recalled)"},
			{briar.KeyWidth, .032, .048, .042, "wider sits in the fist like an apple (recalled)"},
			{briar.KeyFill, .1, .9, .5, "a full or an empty chamber is a pipe not being smoked"},
		},
	}
}
