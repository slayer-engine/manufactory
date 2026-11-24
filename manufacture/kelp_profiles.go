package manufacture

import (
	"fmt"
	"sync"
)

// KelpOptions selects one checked alga, water condition and optional forest.
type KelpOptions struct {
	Species   string
	Condition string
	Forest    bool
}

// KelpProfiles owns the figures and shared geometry of one kelp species.
type KelpProfiles struct {
	book kelpBook
	kit  func() (*kelpKit, error)
}

// EmbeddedAlgaBook returns an independent copy of the default species book.
func EmbeddedAlgaBook(family string) (string, []byte, error) {
	if family != "kelp" {
		return "", nil, fmt.Errorf("manufacture: unknown alga family %q", family)
	}
	return "kelp.yaml", append([]byte(nil), kelpRaw...), nil
}

// ReadKelpProfiles checks and freezes a book before any recipe uses it.
func ReadKelpProfiles(file string, raw []byte) (*KelpProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized kelp book", file)
	}
	book, err := readKelp(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return makeKelpProfiles(book), nil
}

func makeKelpProfiles(book kelpBook) *KelpProfiles {
	return &KelpProfiles{book: book, kit: sync.OnceValues(func() (*kelpKit, error) {
		return newKelpKit(book)
	})}
}

// NewKelp selects a species and water without registering an alias.
func (profiles *KelpProfiles) NewKelp(options KelpOptions) (Kind, error) {
	if profiles == nil {
		return Kind{}, fmt.Errorf("manufacture: no kelp profiles")
	}
	if options.Species != profiles.book.Species {
		return Kind{}, fmt.Errorf("manufacture: unknown kelp species %q", options.Species)
	}
	condition := options.Condition
	if condition == "" {
		condition = defaultKelpWater
	}
	if _, ok := profiles.book.Conditions[condition]; !ok {
		return Kind{}, fmt.Errorf("manufacture: unknown kelp water %q", condition)
	}
	return Kind{name: "alga-profile", how: kelpRow{water: condition, forest: options.Forest, profile: profiles}}, nil
}

// NewGiantKelp selects the giant-kelp profile and its water and stand.
func (profiles *KelpProfiles) NewGiantKelp(condition string, forest bool) (Kind, error) {
	return profiles.NewKelp(KelpOptions{Species: "macrocystis-pyrifera", Condition: condition, Forest: forest})
}
