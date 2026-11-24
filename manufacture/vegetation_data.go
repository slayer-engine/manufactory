package manufacture

import (
	_ "embed"
	"fmt"
	"reflect"
	"strings"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/maths"
	"gopkg.in/yaml.v3"
)

//go:embed plant-profiles.yaml
var plantProfilesRaw []byte

//go:embed plant-choices.yaml
var plantChoicesRaw []byte

var plantChoices = readPlantChoices(plantChoicesRaw)
var plantProfiles = readPlantProfiles(plantProfilesRaw)

// plantProfile is a private, authored construction book, not a growth survey.
type plantProfile struct {
	cells                                         *plantCellStore
	Kind, Form, Status, By, Date, Source          string
	Scale                                         struct{ Minimum, Maximum float64 }
	Slenderness, Trunk, Reach, Contraction, Taper float64
	RadiusPower                                   float64 `yaml:"radius-power"`
	Fork, Twist, Upward                           float64
	LeaderGain                                    float64 `yaml:"leader-gain"`
	StemSpread                                    float64 `yaml:"stem-spread"`
	Orders, Children, Stems                       int
	Leader, Deciduous                             bool
	Bark, Green, Autumn, Dry                      maths.Light
	LeafShape                                     string  `yaml:"leaf-shape"`
	LeafLength                                    float64 `yaml:"leaf-length"`
	LeafWidth                                     float64 `yaml:"leaf-width"`
	LeafThickness                                 float64 `yaml:"leaf-thickness"`
	Lobes                                         int
	LobeDepth                                     float64 `yaml:"lobe-depth"`
	CellLength                                    float64 `yaml:"cell-length"`
	CellSpacing                                   float64 `yaml:"cell-spacing"`
	TwigCount                                     int     `yaml:"twig-count"`
	TwigLength                                    float64 `yaml:"twig-length"`
	TwigRadius                                    float64 `yaml:"twig-radius"`
	LeafPairs                                     int     `yaml:"leaf-pairs"`
	RosetteLeaves                                 int     `yaml:"rosette-leaves"`
	RosetteAngle                                  float64 `yaml:"rosette-angle"`
	Roots                                         *plantRoots
}

// PlantProfiles is a checked book of species profiles. Its data is private
// so a constructed plant is independent of later edits to the source bytes.
type PlantProfiles struct{ profiles map[string]plantProfile }

// readPlantBook checks the common YAML boundary once for each family:
// one bounded document, no nulls or merges, required numeric values, and
// only fields declared by the profile type. The returned rows own their data.
func readPlantBook[T any](file string, raw []byte, optional func(*yaml.Node, string) bool) ([]T, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized plant profile book", file)
	}
	if err := profileNumbersPresent(file, raw, reflect.TypeOf((*T)(nil)).Elem(), optional); err != nil {
		return nil, err
	}
	var book struct{ Profiles []T }
	if err := yamlfile.Read(file, raw, &book); err != nil {
		return nil, err
	}
	if len(book.Profiles) == 0 || len(book.Profiles) > 256 {
		return nil, fmt.Errorf("%s: invalid plant profile count", file)
	}
	return book.Profiles, nil
}

// ReadPlantProfiles reads an authored profile book without registering its
// species globally. A malformed, empty or oversized book is refused.
func ReadPlantProfiles(file string, raw []byte) (*PlantProfiles, error) {
	rows, err := readPlantBook[plantProfile](file, raw, optionalPlantNumber)
	if err != nil {
		return nil, err
	}
	profiles := make(map[string]plantProfile, len(rows))
	cells := &plantCellStore{}
	for _, profile := range rows {
		if (profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") ||
			((profile.Status == "read" || profile.Status == "derived") && profile.Source == "") ||
			profile.By == "" || profile.Date == "" ||
			profile.Kind == "" || profiles[profile.Kind].Kind != "" {
			return nil, fmt.Errorf("manufacture: %s: invalid authored plant profile %q", file, profile.Kind)
		}
		if err := profile.valid(); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		profile.cells = cells
		profiles[profile.Kind] = profile
	}
	return &PlantProfiles{profiles: profiles}, nil
}

// Fields for the other foliage form need not be written. A non-leader also
// has no leader gain; explicit null is refused even for optional fields.
func optionalPlantNumber(profile *yaml.Node, path string) bool {
	leader := profileAlias(profileField(profile, "leader"))
	if path == "leader-gain" && (leader == nil || strings.EqualFold(leader.Value, "false")) {
		return true
	}
	form := profileAlias(profileField(profile, "form"))
	if form != nil {
		switch form.Value {
		case "twig":
			return path == "rosette-leaves" || path == "rosette-angle"
		case "rosette":
			return path == "twig-count" || path == "twig-length" || path == "leaf-pairs"
		}
	}
	return false
}

// NewPlant makes a species from this book, without consulting the registry.
func (book *PlantProfiles) NewPlant(name string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no plant profile book")
	}
	profile, found := book.profiles[name]
	if !found {
		return Kind{}, fmt.Errorf("manufacture: no plant profile %q", name)
	}
	return Kind{name: name, how: seasonalPlant{profile: profile, season: "summer"}}, nil
}

// Named species constructors use profile data from the caller's book.
func (b *PlantProfiles) NewValleyOak() (Kind, error)       { return b.NewPlant("valley-oak") }
func (b *PlantProfiles) NewAlder() (Kind, error)           { return b.NewPlant("alder") }
func (b *PlantProfiles) NewPoplar() (Kind, error)          { return b.NewPlant("poplar") }
func (b *PlantProfiles) NewManzanita() (Kind, error)       { return b.NewPlant("manzanita") }
func (b *PlantProfiles) NewChaparralBrush() (Kind, error)  { return b.NewPlant("chaparral-brush") }
func (b *PlantProfiles) NewJoshuaTree() (Kind, error)      { return b.NewPlant("joshua-tree") }
func (b *PlantProfiles) NewKandeliaObovata() (Kind, error) { return b.NewPlant("kandelia-obovata") }
func (b *PlantProfiles) NewAegicerasCorniculatum() (Kind, error) {
	return b.NewPlant("aegiceras-corniculatum")
}
func (b *PlantProfiles) NewAvicenniaMarina() (Kind, error) { return b.NewPlant("avicennia-marina") }
func (b *PlantProfiles) NewBruguieraGymnorhiza() (Kind, error) {
	return b.NewPlant("bruguiera-gymnorhiza")
}
func (b *PlantProfiles) NewSonneratiaApetala() (Kind, error) { return b.NewPlant("sonneratia-apetala") }
func (b *PlantProfiles) NewPandanusTectorius() (Kind, error) { return b.NewPlant("pandanus-tectorius") }
func (b *PlantProfiles) NewScaevolaTaccada() (Kind, error)   { return b.NewPlant("scaevola-taccada") }
func (b *PlantProfiles) NewMetrosiderosPolymorpha() (Kind, error) {
	return b.NewPlant("metrosideros-polymorpha")
}
func (b *PlantProfiles) NewBarringtoniaAsiatica() (Kind, error) {
	return b.NewPlant("barringtonia-asiatica")
}
func (b *PlantProfiles) NewQuercusIlex() (Kind, error)  { return b.NewPlant("quercus-ilex") }
func (b *PlantProfiles) NewEricaArborea() (Kind, error) { return b.NewPlant("erica-arborea") }
func (b *PlantProfiles) NewSalixAlba() (Kind, error)    { return b.NewPlant("salix-alba") }

// readPlantProfiles retains the checked default book for existing callers.
func readPlantProfiles(raw []byte) map[string]plantProfile {
	book, err := ReadPlantProfiles("plant-profiles.yaml", raw)
	if err != nil {
		panic(err)
	}
	return book.profiles
}

// readPlantChoices keeps shared numerical policies in Puzzlemouth data.
func readPlantChoices(raw []byte) numbers.Numbers {
	book, err := numbers.Read("plant-choices.yaml", raw)
	if err != nil {
		panic(err)
	}
	return book
}

// plantValue reads a picked construction or detail policy.
func plantValue(name string) float64 {
	value, err := plantChoices.Get(name)
	if err != nil {
		panic(err)
	}
	noted(value)
	return value.Value
}
