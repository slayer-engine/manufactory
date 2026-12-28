package visage

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

//go:embed actions.yaml
var actionFile []byte

// Expression is what a face is doing: how far each action goes, from nought
// to one. The zero Expression is a face at rest.
type Expression struct {
	// Actions are what both sides do, by name.
	Actions map[string]float64 `yaml:"actions"`
	// Left and Right are what one side does for itself.
	Left  map[string]float64 `yaml:"left"`
	Right map[string]float64 `yaml:"right"`
	// Look is how many degrees the eyes turn up, and to the face's own left.
	Look [2]float64 `yaml:"look"`
}

// Action is one thing the muscles of a face do.
type Action struct {
	Name string `yaml:"-"`
	// Unit is its number in the Facial Action Coding System.
	Unit string `yaml:"unit"`
	Says string `yaml:"says"`
	// Moves are how far each place goes at one, on the left.
	Moves map[string]place `yaml:"moves"`
	Lids  lids             `yaml:"lids"`
	// Jaw is how many degrees it drops the jaw.
	Jaw float64 `yaml:"jaw"`
	// Tongue is where it brings the tip of the tongue, on the usual adult, or
	// nowhere.
	Tongue *place `yaml:"tongue"`

	steps []step
}

// lids is what is done to one eye's lids.
type lids struct {
	// Raise and Lift are how far the upper and the lower lid go up.
	Raise float64 `yaml:"raise"`
	Lift  float64 `yaml:"lift"`
	// Shut is the share of the way to closed.
	Shut float64 `yaml:"shut"`
	// Pad is how much fuller the flesh is under the eye.
	Pad float64 `yaml:"pad"`
}

// add adds so much of something else that is done to the lids.
func (all *lids) add(more lids, amount float64) {
	all.Raise += amount * more.Raise
	all.Lift += amount * more.Lift
	all.Shut = min(1, all.Shut+amount*more.Shut)
	all.Pad += amount * more.Pad
}

// muscles are every action there is, and what is under the skin they move.
type muscles struct {
	Groups  map[string]map[string]float64 `yaml:"groups"`
	Actions map[string]*Action            `yaml:"actions"`
	Jaw     struct {
		Hinge  place              `yaml:"hinge"`
		Shares map[string]float64 `yaml:"shares"`
	} `yaml:"jaw"`
	Flesh map[string]float64 `yaml:"flesh"`
	Folds map[string]*fold   `yaml:"folds"`

	shaper       *shaper
	names, folds []string
	// shares are how much of the jaw's turn each handle takes, and depths
	// how deep the flesh is under it.
	shares, depths []float64
	// flesh is how deep it is under every point of the net.
	flesh []float64
	near  [][]int
}

// theMuscles is the actions, read once.
var theMuscles = sync.OnceValues(func() (*muscles, error) {
	shaper, err := theShaper()
	if err != nil {
		return nil, err
	}
	made := &muscles{shaper: shaper}
	if err := yaml.Unmarshal(actionFile, made); err != nil {
		return nil, fmt.Errorf("visage: the actions: %w", err)
	}
	return made, made.prepare()
})

// Actions are all the things a face can do, in order of their names.
func Actions() ([]Action, error) {
	made, err := theMuscles()
	if err != nil {
		return nil, err
	}
	all := make([]Action, 0, len(made.names))
	for _, name := range made.names {
		all = append(all, *made.Actions[name])
	}
	return all, nil
}

// prepare spells the groups out, and spreads what is said of the handles.
func (made *muscles) prepare() error {
	for name, one := range made.Actions {
		one.Name = name
		made.names = append(made.names, name)
		var err error
		if one.steps, err = made.shaper.spell(made.Groups, one.Moves); err != nil {
			return fmt.Errorf("visage: action %s: %w", name, err)
		}
	}
	slices.Sort(made.names)
	err := made.prepareFolds()
	if err != nil {
		return err
	}
	if made.shares, err = made.shaper.spread(made.Jaw.Shares); err != nil {
		return fmt.Errorf("visage: the jaw: %w", err)
	}
	if made.depths, err = made.shaper.spread(made.Flesh); err != nil {
		return fmt.Errorf("visage: the flesh: %w", err)
	}
	made.near = made.shaper.mould.frame.net.Neighbours()
	return made.deepen()
}

// spread is a number for every handle, nought for those not named.
func (made *shaper) spread(named map[string]float64) ([]float64, error) {
	all := make([]float64, len(made.handles))
	for name, value := range named {
		number, known := made.number[name]
		if !known {
			return nil, fmt.Errorf("no handle is called %s", name)
		}
		all[number] = value
	}
	for number, leaders := range made.follow {
		if _, own := named[made.handles[number].name]; own {
			continue
		}
		whole := 0.0
		for _, one := range leaders {
			whole += one.share
		}
		for _, one := range leaders {
			all[number] += all[one.handle] * one.share / whole
		}
	}
	return all, nil
}

// deepen finds how deep the flesh is under every point of the net from what
// it is under the handles. Inside the openings there is none, and the lips
// are moved by hand, thinning and all.
func (made *muscles) deepen() error {
	known := make(moves, len(made.shaper.rest))
	for number, depth := range made.depths {
		*known.handle(number, left) = maths.V(depth, 0, 0)
		*known.handle(number, right) = maths.V(depth, 0, 0)
	}
	spread, err := made.shaper.fair.Solve(known)
	if err != nil {
		return err
	}
	made.flesh = make([]float64, len(spread))
	for point, depth := range spread {
		made.flesh[point] = max(0, depth.X)
	}
	// how much of it is left on the rings going in; past them there is none
	stays := map[string][]float64{"mouth": {.7, .45, .2}, "eye": {.6},
		"nostril": {.5}, "ear": {.5}}
	for name, both := range made.shaper.mould.frame.rings {
		for _, rings := range both {
			for ring, points := range rings {
				share := 0.0
				if ring < len(stays[name]) {
					share = stays[name][ring]
				}
				for _, point := range points {
					made.flesh[point] *= share
				}
			}
		}
	}
	return nil
}

// amounts are how far every action goes on each side, and refuses what no
// face does.
func (made *muscles) amounts(face Expression) (values, error) {
	all := values{map[string]float64{}, map[string]float64{}}
	for _, some := range []struct {
		numbers map[string]float64
		sides   []int
	}{{face.Actions, []int{left, right}}, {face.Left, []int{left}},
		{face.Right, []int{right}}} {
		for name, amount := range some.numbers {
			if _, known := made.Actions[name]; !known {
				return all, fmt.Errorf("visage: no action called %s", name)
			}
			if !(amount >= 0 && amount <= 1) {
				return all, fmt.Errorf("visage: %s goes from 0 to 1, not %g",
					name, amount)
			}
			for _, side := range some.sides {
				all[side][name] = amount
			}
		}
	}
	const most = 45.0 // degrees an eye turns
	if math.Hypot(face.Look[0], face.Look[1]) > most {
		return all, fmt.Errorf("visage: an eye turns %g degrees at most, not %v",
			most, face.Look)
	}
	return all, nil
}

// Check refuses an expression that no face has.
func (face Expression) Check() error {
	done, err := theMuscles()
	if err != nil {
		return err
	}
	_, err = done.amounts(face)
	return err
}

// Express is the same head with its face doing something. It has the same
// points in the same order, so a film moves them and makes nothing again.
func (head *Head) Express(face Expression) (*Head, error) {
	done, err := theMuscles()
	if err != nil {
		return nil, err
	}
	amounts, err := done.amounts(face)
	if err != nil {
		return nil, err
	}
	head = head.still
	made := *head
	made.face, made.jaw, made.tongue = face, 0, reach{}
	by := make(moves, len(head.gone))
	var eyes [2]lids
	for side, all := range amounts {
		for _, name := range done.names {
			amount, one := all[name], done.Actions[name]
			for _, each := range one.steps {
				at := each.by.Scale(amount)
				if side == right {
					at = flipped(at)
				}
				spot := by.handle(each.handle, side)
				*spot = spot.Add(at)
			}
			eyes[side].add(one.Lids, amount)
			made.jaw += amount * one.Jaw / 2
			made.tongue.add(one.Tongue, amount/2)
		}
		eyes[side].follow(face.Look[0])
	}
	shaper := done.shaper
	shaper.settleMiddle(by)
	gone := done.carried(head, by, made.jaw)
	made.eyes = shaper.shapeEyes(head.values, gone, head.gone, by, eyes,
		gaze(face.Look))
	shaper.shapeEars(head.values, gone)
	made.gone = gone
	if made.net, err = shaper.moved(gone); err != nil {
		return nil, err
	}
	done.swell(head.net, made.net)
	return &made, nil
}

// follow makes the lids go with an eye that looks up, or down where up is
// less than nought: the upper nearly as far as the eye, the lower less.
func (all *lids) follow(up float64) {
	const upper, lower = .16, .075 // millimetres a degree
	all.Raise += upper * up
	all.Lift += lower * up
}

// gaze is the way an eye looks that has turned so many degrees up and left.
func gaze(look [2]float64) maths.Vec {
	upSine, upCosine := math.Sincos(look[0] * maths.Degree)
	leftSine, leftCosine := math.Sincos(look[1] * maths.Degree)
	return maths.V(leftSine*upCosine, upSine, leftCosine*upCosine)
}

// carried is where every handle goes when a head's face moves: each place
// slides on what is under it, and then the jaw carries what hangs from it.
func (done *muscles) carried(head *Head, by moves, jaw float64) moves {
	gone := slices.Clone(head.gone)
	hinge := done.Jaw.Hinge.vec()
	for number := range done.shaper.handles {
		for side := range 2 {
			spot := gone.handle(number, side)
			rest := done.shaper.rest[2*number+side]
			at := rest.Add(*spot).Add(head.beds[2*number+side].slid(
				*by.handle(number, side), done.depths[number]))
			*spot = dropped(at, hinge, jaw*done.shares[number]).Sub(rest)
		}
	}
	return gone
}

// jawGlide is how far the jaw slides ahead and down on its hinge for each
// degree it drops.
var jawGlide = maths.V(0, -.09, .17)

// dropped is a place after the jaw has dropped so many degrees and taken it
// along.
func dropped(at, hinge maths.Vec, degrees float64) maths.Vec {
	sine, cosine := math.Sincos(degrees * maths.Degree)
	from := at.Sub(hinge)
	return hinge.Add(maths.V(from.X, cosine*from.Y-sine*from.Z,
		sine*from.Y+cosine*from.Z)).Add(jawGlide.Scale(degrees))
}

// bed is the shape of what a place of the skin slides on: which way is out,
// two ways along it, and how it bends along them.
type bed struct {
	out, along, across maths.Vec
	// bends are the halves of the second slopes: along twice, both, and
	// across twice.
	bends [3]float64
}

// bedOf fits a bed to a net round one of its points.
func bedOf(net []maths.Vec, near [][]int, point int) bed {
	var made bed
	ring := near[point]
	at := net[point]
	for i, one := range ring {
		for _, other := range ring[i+1:] {
			normal := net[one].Sub(at).Cross(net[other].Sub(at))
			// the neighbours are in no order, so ahead of the head's own
			// middle is taken for out
			if normal.Dot(at.Sub(maths.V(0, at.Y, -65))) < 0 {
				normal = normal.Scale(-1)
			}
			made.out = made.out.Add(normal)
		}
	}
	made.out = made.out.Unit()
	made.along = maths.V(0, 1, 0).Cross(made.out).Unit()
	made.across = made.out.Cross(made.along)
	table := make([][]float64, 3)
	for row := range table {
		table[row] = make([]float64, 4)
		table[row][row] = 1e-3 // so that three in a line do no harm
	}
	for _, one := range ring {
		way := net[one].Sub(at)
		u, v, high := way.Dot(made.along), way.Dot(made.across), way.Dot(made.out)
		terms := [3]float64{u * u, u * v, v * v}
		for row, first := range terms {
			for column, second := range terms {
				table[row][column] += first * second
			}
			table[row][3] += first * high
		}
	}
	if eliminate(table) {
		// a lip's edge curls far more tightly than what it slides on
		for i, most := range [3]float64{tightBed / 2, tightBed, tightBed / 2} {
			made.bends[i] = max(-most, min(most, table[i][3]))
		}
	}
	return made
}

// tightBed is the most a bed bends, to the millimetre: teeth and bone are no
// rounder than a ball of some twenty millimetres.
const tightBed = .045

// Flesh thinner than thinFlesh goes wholly along the bone; thicker than
// thickFlesh it goes its own way.
const (
	thinFlesh  = 6
	thickFlesh = 13
)

// slid is a move as the skin makes it over a bed so far down: a place over
// bone goes round with the bone, and what it is to go ahead it goes out.
func (under bed) slid(by maths.Vec, depth float64) maths.Vec {
	if by == (maths.Vec{}) || depth == 0 {
		return by
	}
	share := 1 - maths.Smooth(thinFlesh, thickFlesh, depth)
	flat := maths.V(by.X, by.Y, 0)
	u, v := flat.Dot(under.along), flat.Dot(under.across)
	high := under.bends[0]*u*u + under.bends[1]*u*v + under.bends[2]*v*v
	round := under.along.Scale(u).Add(under.across.Scale(v)).
		Add(under.out.Scale(high + by.Z))
	return mixed(by, round, share)
}

// swell keeps the flesh as much as it was: where the skin has been gathered
// the flesh under it stands out, and where it is drawn it thins.
func (done *muscles) swell(rest, net []maths.Vec) {
	const (
		kept  = .5 // the share that goes out and not aside
		most  = 2.5
		least = -2
		evens = 3 // how many times it is evened with what is beside it
	)
	before, _ := done.areas(rest)
	after, out := done.areas(net)
	high := make([]float64, len(net))
	for point, depth := range done.flesh {
		if depth > 0 {
			more := before[point]/after[point] - 1
			high[point] = max(least, min(most, kept*depth*more))
		}
	}
	for range evens {
		even := make([]float64, len(high))
		for point, near := range done.near {
			sum := 2 * high[point]
			for _, one := range near {
				sum += high[one]
			}
			even[point] = sum / float64(len(near)+2)
		}
		high = even
	}
	for point, depth := range done.flesh {
		if depth > 0 {
			net[point] = net[point].Add(out[point].Scale(high[point]))
		}
	}
}

// areas are how much skin there is round each point of the net, and which way
// is out there.
func (done *muscles) areas(net []maths.Vec) ([]float64, []maths.Vec) {
	areas, out := make([]float64, len(net)), make([]maths.Vec, len(net))
	for _, face := range done.shaper.mould.frame.net.Faces {
		var turn maths.Vec
		for i := 1; i < len(face)-1; i++ {
			turn = turn.Add(net[face[i]].Sub(net[face[0]]).
				Cross(net[face[i+1]].Sub(net[face[0]])))
		}
		share := turn.Len() / float64(2*len(face))
		for _, point := range face {
			areas[point] += share
			out[point] = out[point].Add(turn)
		}
	}
	for point := range out {
		out[point] = out[point].Unit()
	}
	return areas, out
}
