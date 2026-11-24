package manufacture

import (
	_ "embed"
	"fmt"
	"math"
	"reflect"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/puzzlemouth/numbers"
	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/research"
)

//go:embed conifer-profiles.yaml
var defaultConiferProfilesRaw []byte

var defaultConiferProfiles = mustConiferProfiles(defaultConiferProfilesRaw)

func mustConiferProfiles(raw []byte) *ConiferProfiles {
	book, err := ReadConiferProfiles("conifer-profiles.yaml", raw)
	if err != nil {
		panic(err)
	}
	return book
}

// defaultConiferRow retains the private scaffold entry points used by the
// independent whorled-reference checks, with species values from data.
func defaultConiferRow(name string) conifer {
	profile, found := defaultConiferProfiles.profiles[name]
	if !found {
		panic(fmt.Errorf("missing default conifer %q", name))
	}
	row, err := profile.row()
	if err != nil {
		panic(err)
	}
	row.shootConfig = profile.shootConfig(defaultConiferProfiles.shoots)
	return row
}

// ConiferProfiles is an immutable, checked book of whorled-tree profiles.
// Species are data; the construction methods choose a profile by name.
type ConiferProfiles struct {
	profiles map[string]coniferProfile
	shoots   *shootStore
}

type coniferProfile struct {
	Kind, Status, By, Date, Source       string
	Height, Slenderness, Between, Lowest [2]float64
	Habit                                coniferHabit
	Trunk, Bark, Clad                    coniferSleeve
	Branch                               coniferLimb
	Shoots                               *coniferShoots
	Foliage                              string
	Needle                               coniferNeedle
	Flare                                float64
	BarkName                             string     `yaml:"bark-name"`
	BarkColour                           [3]float64 `yaml:"bark-colour"`
	LeafName                             string     `yaml:"leaf-name"`
	LeafColour                           [3]float64 `yaml:"leaf-colour"`
}

// coniferNeedle holds species-specific foliage dimensions in metres.
type coniferNeedle struct {
	Length                           [2]float64
	LengthStatus                     string    `yaml:"length-status"`
	LengthSource                     string    `yaml:"length-source"`
	LengthReferences                 [2]string `yaml:"length-references"`
	references                       []numbers.Number
	Width, Thickness, Spacing, Angle float64
	Rows                             int
	WoodSides                        int `yaml:"wood-sides"`
}

type coniferHabit struct {
	Turn, Start, Top, Thinning, Stray, Low, Lift, Sway float64
	Fewest                                             int
	Reach, Shortening, Uneven, Girth, Least, Own       float64
}

type coniferSleeve struct {
	Joints [][2]float64
	Sides  int
}

type coniferLimb struct {
	Pieces        int
	Droop, Wander float64
}
type coniferShoots struct {
	Per   [2]float64
	Shoot coniferLimb
	Habit coniferHabit
	Wear  coniferSleeve
}

// ReadConiferProfiles validates a bounded external book without registering
// its species in global state. Angles low/lift/sway are degrees; turn is radians.
func ReadConiferProfiles(file string, raw []byte) (*ConiferProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized conifer book", file)
	}
	var source struct{ Profiles []coniferProfile }
	if err := yamlfile.Read(file, raw, &source); err != nil {
		return nil, err
	}
	if err := profileNumbersPresent(file, raw, reflect.TypeOf(coniferProfile{}), nil); err != nil {
		return nil, err
	}
	if len(source.Profiles) == 0 || len(source.Profiles) > 256 {
		return nil, fmt.Errorf("%s: invalid conifer profile count", file)
	}
	profiles := make(map[string]coniferProfile, len(source.Profiles))
	for _, p := range source.Profiles {
		if p.Kind == "" || p.By == "" || p.Date == "" ||
			(p.Status != "picked" && p.Status != "read" && p.Status != "derived") ||
			((p.Status == "read" || p.Status == "derived") && p.Source == "") {
			return nil, fmt.Errorf("%s: invalid conifer provenance for %q", file, p.Kind)
		}
		if _, exists := profiles[p.Kind]; exists {
			return nil, fmt.Errorf("%s: duplicate conifer %q", file, p.Kind)
		}
		if _, err := p.row(); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, p.Kind, err)
		}
		refs, err := p.Needle.verifiedReferences()
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, p.Kind, err)
		}
		p.Needle.references = refs
		profiles[p.Kind] = p
	}
	return &ConiferProfiles{profiles: profiles, shoots: &shootStore{}}, nil
}

// NewConifer constructs one species from the checked book.
func (book *ConiferProfiles) NewConifer(name string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no conifer profile book")
	}
	profile, found := book.profiles[name]
	if !found {
		return Kind{}, fmt.Errorf("manufacture: no conifer profile %q", name)
	}
	row, err := profile.row()
	if err != nil {
		return Kind{}, err
	}
	row.shootConfig = profile.shootConfig(book.shoots)
	if profile.Foliage == "needles" {
		return Kind{name: name, how: physicalSpruce{legacy: row}}, nil
	}
	return Kind{name: name, how: row}, nil
}

func (book *ConiferProfiles) NewSpruce() (Kind, error)       { return book.NewConifer("spruce") }
func (book *ConiferProfiles) NewNorwaySpruce() (Kind, error) { return book.NewConifer("norway") }
func (book *ConiferProfiles) NewCoastRedwood() (Kind, error) { return book.NewConifer("coast-redwood") }
func (book *ConiferProfiles) NewGiantSequoia() (Kind, error) { return book.NewConifer("giant-sequoia") }

func (h coniferHabit) make() (habit, error) {
	values := []float64{h.Turn, h.Start, h.Top, h.Thinning, h.Stray, h.Low, h.Lift, h.Sway, h.Reach, h.Shortening, h.Uneven, h.Girth, h.Least, h.Own}
	for _, n := range values {
		if !finite(n) || math.Abs(n) > maximumPlantFigure {
			return habit{}, fmt.Errorf("invalid branch habit")
		}
	}
	if h.Fewest < 1 || h.Fewest > 64 {
		return habit{}, fmt.Errorf("invalid minimum branches")
	}
	made := habit{turn: measure.Radians(h.Turn), start: h.Start, top: h.Top, thinning: h.Thinning,
		fewest: h.Fewest, stray: h.Stray, low: measure.Degrees(h.Low), lift: measure.Degrees(h.Lift),
		sway: measure.Degrees(h.Sway), reach: h.Reach, shortening: h.Shortening, uneven: h.Uneven,
		girth: h.Girth, least: h.Least, own: h.Own}
	if err := made.sound(); err != nil {
		return habit{}, err
	}
	return made, nil
}

func (s coniferSleeve) make() (round, error) {
	if s.Sides < 3 || s.Sides > 64 || len(s.Joints) < 2 || len(s.Joints) > 9 {
		return round{}, fmt.Errorf("invalid sleeve")
	}
	joints := make([]joint, len(s.Joints))
	for i, p := range s.Joints {
		if !finite(p[0]) || !finite(p[1]) || p[0] < 0 || p[1] < 0 || p[0] > maximumPlantFigure || p[1] > maximumPlantFigure {
			return round{}, fmt.Errorf("invalid sleeve joint")
		}
		joints[i] = joint{ofGirth: p[0], ofLength: p[1]}
	}
	if !jointed(joints) {
		return round{}, fmt.Errorf("invalid sleeve joints")
	}
	return round{joints: joints, sides: s.Sides}, nil
}

func (l coniferLimb) make() (limbing, error) {
	if l.Pieces < 1 || l.Pieces > 8 || !finite(l.Droop) || l.Droop < 0 || l.Droop > 10 || !finite(l.Wander) || l.Wander < 0 || l.Wander > 10 {
		return limbing{}, fmt.Errorf("invalid limb")
	}
	return limbing{pieces: l.Pieces, droop: l.Droop, wander: l.Wander}, nil
}

func coniferSpan(pair [2]float64, high float64, whole bool) (span, error) {
	if !positive(pair[0]) || pair[0] < 1e-9 || !positive(pair[1]) || pair[1] < pair[0] || pair[1] > high || (whole && (math.Trunc(pair[0]) != pair[0] || math.Trunc(pair[1]) != pair[1])) {
		return span{}, fmt.Errorf("invalid conifer range")
	}
	return span{least: pair[0], most: pair[1]}, nil
}

func (p coniferProfile) row() (conifer, error) {
	height, e1 := coniferSpan(p.Height, 1000, false)
	slender, e2 := coniferSpan(p.Slenderness, 1, false)
	between, e3 := coniferSpan(p.Between, 1000, false)
	lowest, e4 := coniferSpan(p.Lowest, 64, true)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil ||
		height.most/between.least > 256 || height.least/between.most < 0.5 {
		return conifer{}, fmt.Errorf("invalid tree dimensions or whorl budget")
	}
	h, err := p.Habit.make()
	if err != nil {
		return conifer{}, err
	}
	trunk, err := p.Trunk.make()
	if err != nil {
		return conifer{}, err
	}
	bark, err := p.Bark.make()
	if err != nil {
		return conifer{}, err
	}
	clad, err := p.Clad.make()
	if err != nil {
		return conifer{}, err
	}
	branch, err := p.Branch.make()
	if err != nil {
		return conifer{}, err
	}
	if len(trunk.joints) != 2 || len(bark.joints) != branch.pieces+1 || len(clad.joints) != branch.pieces+1 {
		return conifer{}, fmt.Errorf("limb and sleeve joints disagree")
	}
	if !finite(p.Flare) || p.Flare < 0 || p.Flare > 100 || p.BarkName == "" || p.LeafName == "" {
		return conifer{}, fmt.Errorf("invalid appearance")
	}
	for _, c := range append(p.BarkColour[:], p.LeafColour[:]...) {
		if !finite(c) || c < 0 || c > 1 {
			return conifer{}, fmt.Errorf("invalid colour")
		}
	}
	grow := whorled{trunk: trunk, bark: bark, branch: branch, clad: sleeveFoliage(clad)}
	maxSprays := 0
	if p.Shoots != nil {
		each := p.Shoots
		per, err := coniferSpan(each.Per, 32, true)
		if err != nil {
			return conifer{}, err
		}
		shoot, err := each.Shoot.make()
		if err != nil {
			return conifer{}, err
		}
		set, err := each.Habit.make()
		if err != nil {
			return conifer{}, err
		}
		wear, err := each.Wear.make()
		if err != nil {
			return conifer{}, err
		}
		if len(wear.joints) != shoot.pieces+1 {
			return conifer{}, fmt.Errorf("shoot and foliage joints disagree")
		}
		grow.shoots = &branchlets{per: per, shoot: shoot, set: set, wear: sleeveFoliage(wear)}
		maxSprays = int(per.most) * max(1, set.fewest) * shoot.pieces
	}
	whorls := int(math.Ceil(height.most / between.least))
	// Each branch piece carries bark and clad; a shoot whorl can carry
	// more than one shoot when its habit says a higher minimum.
	parts := int64(whorls) * int64(max(int(lowest.most), h.fewest)) *
		int64(branch.pieces) * int64(2+maxSprays)
	if parts > 100000 {
		return conifer{}, fmt.Errorf("conifer exceeds branch budget")
	}
	if err := p.Needle.valid(p.Foliage); err != nil {
		return conifer{}, err
	}
	style := 0
	switch p.Foliage {
	case "needles":
	case "flat-spray":
		style = 1
	case "scales":
		style = 2
	default:
		return conifer{}, fmt.Errorf("unknown foliage %q", p.Foliage)
	}
	return conifer{tall: height, slender: slender, between: between, lowest: lowest, hangs: h, grows: grow,
		dressed: looks{body: plain(p.BarkName, p.BarkColour[0], p.BarkColour[1], p.BarkColour[2]), leaf: plain(p.LeafName, p.LeafColour[0], p.LeafColour[1], p.LeafColour[2])}, foliageStyle: style, flare: p.Flare}, nil
}

// geometry excludes provenance, which does not change a mesh or cache key.
func (n coniferNeedle) geometry() shootProfile {
	return shootProfile{low: n.Length[0], high: n.Length[1], width: n.Width,
		thickness: n.Thickness, spacing: n.Spacing, angle: n.Angle,
		rows: n.Rows, woodSides: n.WoodSides}
}

func (n coniferNeedle) valid(form string) error {
	if n.LengthStatus != "picked" && n.LengthStatus != "read" && n.LengthStatus != "derived" {
		return fmt.Errorf("invalid foliage provenance")
	}
	if (n.LengthStatus == "read" || n.LengthStatus == "derived") && n.LengthSource == "" {
		return fmt.Errorf("foliage length needs a source")
	}
	if _, err := coniferSpan(n.Length, 1, false); err != nil {
		return fmt.Errorf("invalid foliage length")
	}
	if !positive(n.Width) || n.Width > 1 || !positive(n.Thickness) || n.Thickness > 1 ||
		!positive(n.Spacing) || n.Spacing > 1 || !finite(n.Angle) || n.Angle < 0 || n.Angle > 180 ||
		n.Rows < 1 || n.Rows > 8 || n.WoodSides < 3 || n.WoodSides > 64 || n.WoodSides%n.Rows != 0 ||
		(form == "flat-spray" && n.Rows != 2) {
		return fmt.Errorf("invalid foliage dimensions")
	}
	// Leaves share coordinates with a physical shoot cell. Sub-resolution
	// lengths or cross sections collapse to zero-area mesh triangles.
	minimum := math.Max(1e-9, math.Max(shootValue("shoot-cell-length"), n.Length[1])*1e-8)
	if n.Length[0] < minimum || n.Width < minimum || n.Thickness < minimum {
		return fmt.Errorf("foliage dimensions too small for stable geometry")
	}
	if math.Ceil(shootValue("shoot-cell-length")/n.Spacing)*float64(n.Rows) > 4096 {
		return fmt.Errorf("foliage exceeds its needle budget")
	}
	return nil
}

// verifiedReferences connects named measured records only when both their
// source and numeric values agree with the actual profile dimensions.
// A profile without references remains valid but is not counted as measured
// by the existing named-number maturity report.
func (n coniferNeedle) verifiedReferences() ([]numbers.Number, error) {
	if n.LengthReferences == [2]string{} {
		return nil, nil
	}
	if n.LengthStatus != "read" || n.LengthReferences[0] == "" || n.LengthReferences[1] == "" {
		return nil, fmt.Errorf("foliage length references require two read values")
	}
	records, err := research.Read()
	if err != nil {
		return nil, err
	}
	result := make([]numbers.Number, 0, 2)
	for i, name := range n.LengthReferences {
		value, err := records.Get(name)
		if err != nil {
			return nil, fmt.Errorf("unknown foliage reference %q", name)
		}
		if value.Kind != numbers.Measured || value.From == nil || value.From.Key != n.LengthSource {
			return nil, fmt.Errorf("foliage reference %q has a different source", name)
		}
		metres := value.Value
		switch value.Unit {
		case "m":
		case "cm":
			metres /= 100
		case "mm":
			metres /= 1000
		default:
			return nil, fmt.Errorf("foliage reference %q has unsupported unit %q", name, value.Unit)
		}
		if metres != n.Length[i] {
			return nil, fmt.Errorf("foliage reference %q has a different value", name)
		}
		result = append(result, *value)
	}
	return result, nil
}

func (p coniferProfile) shootConfig(store *shootStore) *shootConfig {
	config := &shootConfig{profile: p.Needle.geometry(), store: store,
		measured: append([]numbers.Number(nil), p.Needle.references...)}
	if p.Status == "picked" {
		for name, value := range map[string]float64{"width": p.Needle.Width, "thickness": p.Needle.Thickness,
			"spacing": p.Needle.Spacing, "angle": p.Needle.Angle, "rows": float64(p.Needle.Rows), "wood-sides": float64(p.Needle.WoodSides)} {
			config.picked = append(config.picked, numbers.Number{Name: p.Kind + ".needle." + name, Value: value,
				Kind: numbers.Picked, By: p.By + ", " + p.Date})
		}
	}
	if p.Needle.LengthStatus == "picked" {
		for i, suffix := range []string{"minimum", "maximum"} {
			config.picked = append(config.picked, numbers.Number{Name: p.Kind + ".needle." + suffix, Value: p.Needle.Length[i],
				Kind: numbers.Picked, By: p.By + ", " + p.Date})
		}
	}
	return config
}

func noteConiferFoliage(config *shootConfig) {
	if config == nil {
		return
	}
	for i := range config.measured {
		noted(&config.measured[i])
	}
	for i := range config.picked {
		noted(&config.picked[i])
	}
}
