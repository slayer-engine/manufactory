package drape

import (
	"fmt"
	"iter"
	"maps"
	"slices"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// The fall. Steps are counted, not timed, so that it always comes out the
// same. All picked, by watching it settle.
const (
	stepLong  = 1. / 60 // seconds
	calm      = .97     // the share of its speed cloth keeps from step to step
	solveMost = 90      // turns of the solver in a step
	solveTo   = .02     // of the first error, which is near enough for a step
	thinnest  = .35     // of the body's size, when the cloth goes round it
	growKeys  = 7       // sizes it comes to its own by
	fallingBy = .012    // metres a point may go in a step
	settledBy = .003    // and once it is nearly at rest
	leapMost  = .5      // of a triangle's side it may go in a step
	easeMost  = .15     // and while it is eased
)

// Fineness is how small the triangles are and how long each size falls for.
type Fineness struct {
	// Grain is the side of the first triangles, in metres. Each size after
	// it is half the one before.
	Grain float64
	// Grow is the steps in which the body comes to its size, and Fall the
	// steps each size of triangle then settles for.
	Grow int
	Fall []int
}

// Fine is for a picture, and Quick for a test or a first look.
var (
	Fine  = Fineness{Grain: .024, Grow: 70, Fall: []int{110, 60, 14}}
	Quick = Fineness{Grain: .028, Grow: 60, Fall: []int{70}}
)

// ordered is a map's names and what they hold, by name.
func ordered[Held any](all map[string]Held) iter.Seq2[string, Held] {
	return func(yield func(string, Held) bool) {
		for _, name := range slices.Sorted(maps.Keys(all)) {
			if !yield(name, all[name]) {
				return
			}
		}
	}
}

// Rules is the number of the rules cloth falls by. It goes up when they
// change, so that nothing kept from before is taken for new.
const Rules = 18

// Cuts is garments cut to somebody's measures, as fine as they are first
// sewn. The measures are taken off the wearer here and are kept nowhere.
func Cuts(body *measure.Body, garments []*pattern.Garment, fine Fineness) ([]*pattern.Cut, error) {
	taken, err := body.Take()
	if err != nil {
		return nil, err
	}
	cuts := make([]*pattern.Cut, len(garments))
	for i, garment := range garments {
		if cuts[i], err = garment.Cut(taken, fine.Grain); err != nil {
			return nil, err
		}
	}
	return cuts, nil
}

// Dress puts garments on somebody, the inmost first, and lets them fall.
// Each is sewn round the wearer grown thin, and the wearer grows to size
// inside it. Then each is put over those before it, and all settle together.
//
// fallen is every sheet's points from another time, in order, or nil: with
// them nothing falls, and the sheets are only sewn again.
func Dress(body *measure.Body, cuts []*pattern.Cut, fine Fineness, fallen []maths.Vec) ([]*Sheet, error) {
	if err := body.Check(); err != nil {
		return nil, err
	}
	var worn []*Sheet
	for _, cut := range cuts {
		laid, err := lay(cut, body)
		if err != nil {
			return nil, err
		}
		sheet, err := sewn(cut, laid)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cut.Garment.Name, err)
		}
		worn = append(worn, sheet)
	}
	if fallen != nil {
		return again(worn, len(fine.Fall)-1, fallen)
	}
	// the wearer, from thin to their own size
	var sizes []*Shell
	for key := range growKeys {
		share := thinnest + (1-thinnest)*float64(key)/(growKeys-1)
		sizes = append(sizes, fieldOf(body, body.Thinned(share)))
	}
	ready := sizes[growKeys-1]
	for i, sheet := range worn {
		for _, size := range sizes {
			fall([]*Sheet{sheet}, size.under(i), fine.Grain, goingOn, fine.Grow/growKeys)
		}
		fall([]*Sheet{sheet}, ready.under(i), fine.Grain, hanging, fine.Fall[0]/2)
	}
	tuck(worn, ready)
	fall(worn, ready, fine.Grain, hanging, fine.Fall[0]/2)
	posed(worn, body, fine.Grain)
	shell := Shod(body)
	grain := fine.Grain
	for turn, steps := range fine.Fall {
		if turn > 0 {
			grain /= 2
			worn = finer(worn)
		}
		how := hanging
		if turn > 0 {
			how = easing // it hangs already, and only its folds grow finer
		}
		fall(worn, shell, grain, how, steps)
		// what is caught comes out most easily while the triangles are big
		loosened(worn, shell, grain, loosenings*(len(fine.Fall)-turn))
	}
	lifted(worn, shell)
	return worn, nil
}

// Cloth that is still through itself is let fall a little more, so many times
// at the most with the last size of triangle, and more with each before it: a
// raised shoulder piles up more folds than there are steps to let out.
const (
	loosenings = 6
	// Each time it is some steps longer than the last, and after so many it
	// begins again, so that it does not go the same way twice.
	loosenSteps, loosenMore, loosenKinds = 10, 5, 4
	loosenTries                          = 3 // that are no better, and it goes back to the best
)

// loosened lets what is caught fall a little more, and leaves the clothes as
// they were when the least of them was: more falling can also catch more.
func loosened(worn []*Sheet, shell *Shell, grain float64, rounds int) {
	least, best := caught(worn, shell), places(worn)
	back := func() {
		for i, sheet := range worn {
			copy(sheet.Points, best[i])
		}
	}
	tries := 0
	for round := 0; round < rounds && least > 0; round++ {
		if tries == loosenTries {
			back()
			tries = 0
		}
		tries++
		fall(worn, shell, grain, easing, loosenSteps+loosenMore*(round%loosenKinds))
		if now := caught(worn, shell); now < least {
			least, best, tries = now, places(worn), 0
		}
	}
	back()
}

// caught is how many times cloth goes through cloth where it can be seen.
func caught(worn []*Sheet, shell *Shell) int {
	count := 0
	for i, sheet := range worn {
		all := sheet.Tangles()
		for _, under := range worn[:i] {
			all = append(all, Crossings(under, sheet)...)
		}
		for _, one := range all {
			if !shell.Pinched(one.At) {
				count++
			}
		}
	}
	return count
}

// places are where the points of some sheets are now, kept.
func places(sheets []*Sheet) [][]maths.Vec {
	var all [][]maths.Vec
	for _, sheet := range sheets {
		all = append(all, append([]maths.Vec(nil), sheet.Points...))
	}
	return all
}

// finer is every sheet with its triangles cut in four.
func finer(worn []*Sheet) []*Sheet {
	made := make([]*Sheet, len(worn))
	for i, sheet := range worn {
		made[i] = sheet.Finer()
	}
	return made
}

// again is sheets made as fine as they were, with the points they had.
func again(worn []*Sheet, turns int, fallen []maths.Vec) ([]*Sheet, error) {
	for range turns {
		worn = finer(worn)
	}
	for _, sheet := range worn {
		if len(fallen) < len(sheet.Points) {
			return nil, fmt.Errorf("%w: what was kept of it is another garment's", ErrDrape)
		}
		sheet.Points, fallen = fallen[:len(sheet.Points):len(sheet.Points)], fallen[len(sheet.Points):]
	}
	return worn, nil
}

// manner is how cloth is let fall.
type manner int

// While cloth is going on it is stretched every way, and is let through
// itself. While the wearer moves it slides on them. Then it hangs, and once
// it hangs it is eased, by small steps, into finer folds or out of a tangle.
const (
	goingOn manner = iota
	moving
	hanging
	easing
)

// movingStiff is how many times stiffer to bend cloth is while the wearer
// moves. A shoulder that comes up then pushes it into a fold or two that are
// big enough to draw, and not into many that are too small. Picked.
const movingStiff = 60

// fall lets some sheets go for so many steps.
func fall(sheets []*Sheet, shell *Shell, grain float64, how manner, steps int) {
	made := newFabric(sheets)
	made.grip = rub
	if how == moving {
		made.grip = slip
		for i := range made.hinges {
			made.hinges[i].hard *= movingStiff
		}
	}
	made.sag = sagging(grain)
	work := newSolver(len(made.at))
	right, move := make([]maths.Vec, len(made.at)), make([]maths.Vec, len(made.at))
	made.loose = how == goingOn
	if made.loose && sheets[0].Cut.Garment.Girt {
		made.falls = 0 // it is held up by whoever does it up
	}
	// small triangles that go farther than their own size leap one another
	first := min(fallingBy, leapMost*grain)
	if how == easing {
		first = min(settledBy, easeMost*grain)
	}
	for step := range steps {
		most := first
		if how != goingOn {
			// it is stilled as it goes, so that it ends at rest
			most += (min(settledBy, first) - first) * float64(step) / float64(steps)
		}
		made.stepped(work, shell, grain, right, move, most)
	}
	made.keep()
}

// stepped takes one step: what pulls and pushes on each point is worked out,
// all of them are solved at once, and they move, none farther than the most.
func (made *fabric) stepped(work *solver, shell *Shell, grain float64, right, move []maths.Vec, most float64) {
	made.assemble(stepLong, right)
	made.onBody(shell, right)
	var touches []touch
	if !made.loose {
		touches = made.pressed(grain, right)
	}
	copy(move, made.moved)
	work.solve(made.matrix, touches, move, right, solveMost, solveTo)
	made.step(move, shell, most)
}

// keep puts the points back in the sheets they are of.
func (made *fabric) keep() {
	for i, sheet := range made.sheets {
		copy(sheet.Points, made.at[made.first[i]:made.first[i]+len(sheet.Points)])
	}
}

// pressed adds the push of cloth on cloth.
func (made *fabric) pressed(grain float64, right []maths.Vec) []touch {
	touches := made.touches(grain)
	for i := range touches {
		touches[i].felt = touches[i].out.Scale(touches[i].push)
		touches[i].press(right, 1)
	}
	return touches
}

// step moves every point, none farther than the most, and slows it a little.
// One that would come down inside the wearer is stopped on them: a push that
// is only felt when it is in would leave it hopping in and out.
func (made *fabric) step(move []maths.Vec, shell *Shell, most float64) {
	batched(len(made.at), func(from, to int) {
		for id := from; id < to; id++ {
			by := move[id]
			if far := by.Len(); far > most {
				by = by.Scale(most / far)
			}
			far, out := shell.At(made.at[id].Add(by))
			if deep := made.thick[id] + airGap/2 + made.sag - far; deep > 0 {
				by = by.Add(out.Scale(min(deep, most)))
			}
			made.at[id] = made.at[id].Add(by)
			made.moved[id] = by.Scale(calm)
		}
	})
}

// tuckRoom is how far under an outer layer a tucked point is put, in metres.
const tuckRoom = .003

// tuck puts each layer's points that stand out through a layer over them
// back in under it, toward the body. The cloth then settles into folds.
func tuck(worn []*Sheet, shell *Shell) {
	for i := range worn {
		mine := worn[i].outward()
		for _, over := range worn[i+1:] {
			faces := over.Faces()
			find := newFinder(over.Points, len(faces), func(k int) [3]int32 {
				return [3]int32{int32(faces[k][0]), int32(faces[k][1]), int32(faces[k][2])}
			}, .02, .004)
			batched(len(worn[i].Points), func(from, to int) {
				for id := from; id < to; id++ {
					worn[i].Points[id] = tucked(worn[i].Points[id], mine[id], shell, over, faces, find)
				}
			})
		}
	}
}

// tucked is a point brought in to just under a sheet that lies between it
// and the body, or left where it is. A point whose cloth faces the skin
// nearest it, as a sleeve's does by the ribs, is not brought in to that.
func tucked(at, mine maths.Vec, shell *Shell, over *Sheet, faces [][3]int, find *finder) maths.Vec {
	const stride = .004
	far, out := shell.At(at)
	if mine.Dot(out) < 0 {
		return at
	}
	for gone := 0.0; gone < far; gone += stride {
		spot := at.Sub(out.Scale(gone))
		for _, item := range find.near(spot) {
			face := faces[item]
			a, b, c := over.Points[face[0]], over.Points[face[1]], over.Points[face[2]]
			across := b.Sub(a).Cross(c.Sub(a))
			if across.Dot(out) <= 0 {
				continue
			}
			if near, _ := onFace(spot, a, b, c); near.Sub(spot).Len() < stride {
				return at.Sub(out.Scale(min(gone+tuckRoom, max(far-.001, 0))))
			}
		}
	}
	return at
}
