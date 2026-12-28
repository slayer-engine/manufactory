package manufacture

import (
	"fmt"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// whaleSwimmer is a whale or dolphin that the swimming rig moves: along the
// way its row says, or in one place where the row says none.
type whaleSwimmer struct {
	profile whales.Profile
	bones   bool
	// book is the file it came from: the others in it swim with it.
	book *whales.Book
}

// newSwimmer is the kind of a row the swimming rig moves.
func (book *WhaleProfiles) newSwimmer(p whales.Profile, pose,
	representation string) (Kind, error) {
	if pose != "" && pose != whaleSwimPose {
		return Kind{}, fmt.Errorf("whale: %s swims; it has no pose %q: say what "+
			"it does in its row, under swims", p.Kind, pose)
	}
	if representation != "" && representation != whaleSkin &&
		representation != whaleBones {
		return Kind{}, fmt.Errorf("whale: unsupported representation %q",
			representation)
	}
	return Kind{name: p.Kind, how: whaleSwimmer{profile: p, book: book.book,
		bones: representation == whaleBones}}, nil
}

// owner is the package that builds the whales.
func (whaleSwimmer) owner() string { return packagePath[whales.Profile]() }

// made builds the animal at the start of its way.
func (row whaleSwimmer) made(from seed) (good, error) {
	sample, err := row.prepareDeformation(from, "quick")
	if err != nil {
		return good{}, err
	}
	return sample(0)
}

// prepareDeformation cuts the animal's skin and works out its way once, and
// gives the animal at any time after.
func (row whaleSwimmer) prepareDeformation(from seed,
	detail string) (func(time.Duration) (good, error), error) {
	if !from.made() {
		return nil, errGood
	}
	if detail != "quick" {
		return nil, fmt.Errorf("whale: unsupported complexity %q", detail)
	}
	animal, err := row.profile.Swimmer()
	if err != nil {
		return nil, err
	}
	at := animal.At
	if row.bones {
		at = animal.BonesAt
	}
	return func(moment time.Duration) (good, error) {
		return orcaMade(at(moment))
	}, nil
}

// WhaleAt is where a whale or dolphin that swims is at a moment, for whatever
// is about it: water, a camera, a boat. Everything is in the scene's own
// metres, as its row says them, before the set places it.
type WhaleAt struct {
	Name string
	// Skin is its posed parts, the skin first, each a mesh and its place.
	Skin []thing.Thing
	// Middle is the middle of its mass and Going how fast that moves through
	// the scene; Speed is how fast it goes through the water.
	Middle, Going maths.Vec
	Speed         float64
	// Air is how far it is out of the water by leaping, nought to one.
	Air float64
	// Blow is how far its blowhole is open, nought to one.
	Blow float64
}

// WhaleWay prepares a whale or dolphin that swims, and gives where it is and
// its posed skin at any time. It refuses a kind the swimming rig does not
// move.
func WhaleWay(kind Kind) (func(time.Duration) (WhaleAt, error), error) {
	row, swims := kind.how.(whaleSwimmer)
	if !swims {
		return nil, fmt.Errorf("manufacture: %s does not swim along a way",
			kind.name)
	}
	animal, err := row.profile.Swimmer()
	if err != nil {
		return nil, err
	}
	return func(moment time.Duration) (WhaleAt, error) {
		skin, err := animal.At(moment)
		if err != nil {
			return WhaleAt{}, err
		}
		now := animal.Swim.At(moment.Seconds())
		return WhaleAt{Name: kind.name, Skin: skin, Middle: now.Middle,
			Going: now.Going, Speed: now.Speed, Air: now.Air, Blow: now.Blow}, nil
	}, nil
}

// faults is what is wrong with the animal's own swim, and between it and
// every other animal in the file it came from.
func (row whaleSwimmer) faults() ([]swimming.Fault, error) {
	if row.profile.Swims == nil {
		return nil, nil
	}
	own, err := row.profile.Way()
	if err != nil {
		return nil, err
	}
	found := append(own.Faults(), own.Solids()...)
	for _, name := range row.book.Species() {
		other, _ := row.book.Get(name)
		if name == row.profile.Kind || other.Swims == nil {
			continue
		}
		way, err := other.Way()
		if err != nil {
			return nil, err
		}
		if fault, meets := swimming.Meets(row.profile.Kind, own, way, name); meets {
			found = append(found, fault)
		}
	}
	return found, nil
}
