package visage

import (
	"fmt"
	"maps"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// turns are how a control turns part of a face about a place, up and back,
// for as many degrees as it is over its usual value. What is turned keeps its
// form, where the same places moved each by so much would be pressed flat.
type turns struct {
	// About is the handle that stays where it is.
	About string `yaml:"about"`
	// Takes is how much of the turn each handle takes.
	Takes map[string]float64 `yaml:"takes"`
	// Follows is how much of another handle's way a handle goes, when that
	// other has been turned: a ridge follows its tip.
	Follows map[string]map[string]float64 `yaml:"follows"`

	about int
	takes []share
	// follows are the followers, and each one's leader.
	follows []following
}

// share is how much of something a handle takes.
type share struct {
	handle int
	much   float64
}

// following is a handle that goes a share of its leader's way.
type following struct {
	share
	leader int
}

// spell finds the turn's handles, in the order of their names.
func (made *shaper) spellTurns(all *turns) error {
	if all == nil {
		return nil
	}
	find := func(name string) (int, error) {
		number, known := made.number[name]
		if !known {
			return 0, fmt.Errorf("no handle is called %s", name)
		}
		return number, nil
	}
	var err error
	if all.about, err = find(all.About); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(all.Takes)) {
		number, err := find(name)
		if err != nil {
			return err
		}
		all.takes = append(all.takes, share{number, all.Takes[name]})
	}
	for _, name := range slices.Sorted(maps.Keys(all.Follows)) {
		number, err := find(name)
		if err != nil {
			return err
		}
		for _, leader := range slices.Sorted(maps.Keys(all.Follows[name])) {
			first, err := find(leader)
			if err != nil {
				return err
			}
			all.follows = append(all.follows, following{
				share{number, all.Follows[name][leader]}, first})
		}
	}
	return nil
}

// over is how many degrees a value turns: what it is over the usual, when the
// control turns anything.
func (one *Control) over(value float64) float64 {
	if one.Turns == nil {
		return 0
	}
	return max(0, value-one.Usual)
}

// turn turns one side by so many degrees, from where its handles have come to.
// Nothing that is measured from the place it turns about changes.
func (made *shaper) turn(all *turns, gone moves, degrees float64, side int) {
	at := func(number int) maths.Vec {
		return made.rest[2*number+side].Add(*gone.handle(number, side))
	}
	about := at(all.about)
	before := map[int]maths.Vec{}
	for _, one := range all.takes {
		here := at(one.handle)
		before[one.handle] = here
		away := here.Sub(about)
		// about X, what is ahead goes up and what is above goes back
		turned := maths.Rotation(maths.XAxis, -degrees*one.much*maths.Degree).Out(away)
		spot := gone.handle(one.handle, side)
		*spot = spot.Add(turned.Sub(away))
	}
	for _, one := range all.follows {
		way := at(one.leader).Sub(before[one.leader])
		spot := gone.handle(one.handle, side)
		*spot = spot.Add(way.Scale(one.much))
	}
}
