package manufacture

import (
	"fmt"
	"sync"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/canids"
	sassess "github.com/slayer-engine/scrith/assess"
)

// canidWalker is a dog the walking rig moves, along the way its row says.
type canidWalker struct {
	picked canids.Specimen
	kept   *keptDogs
}

// keptDogs is the dogs a kind has made, by their seeds. A picture asks for a
// kind several times before its first frame, and a dog takes the better part of
// a minute to make and never changes.
type keptDogs struct {
	mu   sync.Mutex
	made map[seed]*canids.Walker
}

// walker is the dog of a seed, made the first time it is asked for.
func (row canidWalker) walker(from seed) (*canids.Walker, error) {
	row.kept.mu.Lock()
	defer row.kept.mu.Unlock()
	if dog, found := row.kept.made[from]; found {
		return dog, nil
	}
	dog, err := row.picked.Walker(from)
	if err != nil {
		return nil, fmt.Errorf("manufacture: %w", err)
	}
	row.kept.made[from] = dog
	return dog, nil
}

// owner is the package that builds the dogs.
func (canidWalker) owner() string { return packagePath[canids.Specimen]() }

// made builds the dog at the start of its way.
func (row canidWalker) made(from seed) (good, error) {
	sample, err := row.prepareDeformation(from, "")
	if err != nil {
		return good{}, err
	}
	return sample(0)
}

// prepareDeformation makes the dog and works out its way once, and gives the
// dog at any time after. A dog is as detailed as it is near, and no detail
// asked for changes that.
func (row canidWalker) prepareDeformation(from seed,
	_ string) (func(time.Duration) (good, error), error) {
	if !from.made() {
		return nil, errGood
	}
	dog, err := row.walker(from)
	if err != nil {
		return nil, err
	}
	return func(moment time.Duration) (good, error) {
		parts, box, err := dog.Made(moment)
		if err != nil {
			return good{}, err
		}
		return good{native: parts, extent: &box}, nil
	}, nil
}

// CanidWay is a dog of a book on its way, with none of its skin made: where it
// is at any time, and every moment its claws touch the ground, for whoever
// makes their sound. It refuses a dog whose row says no way.
func (book *CanidProfiles) CanidWay(species string) (*walking.Walk, error) {
	return book.book.Walk(species)
}

// walkFindings is what is wrong with the way an animal walks; none for a thing
// that does not walk.
func walkFindings(row Kind) ([]sassess.Finding, error) {
	walker, walks := row.how.(canidWalker)
	if !walks {
		return nil, nil
	}
	faults, err := walker.picked.Faults()
	return faultsFound(row.name+"/walks", faults), err
}
