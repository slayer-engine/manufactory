package manufacture

import (
	"fmt"
	"maps"
	"slices"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/scrith/scene/thing"
)

// mechanismTitanium is the name of the finish that is bare titanium:
// scrith's measured metal, thing.Titanium, as a solid's finish. It is
// one of the finishes every profile has, beside the others in
// mechanismFinishes, and the schema lists it.
const mechanismTitanium = "titanium"

// titaniumGloss is how much of its measured mirror bare titanium gives:
// 0.85, the brushed finish's in scene/thing's finishes.yaml, as stock is
// left. Picked, by the cockpit work, 2026-12-15.
const titaniumGloss = 0.85

// titaniumSatin is how far bare titanium is from polished, for the
// highlights lamps leave on it: 0.5, the brushed finish's, a highlight
// dragged wide. Picked, by the cockpit work, 2026-12-15.
const titaniumSatin = 0.5

// titaniumSource is where the titanium finish's numbers come from: the
// metal's measured complex index, and the finish picked.
const titaniumSource = "titanium as P. B. Johnson and R. W. Christy " +
	"measured it, Phys. Rev. B 9, 5056-5070 (1974), from the " +
	"refractiveindex.info database (Polyanskiy, Scientific Data 11, 94, " +
	"2024), main/Ti/nk/Johnson.yml; the finish picked, from " +
	"scene/thing's finishes.yaml"

// paintedFinish is the kit's finish a solid wearing one of the
// profile's paints is checked as wearing: any, for the paint dresses it.
// It is "paint", the kit's own cover finish, picked, by the cockpit
// work, 2026-12-15.
const paintedFinish = "paint"

// dressTitanium puts the titanium finish among an assembly's finishes:
// scrith's measured titanium, thing.Titanium, as a material's Metal,
// brushed, named and cited.
func dressTitanium(finishes looks) {
	finishes[mechanismBareTitanium] = &thing.Material{
		Name: mechanismTitanium, Source: titaniumSource,
		Metal: thing.Titanium(), Gloss: titaniumGloss,
		Satin: titaniumSatin}
}

// paintedSolid is a solid as it is checked: one that names a paint of
// the maker's profile is checked as wearing the kit's paint finish, and
// any other solid as it is.
func (build *mechanismMaker) paintedSolid(solid mechanismSolid) mechanismSolid {
	if _, painted := build.paints[solid.Finish]; painted {
		solid.Finish = paintedFinish
	}
	return solid
}

// mechanismPaint is a paint a profile mixes for itself, for a part
// whose colour none of the kit's finishes has, as a cockpit's blue
// grey. Colour is its colour as a scheme writes one, a hash and six
// hexadecimal digits of srgb. Gloss is how glossy it dries, from
// nought, dead flat, to one.
type mechanismPaint struct {
	Colour string  `yaml:"colour"`
	Gloss  float64 `yaml:"gloss,omitempty"`
}

// profilePaints is the materials of the paints a profile writes, by
// name: each a material named "paint" and the paint's name, of the
// paint's colour, read as cluster's Scheme reads a role's colour, as
// linear light, with its gloss.
//
// A solid's `finish` may name one of the profile's paints wherever it
// may name one of the kit's finishes, in the profile's own parts and
// in the templates of its libraries, and wears that material. Two
// solids of one paint share one material.
//
// A paint's name is a mechanism's name: lower case letters, digits
// and hyphens, starting with a letter. It is an error, saying which
// paint and why, when a name is not one, when a name is already one
// of the kit's finishes or woods, when the colour does not read, or
// when the gloss is not finite or is outside nought to one. A profile
// with no paints gives none, and no error.
func profilePaints(
	written map[string]mechanismPaint) (map[string]*thing.Material, error) {
	made := make(map[string]*thing.Material, len(written))
	for _, name := range slices.Sorted(maps.Keys(written)) {
		paint := written[name]
		if !mechanismName.MatchString(name) {
			return nil, fmt.Errorf("paint %q is not a name: it is "+
				"lower case letters, digits and hyphens, "+
				"starting with a letter", name)
		}
		_, kit := mechanismFinishes[name]
		_, wood := oaks[name]
		if kit || wood {
			return nil, fmt.Errorf("paint %q is already a finish "+
				"of the kit", name)
		}
		scheme := cluster.Scheme{Name: name,
			Roles: map[string]string{name: paint.Colour}}
		colour, err := scheme.Light(name)
		if err != nil {
			return nil, fmt.Errorf("paint %q: %w", name, err)
		}
		// written so that not a number fails it too
		if !(paint.Gloss >= 0 && paint.Gloss <= 1) {
			return nil, fmt.Errorf("paint %q has gloss %v, which "+
				"is not from nought to one", name, paint.Gloss)
		}
		made[name] = &thing.Material{Name: "paint " + name,
			Colour: colour, Gloss: paint.Gloss}
	}
	return made, nil
}
