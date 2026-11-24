package manufacture

import (
	_ "embed"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/manufacture/profilecheck"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
	"github.com/janearc/slayer/scene/thing"
)

//go:embed whale-profiles.yaml
var whaleProfilesRaw []byte

type whaleProfile struct {
	Kind, Form, Status, By, Date, Source string
	Cycle                                float64 `yaml:"cycle-seconds"`
	Satin                                float64 `yaml:"satin"`
}

// WhaleProfiles owns checked whale profiles. The current form uses the
// authored orca anatomy; it is not a general scaffold for all cetaceans.
type WhaleProfiles struct{ profiles map[string]whaleProfile }

// ReadWhaleProfiles snapshots and checks the species book.
func ReadWhaleProfiles(file string, raw []byte) (*WhaleProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized whale book", file)
	}
	if err := profilecheck.NumbersPresent(file, raw, reflect.TypeOf(whaleProfile{}), nil); err != nil {
		return nil, err
	}
	var data struct{ Profiles []whaleProfile }
	if err := yamlfile.Read(file, raw, &data); err != nil {
		return nil, err
	}
	if len(data.Profiles) == 0 || len(data.Profiles) > 256 {
		return nil, fmt.Errorf("%s: invalid whale profile count", file)
	}
	book := &WhaleProfiles{profiles: make(map[string]whaleProfile, len(data.Profiles))}
	for _, p := range data.Profiles {
		if strings.TrimSpace(p.Kind) == "" || strings.TrimSpace(p.By) == "" || strings.TrimSpace(p.Date) == "" || (p.Status != "picked" && p.Status != "read" && p.Status != "derived") || ((p.Status == "read" || p.Status == "derived") && strings.TrimSpace(p.Source) == "") {
			return nil, fmt.Errorf("%s: invalid whale provenance for %q", file, p.Kind)
		}
		if _, found := book.profiles[p.Kind]; found {
			return nil, fmt.Errorf("%s: duplicate whale %q", file, p.Kind)
		}
		if p.Form != "orca" || math.IsNaN(p.Cycle) || math.IsInf(p.Cycle, 0) || p.Cycle < .01 || p.Cycle > 10000 || math.IsNaN(p.Satin) || math.IsInf(p.Satin, 0) || p.Satin < 0 || p.Satin > 1 {
			return nil, fmt.Errorf("%s: invalid whale profile %q", file, p.Kind)
		}
		book.profiles[p.Kind] = p
	}
	return book, nil
}

// NewWhale selects a species and either its animated swim, still spy-hop or
// rest skeleton. The accepted anatomy is that of the selected profile.
func (book *WhaleProfiles) NewWhale(species, pose, representation string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("whale: no profile book")
	}
	p, found := book.profiles[species]
	if !found {
		return Kind{}, fmt.Errorf("whale: no species %q", species)
	}
	if representation == "bones" && pose == "" {
		return Kind{name: species, how: whaleStill{profile: p, bones: true}}, nil
	}
	if representation != "" && representation != "skin" {
		return Kind{}, fmt.Errorf("whale: unsupported representation %q", representation)
	}
	switch pose {
	case "", "swim":
		return Kind{name: species, how: whaleSwim{profile: p}}, nil
	case "spy-hop":
		return Kind{name: species, how: whaleStill{profile: p}}, nil
	default:
		return Kind{}, fmt.Errorf("whale: unsupported pose %q", pose)
	}
}

// NewOrca is the named convenience constructor for an orca profile.
func (book *WhaleProfiles) NewOrca(pose, representation string) (Kind, error) {
	return book.NewWhale("orca", pose, representation)
}

type whaleSwim struct{ profile whaleProfile }

func (row whaleSwim) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	return row.profile.skin(orcaSwimming(0, maths.Local()))
}

func (row whaleSwim) madeAtTime(from seed, detail string, at time.Duration) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	if detail != "quick" {
		return good{}, fmt.Errorf("whale: unsupported complexity %q", detail)
	}
	return row.profile.skin(orcaSwimming(2*math.Pi*at.Seconds()/row.profile.Cycle, maths.Local()))
}

func (row whaleSwim) extent(from seed) (maths.Box, error) { return greedyExtent(row, from) }
func (row whaleSwim) seen(from seed, at maths.Subspace, by strategies.Eye) (strategies.Seen, error) {
	return seenFrom(row, from, at, by)
}

type whaleStill struct {
	profile whaleProfile
	bones   bool
}

func (row whaleStill) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	if row.bones {
		return orcaMade(orcaBones(maths.Local()))
	}
	return row.profile.skin(orcaSpyHop(maths.Local()))
}

func (row whaleStill) extent(from seed) (maths.Box, error) { return greedyExtent(row, from) }
func (row whaleStill) seen(from seed, at maths.Subspace, by strategies.Eye) (strategies.Seen, error) {
	return seenFrom(row, from, at, by)
}

func (p whaleProfile) skin(parts []thing.Thing, err error) (good, error) {
	if err != nil {
		return good{}, err
	}
	parts[0].Material.Satin = p.Satin
	return orcaMade(parts, nil)
}

var defaultWhaleProfiles = func() *WhaleProfiles {
	book, err := ReadWhaleProfiles("whale-profiles.yaml", whaleProfilesRaw)
	if err != nil {
		panic(err)
	}
	return book
}()
