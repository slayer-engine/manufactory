package manufacture

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/profilecheck"
	"gopkg.in/yaml.v3"
)

//go:embed animals/vertebrates/mammals/pinnipeds/profiles.yaml
var pinnipedProfilesRaw []byte

// pinnipedProfile describes the shared skeleton's variable anatomy and,
// for lofted seals, the rest-space outline and length. The bones' rest
// positions, paddles, pelts, and walrus tusks remain in the scaffold.
type pinnipedProfile struct {
	Kind, Form, Status, By, Date, Source       string
	Cervical, Thoracic, Lumbar, Sacral, Caudal int
	SternalRibs                                int `yaml:"sternal-ribs"`
	Sternebrae                                 int
	AnkleForward                               float64 `yaml:"ankle-forward"`
	Length                                     *float64
	Outline                                    [][4]float64
	WalrusOutline                              [][5]float64 `yaml:"walrus-outline"`
	Evidence                                   map[string]pinnipedEvidence
	Studies                                    map[string]pinnipedStudy
}

// The detailed and bay studies use their own drawn-profile rigs. Their
// material settings are profile data; their geometry does not use the loft
// skeleton counts stored alongside them.
type pinnipedStudy struct {
	Scaffold, Status, By, Date, Source string
	Wet, Nostrils                      *float64
}

type pinnipedEvidence struct {
	Basis, Source string
	Value         *float64
}

// PinnipedProfiles is an immutable checked book of pinniped anatomy.
type PinnipedProfiles struct{ profiles map[string]pinnipedProfile }

// ReadPinnipedProfiles reads a bounded authored anatomy book.
func ReadPinnipedProfiles(file string, raw []byte) (*PinnipedProfiles, error) {
	rows, err := profilecheck.Rows[pinnipedProfile](file, raw, "pinniped book", "pinniped profile", func(_ *yaml.Node, path string) bool { return path == "outline" || path == "walrus-outline" })
	if err != nil {
		return nil, err
	}
	book := &PinnipedProfiles{profiles: make(map[string]pinnipedProfile, len(rows))}
	for _, p := range rows {
		if !profilecheck.Authored(p.Kind, p.Status, p.By, p.Date, p.Source) {
			return nil, fmt.Errorf("%s: invalid pinniped provenance for %q", file, p.Kind)
		}
		if _, exists := book.profiles[p.Kind]; exists {
			return nil, fmt.Errorf("%s: duplicate pinniped %q", file, p.Kind)
		}
		figures := map[string]float64{"cervical": float64(p.Cervical), "thoracic": float64(p.Thoracic),
			"lumbar": float64(p.Lumbar), "sacral": float64(p.Sacral), "caudal": float64(p.Caudal),
			"sternal-ribs": float64(p.SternalRibs), "sternebrae": float64(p.Sternebrae), "ankle-forward": p.AnkleForward}
		if len(p.Evidence) != len(figures) {
			return nil, fmt.Errorf("%s: pinniped %q needs evidence for each figure", file, p.Kind)
		}
		for name, actual := range figures {
			evidence, ok := p.Evidence[name]
			if !ok || (evidence.Basis != "picked" && evidence.Basis != "read" && evidence.Basis != "derived") {
				return nil, fmt.Errorf("%s: pinniped %q has invalid evidence for %s", file, p.Kind, name)
			}
			if evidence.Basis != "picked" && (evidence.Source == "" || evidence.Value == nil || *evidence.Value != actual) {
				return nil, fmt.Errorf("%s: pinniped %q needs a source and matching value for %s", file, p.Kind, name)
			}
			if evidence.Basis == "picked" && evidence.Value != nil && *evidence.Value != actual {
				return nil, fmt.Errorf("%s: pinniped %q has stale evidence for %s", file, p.Kind, name)
			}
		}
		if p.Form != "harbor-loft" && p.Form != "monk-loft" && p.Form != "walrus" {
			return nil, fmt.Errorf("%s: unsupported pinniped form %q", file, p.Form)
		}
		if p.Form == "walrus" {
			if p.Length != nil || p.Outline != nil || !validWalrusStations(p.WalrusOutline) {
				return nil, fmt.Errorf("%s: invalid walrus outline for %q", file, p.Kind)
			}
		} else if p.WalrusOutline != nil || p.Length == nil || !finite(*p.Length) || *p.Length < 1 || *p.Length > 4 || !validSealOutline(p.Outline) {
			return nil, fmt.Errorf("%s: invalid loft outline or length for pinniped %q", file, p.Kind)
		}
		if len(p.Studies) > 32 {
			return nil, fmt.Errorf("%s: too many pinniped studies for %q", file, p.Kind)
		}
		for name, study := range p.Studies {
			if name == "" || p.Form != "harbor-loft" || study.By == "" || study.Date == "" ||
				(study.Status != "picked" && study.Status != "read" && study.Status != "derived") ||
				((study.Status == "read" || study.Status == "derived") && study.Source == "") {
				return nil, fmt.Errorf("%s: invalid pinniped study %q", file, name)
			}
			switch study.Scaffold {
			case "detailed-rig":
				if study.Wet == nil || study.Nostrils == nil || !finite(*study.Wet) || *study.Wet < 0 || *study.Wet > 1 ||
					!finite(*study.Nostrils) || *study.Nostrils < 0 || *study.Nostrils > 1 {
					return nil, fmt.Errorf("%s: invalid pinniped study look %q", file, name)
				}
			case "bay-rig":
				if study.Wet != nil || study.Nostrils != nil {
					return nil, fmt.Errorf("%s: bay study %q has fixed materials", file, name)
				}
			default:
				return nil, fmt.Errorf("%s: unknown pinniped study scaffold %q", file, study.Scaffold)
			}
		}
		if p.Cervical < 7 || p.Cervical > 32 || p.Thoracic < 10 || p.Thoracic > 32 || p.Lumbar < 6 && p.Form == "walrus" || p.Lumbar < 5 || p.Lumbar > 32 || p.Sacral < 1 || p.Sacral > 8 || p.Caudal < 2 || p.Caudal > 32 || p.SternalRibs < 5 || p.SternalRibs > p.Thoracic || p.Sternebrae < 1 || p.Sternebrae > 32 || math.IsNaN(p.AnkleForward) || math.IsInf(p.AnkleForward, 0) || p.AnkleForward < 0 || p.AnkleForward > math.Pi {
			return nil, fmt.Errorf("%s: invalid pinniped anatomy for %q", file, p.Kind)
		}
		book.profiles[p.Kind] = p
	}
	return book, nil
}

func (book *PinnipedProfiles) profile(name string) (pinnipedProfile, error) {
	if book == nil {
		return pinnipedProfile{}, fmt.Errorf("manufacture: no pinniped book")
	}
	p, ok := book.profiles[name]
	if !ok {
		return pinnipedProfile{}, fmt.Errorf("manufacture: no pinniped profile %q", name)
	}
	return p, nil
}

// NewPinniped constructs one of the supported species in the named pose.
// Harbor-loft forms support hauled and swimming; monk-loft forms support
// hauled; walrus forms support lying, hauled-out and swimming. Empty chooses
// the resting pose. The returned kind retains the authored species name.
func (book *PinnipedProfiles) NewPinniped(species, pose string) (Kind, error) {
	profile, err := book.profile(species)
	if err != nil {
		return Kind{}, err
	}
	switch profile.Form {
	case "harbor-loft":
		if profile.AnkleForward != 0 {
			return Kind{}, fmt.Errorf("manufacture: harbor-loft form has no forward ankle turn")
		}
		row := sealBanana
		switch pose {
		case "", "hauled":
		case "swimming":
			row = sealStroke
		default:
			return Kind{}, fmt.Errorf("manufacture: unsupported %s pose %q", species, pose)
		}
		row.form.profile = profile
		row.form.outline = profile.sealOutline()
		row.form.scale = *profile.Length / sealLength
		if err := row.checkLoft(harborSealOutline); err != nil {
			return Kind{}, err
		}
		return Kind{name: species, how: row}, nil
	case "monk-loft":
		if profile.AnkleForward != 0 {
			return Kind{}, fmt.Errorf("manufacture: monk-loft form has no forward ankle turn")
		}
		if pose != "" && pose != "hauled" {
			return Kind{}, fmt.Errorf("manufacture: unsupported %s pose %q", species, pose)
		}
		row := sealBasking
		row.form.profile = profile
		row.form.outline = profile.sealOutline()
		row.form.scale = *profile.Length / sealLength
		if err := row.checkLoft(monkSealOutline); err != nil {
			return Kind{}, err
		}
		return Kind{name: species, how: row}, nil
	case "walrus":
		posture := walrusLying
		switch pose {
		case "", "lying":
		case "hauled-out":
			posture = walrusHauledOut
		case "swimming":
			posture = walrusSwimming
		default:
			return Kind{}, fmt.Errorf("manufacture: unsupported %s pose %q", species, pose)
		}
		rig, err := newWalrusRig(profile)
		if err != nil {
			return Kind{}, err
		}
		outline, err := rig.outline()
		if err != nil {
			return Kind{}, err
		}
		// The field mesher spans -1.9 to 1.9 metres in X. Leave room for
		// the outline's rounded ends so an authored skull does not get clipped.
		const meshingHalfWidth = 1.9
		if outline.first < -meshingHalfWidth+walrusOutlineRim || outline.last > meshingHalfWidth-walrusOutlineRim {
			return Kind{}, fmt.Errorf("manufacture: walrus outline exceeds its field grid")
		}
		if _, err := walrusPosedFrames(rig.body, walrusPoseOf(rig.body, posture)); err != nil {
			return Kind{}, err
		}
		if err := rig.checkFieldGrid(outline, posture); err != nil {
			return Kind{}, err
		}
		return Kind{name: species, how: walrusKind{profile: &profile, pose: posture}}, nil
	default:
		return Kind{}, fmt.Errorf("manufacture: unsupported pinniped form %q", profile.Form)
	}
}

// NewPinnipedRepresentation makes skin, a rest skeleton, or rest volumes.
// Not every scaffold has every representation; unsupported poses are refused.
func (book *PinnipedProfiles) NewPinnipedRepresentation(species, pose, representation string) (Kind, error) {
	if representation == "" || representation == "skin" {
		return book.NewPinniped(species, pose)
	}
	profile, err := book.profile(species)
	if err != nil {
		return Kind{}, err
	}
	switch representation {
	case "bones":
		if pose != "" {
			return Kind{}, fmt.Errorf("manufacture: pinniped skeleton is at rest")
		}
		switch profile.Form {
		case "harbor-loft":
			if profile.AnkleForward != 0 {
				return Kind{}, fmt.Errorf("manufacture: harbor-loft form has no forward ankle turn")
			}
			return Kind{name: species, how: harborSealBonesKind{profile: profile}}, nil
		case "walrus":
			if _, err := newWalrusRig(profile); err != nil {
				return Kind{}, err
			}
			return Kind{name: species, how: walrusKind{profile: &profile, bones: true}}, nil
		}
	case "volumes":
		if profile.Form != "walrus" || (pose != "" && pose != "lying") {
			return Kind{}, fmt.Errorf("manufacture: volumes require a resting walrus")
		}
		rig, err := newWalrusRig(profile)
		if err != nil {
			return Kind{}, err
		}
		outline, err := rig.outline()
		if err != nil {
			return Kind{}, err
		}
		if err := rig.checkVolumeGrid(outline); err != nil {
			return Kind{}, err
		}
		return Kind{name: species, how: walrusKind{profile: &profile, volumes: true}}, nil
	default:
		return Kind{}, fmt.Errorf("manufacture: unknown pinniped representation %q", representation)
	}
	return Kind{}, fmt.Errorf("manufacture: %s has no %s representation", species, representation)
}

// NewPinnipedStudy selects a profile-declared, fixed drawn-rig study.
// These studies use their own rigs and do not use the loft skeleton counts.
func (book *PinnipedProfiles) NewPinnipedStudy(species, name string) (Kind, error) {
	profile, err := book.profile(species)
	if err != nil {
		return Kind{}, err
	}
	study, ok := profile.Studies[name]
	if !ok {
		return Kind{}, fmt.Errorf("manufacture: no pinniped study %q for %q", name, species)
	}
	switch study.Scaffold {
	case "detailed-rig":
		return Kind{name: species, how: harborSealKind{look: SealLook{Wet: *study.Wet, Nostrils: *study.Nostrils}, pose: harborSealRelaxed}}, nil
	case "bay-rig":
		return Kind{name: species, how: baySealKind{}}, nil
	default:
		return Kind{}, fmt.Errorf("manufacture: unsupported pinniped study scaffold %q", study.Scaffold)
	}
}

// NewHarborSeal constructs a hauled-out harbor seal.
func (book *PinnipedProfiles) NewHarborSeal() (Kind, error) {
	return book.NewPinniped("harbor-seal", "hauled")
}

// NewHawaiianMonkSeal constructs a hauled-out monk seal.
func (book *PinnipedProfiles) NewHawaiianMonkSeal() (Kind, error) {
	return book.NewPinniped("hawaiian-monk-seal", "hauled")
}

// NewWalrus constructs a resting walrus.
func (book *PinnipedProfiles) NewWalrus() (Kind, error) {
	return book.NewPinniped("walrus", "lying")
}

func mustPinnipedProfiles(raw []byte) *PinnipedProfiles {
	book, err := ReadPinnipedProfiles("animals/vertebrates/mammals/pinnipeds/profiles.yaml", raw)
	if err != nil {
		panic(err)
	}
	return book
}

var defaultPinnipedProfiles = mustPinnipedProfiles(pinnipedProfilesRaw)

func defaultPinniped(name string) pinnipedProfile {
	p, err := defaultPinnipedProfiles.profile(name)
	if err != nil {
		panic(err)
	}
	return p
}

// pinnipedRibs visits each thoracic rib in skeleton insertion order.
func pinnipedRibs(count int, add func(int, float64) error) error {
	for number := 1; number <= count; number++ {
		for _, side := range [...]float64{-1, 1} {
			if err := add(number, side); err != nil {
				return err
			}
		}
	}
	return nil
}

// pinnipedSpinePose distributes a body turn over its chosen vertebrae,
// weighted by each joint's reach. Each species supplies its joint axes and
// limits, as well as which part of the spine moves.
func pinnipedSpinePose(pose skeleton.Pose, names []string, flex, bend float64,
	weight func(string) (float64, float64),
	turn func(skeleton.Pose, string, float64, float64) (skeleton.Pose, error),
) (skeleton.Pose, error) {
	var flexes, bends float64
	for _, name := range names {
		f, b := weight(name)
		flexes, bends = flexes+f, bends+b
	}
	if (flex != 0 && flexes == 0) || (bend != 0 && bends == 0) {
		return pose, fmt.Errorf("pinniped: spine cannot take its requested turn")
	}
	for _, name := range names {
		f, b := weight(name)
		var a, c float64
		if flexes != 0 {
			a = flex * f / flexes
		}
		if bends != 0 {
			c = bend * b / bends
		}
		var err error
		pose, err = turn(pose, name, a, c)
		if err != nil {
			return pose, err
		}
	}
	return pose, nil
}

// sealOutline returns the profile's stations as a private copy. The lofted
// scaffold uses its shared rest space; only the animal's length scales it.
func (p pinnipedProfile) sealOutline() sealOutline {
	outline := make(sealOutline, len(p.Outline))
	for i, station := range p.Outline {
		outline[i] = sealStation{x: station[0], high: station[1], wide: station[2], centre: station[3]}
	}
	return outline
}

// validSealOutline bounds the authored cross sections and their interpolated
// radii. Endpoints stay fixed because the shared skeleton uses that rest space.
func validSealOutline(stations [][4]float64) bool {
	if len(stations) < 2 || len(stations) > 64 || stations[0][0] != sealTailTipX || stations[len(stations)-1][0] != sealNoseX {
		return false
	}
	for i, row := range stations {
		for _, v := range row {
			if !finite(v) {
				return false
			}
		}
		if row[1] <= 0 || row[1] > .75 || row[2] <= 0 || row[2] > .75 || math.Abs(row[3]) > .5 || (i > 0 && row[0] <= stations[i-1][0]) {
			return false
		}
	}
	outline := (pinnipedProfile{Outline: stations}).sealOutline()
	for i := 1; i < len(outline); i++ {
		for j := 1; j < 8; j++ {
			x := outline[i-1].x + (outline[i].x-outline[i-1].x)*float64(j)/8
			section := outline.at(x)
			if !finite(section.height) || !finite(section.width) || section.height <= 0 || section.width <= 0 {
				return false
			}
		}
	}
	return true
}

// checkLoft limits a profile to small changes around the scaffold it uses.
// The fixed skeleton and flippers are not a general rig for arbitrary seals.
// It also verifies that the posed trunk remains closed and carried.
func (row sealLoftedKind) checkLoft(reference sealOutline) error {
	outline := row.form.outline
	if len(outline) != len(reference) {
		return fmt.Errorf("manufacture: seal loft must retain the scaffold stations")
	}
	for i, station := range outline {
		base := reference[i]
		if station.x != base.x || math.Abs(station.high-base.high) > .1*base.high ||
			math.Abs(station.wide-base.wide) > .1*base.wide || math.Abs(station.centre-base.centre) > .1*base.high {
			return fmt.Errorf("manufacture: seal loft station %d exceeds the shared rig's range", i)
		}
	}
	bones, err := newSealBones(row.form.profile)
	if err != nil {
		return err
	}
	trunk := sealHeldTrunk(bones, outline)
	if trunk.surface.open() != 0 {
		return fmt.Errorf("manufacture: seal loft is not closed")
	}
	for _, influences := range trunk.holds {
		weight := 0.0
		for _, influence := range influences {
			weight += influence.Weight()
		}
		if !(weight > 0) || !finite(weight) {
			return fmt.Errorf("manufacture: seal loft has an unbound point")
		}
	}
	flippers, err := sealHeldFlippers(bones)
	if err != nil {
		return err
	}
	stance, err := row.stance(bones)
	if err != nil {
		return err
	}
	stance = stance.onGround(append([]sealHeld{trunk}, flippers...))
	if _, err = trunk.posed(stance); err != nil {
		return fmt.Errorf("manufacture: invalid posed seal loft: %w", err)
	}
	return nil
}
