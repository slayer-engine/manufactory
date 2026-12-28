package drape

import "github.com/slayer-engine/scrith/maths"

// The last touch. Falling leaves a corner of one layer a hair through the
// next here and there; those are lifted off by hand, a hair at a time.
const (
	liftings = 24    // times at the most
	liftMost = .0008 // metres a point is lifted at a time
	liftNear = .005  // from where the skin is through, all the cloth this near goes too
	// and none this much farther off
	liftFades = .013
)

// lift is a place cloth is lifted at, how far, and how near to it all of the
// cloth goes so.
type lift struct {
	at, by maths.Vec
	near   float64
}

// under is every place where a corner of a sheet is in the wearer, or a flat
// triangle of it cuts a sharp turn in their skin, and what would take it off.
func (sheet *Sheet) under(shell *Shell) []lift {
	var found []lift
	for i, panel := range sheet.Panels {
		thick := sheet.Cloths[i].Thick / 2
		ask := func(at maths.Vec, near float64) {
			if far, out := shell.At(at); far < 0 && !shell.Pinched(at) {
				found = append(found, lift{at, out.Scale(min(thick-far, liftMost)), max(near, liftNear)})
			}
		}
		for _, id := range panel.ID {
			ask(sheet.Points[id], 0)
		}
		for _, face := range panel.Faces {
			a, b, c := sheet.Points[panel.ID[face[0]]], sheet.Points[panel.ID[face[1]]], sheet.Points[panel.ID[face[2]]]
			middle := a.Add(b).Add(c).Scale(1. / 3)
			// its own corners go all the way, however big it is
			ask(middle, max(a.Sub(middle).Len(), b.Sub(middle).Len(), c.Sub(middle).Len())+1e-6)
		}
	}
	return found
}

// offSkin takes clothes off the wearer where they are under the skin, and is
// whether they were. All the cloth near such a place goes the same way, so
// that folds that lie on one another there stay so.
func offSkin(worn []*Sheet, shell *Shell) bool {
	var all []lift
	for _, sheet := range worn {
		all = append(all, sheet.under(shell)...)
	}
	if len(all) == 0 {
		return false
	}
	for _, sheet := range worn {
		batched(len(sheet.Points), func(from, to int) {
			for id := from; id < to; id++ {
				at, most := sheet.Points[id], maths.Vec{}
				for _, one := range all {
					far := at.Sub(one.at).Len()
					if far >= one.near+liftFades {
						continue
					}
					if by := one.by.Scale(1 - maths.Smooth(one.near, one.near+liftFades, far)); by.Len() > most.Len() {
						most = by
					}
				}
				sheet.Points[id] = at.Add(most)
			}
		})
	}
	return true
}

// lifted takes each layer off the wearer, and off the layers under it,
// wherever they still cross. Only the layer on top is moved, and only
// outward, so nothing under it is disturbed.
func lifted(worn []*Sheet, shell *Shell) {
	for round := 0; round < liftings/2 && offSkin(worn, shell); round++ {
	}
	for i := range worn {
		for round := 0; i > 0 && round < liftings; round++ {
			if !liftedOnce(worn[:i+1]) {
				break
			}
		}
	}
}

// liftedOnce lifts the last of some sheets off the rest, and is whether it
// was through any.
func liftedOnce(worn []*Sheet) bool {
	made := newFabric(worn)
	top := int32(len(worn) - 1)
	longest := 0.0
	for _, one := range made.hinges {
		longest = max(longest, made.at[one.at[0]].Sub(made.at[one.at[1]]).Len())
	}
	lift := map[int32]maths.Vec{}
	raise := func(id int32, by maths.Vec) {
		if by.Len() > lift[id].Len() {
			lift[id] = by
		}
	}
	for _, one := range made.snags(longest, made.outward()) {
		side, tile := &made.hinges[one.hinge], &made.tiles[one.tile]
		if one.deep == 0 || made.layer[side.at[0]] != top && made.layer[tile.at[0]] != top {
			continue
		}
		by := one.way.Scale(min(one.deep, liftMost))
		if made.layer[side.at[0]] == top {
			raise(side.at[0], by)
			raise(side.at[1], by)
			continue
		}
		for _, id := range tile.at {
			raise(id, by.Neg())
		}
	}
	sheet, first := worn[top], int32(made.first[top])
	for id, by := range lift {
		sheet.Points[id-first] = sheet.Points[id-first].Add(by)
	}
	return len(lift) > 0
}

// The least room between skin and skin that cloth can be seen in, in metres.
const pinchedIn = .009

// Pinched is whether a place is between skin and skin that all but touch, as
// two thighs do: cloth there is pressed together, and nobody sees it.
func (shell *Shell) Pinched(at maths.Vec) bool {
	far, out := shell.At(at)
	if far > pinchedIn {
		return false
	}
	for gone := far; gone <= pinchedIn; gone += shellGrain / 4 {
		if there, way := shell.At(at.Add(out.Scale(gone))); there < pinchedIn/2 && way.Dot(out) < 0 {
			return true
		}
	}
	return false
}
