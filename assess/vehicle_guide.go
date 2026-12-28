package assess

import (
	"fmt"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideVehicle is the guide to the poses and variants of the vehicles.
const GuideVehicle = "vehicle"

// taken is one vehicle or boat with a choice to make: whether it is a
// pose or a variant, and the names, the default first.
type taken struct {
	model, what string
	names       []string
}

// vehicleChoices are every choice there is. manufacture imports this
// package, so they are written here; a test holds them to manufacture.
var vehicleChoices = []taken{
	{"alfa", "variant", []string{"bare", "painted"}},
	{"architeuthis-dog-lift", "pose",
		[]string{"down", "going-down", "going-up", "ride", "shut", "supper",
			"up"}},
	{"architeuthis-observation-deck", "pose",
		[]string{"shut", "canopy-open", "hatch-open"}},
	{"architeuthis-outer-hull", "pose",
		[]string{"garage-shut", "garage-open", "garage-roof-open"}},
	{"architeuthis-ornithopter", "pose", []string{"parked", "boarding",
		"carrying", "cutaway", "descent", "flight", "take-off"}},
	{"b-1", "pose", []string{"spread", "swept"}},
	{"b-1", "variant", []string{"b", "r"}},
	{"black-j", "pose", []string{"upright", "sailing"}},
	{"comanche-100", "pose", []string{"upright", "full-send", "reaching"}},
	{"comanche-100", "variant",
		[]string{"bare-poles", "under-sail", "under-spinnaker"}},
	{"endeavour-1934", "pose",
		[]string{"sailing", "port-tack", "spinnaker", "upright"}},
	{"endeavour-1934", "variant", []string{"full-sail", "bare-poles"}},
	{"f-14", "pose", []string{"spread", "swept"}},
	{"ferry", "pose", []string{"under-way", "at-anchor"}},
	{"fishing-boat", "pose", []string{"under-way", "at-anchor"}},
	{"sampan", "pose", []string{"under-way", "at-anchor"}},
	{"wolseley-hornet-special", "variant",
		[]string{"locker", "outside-spare"}},
}

// vehicleGuide is what each vehicle and boat that has a choice takes,
// with a preset for every choice that is not a default.
func vehicleGuide() Guide {
	poses, variants := []string{""}, []string{""}
	var presets []sassess.SpecPreset
	for _, one := range vehicleChoices {
		if one.what == "pose" {
			poses = withChoices(poses, one.names)
		} else {
			variants = withChoices(variants, one.names)
		}
		presets = append(presets, presetsOf(one)...)
	}
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideVehicle,
		Summary: "A vehicle or boat is one name. Ask the registry for it and " +
			"say how it stands with Options.Pose, and which of its kind it is " +
			"with Options.Variant; left empty, each is the default. A name " +
			"not listed here takes neither. A part of a cluster or a roof " +
			"says them after its name, as alfa variant=painted or b-1 " +
			"pose=swept variant=r.",
		Params: []sassess.ParamSpec{
			choice("pose", poses, "wings spread or swept; under way or at "+
				"anchor, which changes the lamps"),
			choice("variant", variants, "a later model of the airframe, or "+
				"another finish"),
		},
		Presets: presets}}
}

// choice is a parameter that takes one of some names, or none.
func choice(name string, names []string, guidance string) sassess.ParamSpec {
	return sassess.ParamSpec{Name: name, Label: name, Kind: sassess.ParamEnum,
		Default: "", Choices: names, Guidance: guidance}
}

// withChoices adds the names a kind takes to all the names, each once.
func withChoices(all, more []string) []string {
	for _, name := range more {
		if !slices.Contains(all, name) {
			all = append(all, name)
		}
	}
	return all
}

// presetsOf are a kind's choices past the default, which comes first.
func presetsOf(one taken) []sassess.SpecPreset {
	var presets []sassess.SpecPreset
	for _, name := range one.names[1:] {
		presets = append(presets, sassess.SpecPreset{
			Name: one.model + " " + name,
			Summary: fmt.Sprintf("%s takes %ss %s; %s is the default",
				one.model, one.what, strings.Join(one.names, ", "),
				one.names[0]),
			Values: sassess.SpecValues{one.what: name}})
	}
	return presets
}
