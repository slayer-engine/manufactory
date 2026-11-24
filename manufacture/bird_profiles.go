package manufacture

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"

	yaml "gopkg.in/yaml.v3"
)

// BirdProfiles is an immutable, checked book of bird species.
type BirdProfiles struct{ file birdFile }

// ReadBirdProfiles reads a bird book from bytes without changing the embedded birds.
func ReadBirdProfiles(file string, raw []byte) (*BirdProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized bird book", file)
	}
	var document yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%s: bird book must contain one document", file)
	}
	if len(document.Content) != 1 {
		return nil, fmt.Errorf("%s: invalid bird book", file)
	}
	visits := 0
	if err := checkProfileNodes(document.Content[0], "", 0, &visits); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	speciesNode := profileAlias(profileField(document.Content[0], "species"))
	if speciesNode == nil || speciesNode.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: species must be a map", file)
	}
	for i := 0; i+1 < len(speciesNode.Content); i += 2 {
		key, row := speciesNode.Content[i].Value, speciesNode.Content[i+1]
		for _, group := range []struct {
			name string
			kind reflect.Type
		}{{"figures", reflect.TypeOf(birdFigure{})}, {"plumage", reflect.TypeOf(birdShade{})}} {
			node := profileAlias(profileField(row, group.name))
			if node == nil || node.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%s: %s needs %s", file, key, group.name)
			}
			for j := 0; j+1 < len(node.Content); j += 2 {
				label, value := node.Content[j].Value, node.Content[j+1]
				if err := checkProfileNumbers(value, group.kind, row, group.name+"."+label, nil, 0); err != nil {
					return nil, fmt.Errorf("%s: %s: %w", file, key, err)
				}
			}
		}
	}
	var read birdFile
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&read); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if read.Read == "" || len(read.Species) == 0 || len(read.Species) > 256 {
		return nil, fmt.Errorf("%s: invalid bird species count or provenance", file)
	}
	for _, key := range read.keys() {
		if key == "" {
			return nil, fmt.Errorf("%s: empty bird species key", file)
		}
		row := read.Species[key]
		if err := row.checked(); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, key, err)
		}
		if err := birdProfileBounds(row); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, key, err)
		}
	}
	return &BirdProfiles{file: read}, nil
}

func birdProfileBounds(row birdSpecies) error {
	// These are numerical margins, not biological limits. Joint positions
	// combine several proportions, so keep each away from zero relative to
	// the largest coordinate the authored measures can produce.
	const minBirdShare = 1e-3
	const minBirdLengthRatio = 1e-4
	if row.Name == "" || row.Binomial == "" {
		return fmt.Errorf("bird needs name and binomial")
	}
	for name, f := range row.Figures {
		if !slices.Contains(birdFigureNames, name) && !slices.Contains([]string{"plumes", "plume-length", "spatula", "web"}, name) {
			return fmt.Errorf("unknown figure %q", name)
		}
		if math.IsNaN(f.Least) || math.IsNaN(f.Most) || math.IsInf(f.Least, 0) || math.IsInf(f.Most, 0) || f.Most > 1000 {
			return fmt.Errorf("figure %s is not bounded", name)
		}
	}
	for _, name := range []string{"cervicals", "thoracics", "caudals", "primaries", "secondaries", "rectrices"} {
		f := row.Figures[name]
		if f.Least < 1 || f.Most > 64 || f.Least != math.Trunc(f.Least) || f.Most != math.Trunc(f.Most) {
			return fmt.Errorf("invalid count %s", name)
		}
	}
	if f, ok := row.Figures["plumes"]; ok && (f.Most > 64 || f.Least != math.Trunc(f.Least) || f.Most != math.Trunc(f.Most)) {
		return fmt.Errorf("invalid plume count")
	}
	for _, name := range []string{"length", "wingspan", "bill", "tarsus", "head", "neck", "tail", "depth", "width", "arm", "humerus", "forearm", "tibia", "femur", "toe", "secondary", "bill-depth", "bill-width"} {
		if row.Figures[name].Least <= 0 {
			return fmt.Errorf("figure %s must be positive", name)
		}
	}
	if row.Bill == birdSpatula && row.Figures["spatula"].Least <= 0 {
		return fmt.Errorf("spatula bill needs a positive spatula width")
	}
	if row.Figures["plumes"].Most > 0 && row.Figures["plume-length"].Least <= 0 {
		return fmt.Errorf("plumes need a positive length")
	}
	if row.Figures["web"].Most > 1 || len(row.Tail.Lengths) > 64 {
		return fmt.Errorf("invalid web or tail")
	}
	for _, x := range row.Tail.Lengths {
		if math.IsNaN(x) || math.IsInf(x, 0) || x < minBirdShare || x > 10 {
			return fmt.Errorf("invalid tail length")
		}
	}
	for name, shade := range row.Plumage {
		if !slices.Contains(birdRegions, name) && name != "plumes" {
			return fmt.Errorf("unknown plumage region %q", name)
		}
		for _, c := range shade.Colour {
			if math.IsNaN(c) || math.IsInf(c, 0) || c < 0 || c > 1 {
				return fmt.Errorf("invalid %s colour", name)
			}
		}
	}
	// These worst-case inequalities keep each interpolated seeded animal valid.
	f := row.Figures
	largestOf := func(values ...float64) float64 {
		largest := 0.0
		for _, value := range values {
			largest = math.Max(largest, value)
		}
		return largest
	}
	largest := largestOf(f["length"].Most*largestOf(1, f["depth"].Most, f["width"].Most),
		f["wingspan"].Most, f["tarsus"].Most*largestOf(1, f["tibia"].Most, f["femur"].Most, f["toe"].Most),
		f["bill"].Most*largestOf(1, f["bill-depth"].Most, f["bill-width"].Most, f["spatula"].Most), f["plume-length"].Most)
	for _, name := range []string{"length", "wingspan", "bill", "tarsus"} {
		if f[name].Least < minBirdLengthRatio*largest {
			return fmt.Errorf("figure %s is too small relative to the bird", name)
		}
	}
	for _, name := range []string{"head", "neck", "tail", "depth", "width", "arm", "humerus", "forearm", "tibia", "femur", "toe", "secondary", "bill-depth", "bill-width"} {
		if f[name].Least < minBirdShare {
			return fmt.Errorf("figure %s is too small for stable geometry", name)
		}
	}
	if row.Bill == birdSpatula && f["spatula"].Least < minBirdShare ||
		f["plumes"].Most > 0 && f["plume-length"].Least < minBirdLengthRatio*largest {
		return fmt.Errorf("bill or plume is too small for stable geometry")
	}
	if f["length"].Least-f["bill"].Most < minBirdLengthRatio*largest ||
		f["head"].Most+f["neck"].Most+f["tail"].Most*row.Tail.longest() > 1-minBirdShare ||
		f["arm"].Most > 1-minBirdShare || f["humerus"].Most+f["forearm"].Most > 1-minBirdShare ||
		f["wingspan"].Least-birdShoulderOut*f["width"].Most*f["length"].Most < minBirdLengthRatio*largest {
		return fmt.Errorf("bird proportions leave no body or wing")
	}
	for _, share := range []float64{0, .5, 1} {
		measures, err := measured(row, share)
		if err != nil {
			return err
		}
		// A positive authored size can still round a derived joint onto
		// its parent. Check the actual skeleton at the same size witnesses.
		if _, err := newBirdBody(row, measures, sow(1)); err != nil {
			return fmt.Errorf("bird skeleton at size %g: %w", share, err)
		}
	}
	return nil
}

// NewBird selects a species and stance from this checked book.
func (book *BirdProfiles) NewBird(species, stance string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("no bird book")
	}
	if !slices.Contains(birdStances, stance) {
		return Kind{}, fmt.Errorf("unknown bird stance %q", stance)
	}
	row, ok := book.file.Species[species]
	if !ok {
		return Kind{}, fmt.Errorf("no bird species %q", species)
	}
	return Kind{name: "bird-" + species + "-" + stance, how: birdKind{species: species, stance: stance, profile: &row}}, nil
}

func (book *BirdProfiles) NewBlackFacedSpoonbill(stance string) (Kind, error) {
	return book.NewBird("black-faced-spoonbill", stance)
}
func (book *BirdProfiles) NewLittleEgret(stance string) (Kind, error) {
	return book.NewBird("little-egret", stance)
}
func (book *BirdProfiles) NewGreyHeron(stance string) (Kind, error) {
	return book.NewBird("grey-heron", stance)
}
func (book *BirdProfiles) NewPacificReefHeron(stance string) (Kind, error) {
	return book.NewBird("pacific-reef-heron", stance)
}
func (book *BirdProfiles) NewYellowLeggedGull(stance string) (Kind, error) {
	return book.NewBird("yellow-legged-gull", stance)
}
func (book *BirdProfiles) NewWhiteTern(stance string) (Kind, error) {
	return book.NewBird("white-tern", stance)
}
func (book *BirdProfiles) NewGreatFrigatebird(stance string) (Kind, error) {
	return book.NewBird("great-frigatebird", stance)
}
func (book *BirdProfiles) NewWhiteTailedTropicbird(stance string) (Kind, error) {
	return book.NewBird("white-tailed-tropicbird", stance)
}
