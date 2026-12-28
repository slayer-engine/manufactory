package assess

import (
	"fmt"

	sassess "github.com/slayer-engine/scrith/assess"
)

// CodeOddValue is a value a real one would not have. It is advice: the maker
// may well mean it.
const CodeOddValue = "odd-value"

// Usual is what real ones have for one key: the range they fall in, a good
// value to begin from, and why.
type Usual struct {
	Key               string
	Least, Most, Good float64
	Why               string
}

// Guide is what a constructor says of itself: every key it takes, whole
// starting points, and what is usual.
type Guide struct {
	sassess.SpecDescriptor
	Usual []Usual
}

// The families this package can describe.
const (
	GuideScrew = "screw"
	GuideWorn  = "worn"
	GuideGroom = "groom"
)

// Guides is every guide, for a caller who does not yet know what to ask for.
func Guides() []Guide {
	return []Guide{screwGuide(), wornGuide(), groomGuide(), pipeGuide(), coatGuide(), beardGuide(),
		vehicleGuide(), roundGuide(), factsGuide(),
		leadedWingGuide(), carapaceGuide(),
		emberGuide(), dialGuide(), cutGlassGuide(),
		throwGuide(),
		shapingGuide(), featuresGuide(), coachworkGuide(), longBlockGuide(),
		cockpitGuide(), trussGuide(), turboGuide(), turbineGuide(),
		plumeGuide(), rocketGuide(), manifoldGuide(), fittingsGuide(),
		jointsGuide(), yachtGuide(), sailGuide(), spinnakerGuide(),
		sailboatGuide(), wingGuide(), larderGuide(), clothGuide(), furGuide(),
		canidGuide(), parrotGuide(), walksGuide(), swimsGuide(),
		citrusGuide(), roomGuide(), animalWaysGuide(), livingEyesGuide(),
		weatherGuide(), groomingGuide(), headGuide(), faceGuide(),
		hairGuide(), frecklesGuide(), speechGuide()}
}

// GuideTo is one family's guide.
func GuideTo(family string) (Guide, error) {
	for _, guide := range Guides() {
		if guide.Family == family {
			return guide, nil
		}
	}
	return Guide{}, fmt.Errorf("%w: no guide to %q", ErrSeaworn, family)
}

// number is a parameter that takes a number.
func number(name, unit string, least, most, start float64, guidance string) sassess.ParamSpec {
	return sassess.ParamSpec{Name: name, Label: name, Kind: sassess.ParamFloat, Unit: unit,
		Default: start, Min: least, Max: most, Guidance: guidance}
}

// screwGuide is what the screw shape takes. Its ranges are recalled from
// merchant and naval practice, not read this session.
func screwGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideScrew,
			Summary: "A ship's screw: blades cut from a helix on a boss. In YAML, shape: screw with " +
				"size: [tip radius, boss radius, boss length] in metres, count: blades, and these under screw:",
			Params: []sassess.ParamSpec{
				number("pitch-ratio", "diameters", .3, 2.5, .8,
					"how far it would advance in one turn; a tanker's is low, a fast ship's over 1"),
				number("area-ratio", "of the disc", .2, 1.2, .65,
					"how much of the circle is blade; broad blades push hard and slowly without tearing the water"),
				number("skew-deg", "deg", 0, 90, 25,
					"how far the tip trails the root; more is quieter, and submarines have most"),
				number("wear", "share", 0, 1, 0,
					"nicks in the leading edge and bent tips; 0 is new, 1 is fifty years"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "supertanker", Summary: "five broad blades, slow and heavy", Values: sassess.SpecValues{
					"pitch-ratio": .75, "area-ratio": .72, "skew-deg": 30.0}},
				{Name: "tug", Summary: "four stubby blades for pushing", Values: sassess.SpecValues{
					"pitch-ratio": .9, "area-ratio": .6, "skew-deg": 10.0}},
				{Name: "submarine", Summary: "seven narrow swept blades, for quiet", Values: sassess.SpecValues{
					"pitch-ratio": 1.2, "area-ratio": .6, "skew-deg": 60.0}},
			}},
		Usual: []Usual{
			{"pitch-ratio", .55, 1.5, .8, "outside this a screw slips or stalls"},
			{"area-ratio", .35, 1.05, .65, "less is a set of paddles, more and the blades overlap"},
			{"boss-share", .14, .3, .2, "the boss is about a fifth of the tip's radius; bigger looks like a fan"},
			{"blades", 3, 7, 5, "ships have three to seven"},
		},
	}
}

// wornGuide is what a worn block takes.
func wornGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideWorn,
			Summary: "What the years do to a part. Put worn: under any part; metal rusts from its seams and " +
				"runs downward, bronze goes green, and the pattern carries on from part to part. Give every " +
				"part of one ship its own seed and nearly the same wear, or the forgotten one looks new.",
			Params: []sassess.ParamSpec{
				number("wear", "share", 0, 1, .8, "0 is new, .4 a working ship, .9 a ship nobody has refitted in decades"),
				number("rings", "share", 0, 1, .7, "the pale rings where barnacles used to be; a real whale has more of them than live ones"),
				{Name: "plates", Label: "plates", Kind: sassess.ParamBool, Default: false,
					Guidance: "true on hulls and sails lying along Z, to paint seams and rivets; false on pipes and fittings"},
				{Name: "planks", Label: "planks", Kind: sassess.ParamBool, Default: false,
					Guidance: "true on a timber deck: boards along Z with tar between; give the part its varnished colour, a dark one"},
			},
			Presets: []sassess.SpecPreset{
				{Name: "working-ship", Summary: "used, and looked after", Values: sassess.SpecValues{"wear": .35, "rings": .2}},
				{Name: "old-warhorse", Summary: "fifty years, seldom docked", Values: sassess.SpecValues{"wear": .95, "rings": .9}},
			}},
		Usual: []Usual{
			{"scar-deep-over-wide", .3, 1.2, .85, "a gouge deeper than it is wide reads as a crack, and a shallow one as a dent"},
		},
	}
}

// groomGuide is what one coat of a groom takes.
func groomGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideGroom,
			Summary: "Things that grow on a part. Put a list under groom:, one coat to a line. Growth in the sea " +
				"crowds: most of the hull is bare and a few places are thick with it. So keep cover low and " +
				"per-square-metre high.",
			Params: []sassess.ParamSpec{
				{Name: "grow", Label: "grow", Kind: sassess.ParamEnum, Default: "barnacle",
					Choices: []string{"barnacle", "mussel", "weed"}, Guidance: "what it is"},
				number("per-square-metre", "", 0, 400, 75, "how many are tried for inside a colony; crowding stops the rest"),
				number("least", "m", 0, 20, .08, "the smallest, across; the young ones at a colony's edge"),
				number("most", "m", 0, 20, .3, "the largest, across; a whale's barnacle is under a tenth, and a story's may be a foot"),
				number("patch", "m", 0, 1000, 2.4, "how big a colony is; a few metres on a ship"),
				number("cover", "share", 0, 1, .07, "how much of the part colonies take"),
				number("under", "share", 0, 1, .3, "keeps it to undersides, away from the sun"),
				number("fore", "share", 0, 1, .3, "keeps it to edges that meet the water, where food goes by"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "whale-barnacles", Summary: "crowded, on leading edges", Values: sassess.SpecValues{
					"grow": "barnacle", "per-square-metre": 75.0, "least": .08, "most": .32, "patch": 2.2, "cover": .08}},
				{Name: "mussel-beds", Summary: "small tight beds underneath", Values: sassess.SpecValues{
					"grow": "mussel", "per-square-metre": 130.0, "least": .1, "most": .22, "patch": 1.3, "cover": .03, "under": .5, "fore": 0.0}},
				{Name: "trailing-weed", Summary: "long fronds, a few to a patch", Values: sassess.SpecValues{
					"grow": "weed", "per-square-metre": 9.0, "least": .3, "most": 1.4, "patch": 3.2, "cover": .12, "under": 0.0}},
			}},
		Usual: []Usual{
			{"cover", .01, .25, .07, "past a quarter the hull is lost under it"},
			{"patch", .8, 8, 2.4, "smaller colonies read as speckle, and larger ones as a coat of paint"},
		},
	}
}

// SeawornSpec is the values one of the guided families was given.
type SeawornSpec struct {
	Family string
	Where  string // where in the part they are written, as "groom[1]"
	Values map[string]float64
}

// odd finds values that real ones do not have, and says what they do.
func odd(subject sassess.Subject) []sassess.Finding {
	var found []sassess.Finding
	seaworn(subject, func(ref sassess.PartRef, part SeawornPart) {
		for _, spec := range part.Specs {
			guide, err := GuideTo(spec.Family)
			if err != nil {
				continue
			}
			for _, usual := range guide.Usual {
				value, said := spec.Values[usual.Key]
				if !said || value >= usual.Least && value <= usual.Most {
					continue
				}
				limit, low := usual.Most, value < usual.Least
				if low {
					limit = usual.Least
				}
				found = append(found, sassess.Finding{Code: CodeOddValue,
					Severity: sassess.SeverityAdvisory, PartPath: ref.Path, Region: regionOf(ref.Bounds),
					Measurement: sassess.Measurement{Quantity: usual.Key, Measured: value, Limit: limit, Minimum: low},
					Message: fmt.Sprintf("%s of %s is %.3g; real ones run from %.3g to %.3g", usual.Key,
						spec.Where, value, usual.Least, usual.Most),
					Hint: fmt.Sprintf("%s. Try %.3g", usual.Why, usual.Good)})
			}
		}
	})
	return found
}
