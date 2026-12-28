package birds

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A parrot has no neck to be seen: its feathers run from its back to its bill
// in one coat, small at the bill and larger all the way down. So they are laid
// on one hide, the trunk's as far as the mantle and the skull's from behind the
// eye, with the neck drawn as whatever joins the two in this pose. Two hides
// that meet at the nape leave a step there, and the bird wears a helmet.

const (
	birdParrotMantle = birdTrunkRings - 8                             // the last ring that is the trunk's
	birdParrotNape   = birdTrunkRings + birdJoinRings + birdNeckRings // the first that is the skull's
	birdParrotBehind = -.02                                           // where on the skull that ring is, in head lengths
	birdParrotThroat = .42                                            // how much further forward it is at the throat
	birdParrotSkin   = 64                                             // the skull's rings of the hide
	birdParrotFill   = .14                                            // how much fuller the neck is halfway than a plain join; picked
	birdParrotBlend  = 260                                            // passes that ease each end of the join
	birdParrotEased  = 18                                             // how many of the trunk's rings they ease
	birdParrotCut    = 13                                             // how many rings lower the join begins at the breast; picked
)

// parrotSkin is the hide of a parrot from its vent to its bill, and the
// skull's rings at rest, in head lengths, the first of them ring
// birdParrotNape of the hide.
func (body *birdBody) parrotSkin(frames []skeleton.Frame) (birdHide, [][]maths.Vec) {
	trunk := body.dressedSkin(frames).rings
	bone, _ := body.bones.Find("cranium")
	place := body.parrotPlace(frames[bone])
	rest := [][]maths.Vec{}
	whole := birdHide{rings: parrotSkull()}
	whole.normals = whole.rings
	first, last := whole.rings[0][0].X, whole.rings[birdParrotRings-1][0].X
	for i := range birdParrotSkin {
		few := make([]maths.Vec, birdOutlineSides)
		for k := range few {
			// the skull's part of the hide begins further forward below, where
			// the throat runs into the breast, than at the nape
			low := math.Max(0, -math.Sin(2*math.Pi*float64(k)/birdOutlineSides))
			begin := birdParrotBehind + birdParrotThroat*low
			x := begin + (last-begin)*float64(i)/(birdParrotSkin-1)
			few[k], _ = whole.at((x-first)/(last-first)*(birdParrotRings-1),
				float64(k*birdParrotSides/birdOutlineSides))
		}
		rest = append(rest, few)
	}
	rings := make([][]maths.Vec, birdParrotNape, birdParrotNape+len(rest))
	copy(rings, trunk[:birdParrotMantle+1])
	for _, ring := range rest {
		posed := make([]maths.Vec, len(ring))
		for k, p := range ring {
			posed[k] = place(p)
		}
		rings = append(rings, posed)
	}
	to, after := rings[birdParrotNape], rings[birdParrotNape+3]
	for i := birdParrotMantle - birdParrotCut; i < birdParrotNape; i++ {
		rings[i] = append([]maths.Vec{}, rings[min(i, birdParrotMantle)]...)
	}
	for k := range to {
		// the join begins lower down the breast than the back: the trunk's
		// own front stands out like a shelf under the chin, and is cut away
		low := math.Max(0, -math.Sin(2*math.Pi*float64(k)/birdOutlineSides))
		start := birdParrotMantle - int(math.Round(birdParrotCut*low*low))
		from, before := trunk[start][k], trunk[start-3][k]
		// no further along either end's own way than that way goes toward
		// the other, or the throat, where the breast stands out past the
		// chin, folds back through itself
		gap := to[k].Sub(from)
		leave, arrive := from.Sub(before).Unit(), after[k].Sub(to[k]).Unit()
		leave = leave.Scale(math.Max(.1*gap.Len(), gap.Dot(leave)))
		arrive = arrive.Scale(math.Max(.1*gap.Len(), gap.Dot(arrive)))
		for i := start + 1; i < birdParrotNape; i++ {
			t := float64(i-start) / float64(birdParrotNape-start)
			rings[i][k] = from.Scale(1 - t*t*(3-2*t)).Add(to[k].Scale(t * t * (3 - 2*t))).
				Add(leave.Scale(t * (1 - t) * (1 - t))).Sub(arrive.Scale(t * t * (1 - t)))
		}
	}
	for i := birdParrotMantle + 1; i < birdParrotNape; i++ {
		t := float64(i-birdParrotMantle) / (birdParrotNape - birdParrotMantle)
		// loose feathers fill the bend, so that no neck is seen in it
		middle := birdMiddle(rings[i])
		for k, p := range rings[i] {
			rings[i][k] = middle.Add(p.Sub(middle).Scale(1 + 4*birdParrotFill*t*(1-t)))
		}
	}
	for range birdParrotBlend {
		was := make([][]maths.Vec, len(rings))
		copy(was, rings)
		for i := birdParrotMantle - birdParrotEased; i < birdParrotNape+3; i++ {
			rings[i] = make([]maths.Vec, birdOutlineSides)
			for k := range rings[i] {
				rings[i][k] = was[i][k].Scale(.5).
					Add(was[i-1][k].Add(was[i+1][k]).Scale(.25))
			}
		}
	}
	return newBirdHide(rings).wound(), rest
}

// wound is the hide with every way out taken from how its rings are wound,
// the same all over, and not as the way from each ring's middle. The two
// differ where a hide doubles back on itself: over a breast that stands out
// past the chin the skin faces up, toward the middle of its slanting ring,
// and feathers laid by the middle go inside the bird.
func (hide birdHide) wound() birdHide {
	sides, last := len(hide.rings[0]), len(hide.rings)-1
	turned := func(r, k int) maths.Vec {
		along := hide.rings[min(r+1, last)][k].Sub(hide.rings[max(r-1, 0)][k])
		round := hide.rings[r][(k+1)%sides].Sub(hide.rings[r][(k+sides-1)%sides])
		return round.Cross(along)
	}
	agree := 0.
	for r, ring := range hide.normals {
		for k, normal := range ring {
			agree += math.Copysign(1, normal.Dot(turned(r, k)))
		}
	}
	normals := make([][]maths.Vec, len(hide.normals))
	for r := range normals {
		normals[r] = make([]maths.Vec, sides)
		for k := range normals[r] {
			normals[r][k] = turned(r, k).Scale(math.Copysign(1, agree)).Unit()
		}
	}
	hide.normals, hide.mirrored = normals, agree > 0
	return hide
}

// parrotCoat covers a parrot from its vent to its bill: narrow streaked
// feathers on the head that widen into scallops down the nape and the breast,
// warmer on the breast; a smudge that runs back from under the eye; and a
// coloured rump that the folded wings all but hide.
func (dress *birdDresser) parrotCoat(hide birdHide, skull [][]maths.Vec) {
	body := dress.body
	contour := body.measures.contour * body.measures.length
	last := float64(len(hide.rings) - 1)
	above := func(side float64) float64 {
		return .5 + .5*math.Sin(2*math.Pi*side/birdOutlineSides)
	}
	mix := func(a, b maths.Light, t float64) maths.Light {
		return a.Scale(1 - t).Add(b.Scale(t))
	}
	// how far up the neck a ring is, from the mantle to the skull
	neck := func(ring float64) float64 {
		return (ring - birdParrotMantle) / (birdParrotNape - birdParrotMantle)
	}
	forward := func(ring float64) float64 { // on the skull, from its back to the bill
		return (ring - birdParrotNape) / (last - birdParrotNape)
	}
	plain := birdHide{rings: skull, normals: skull}
	where := func(ring, side float64) maths.Vec {
		p, _ := plain.at(ring-birdParrotNape, side)
		return p
	}
	head := func(ring, side float64) maths.Light {
		p := where(ring, side)
		one := mix(body.colour("crown"), body.colour("face"), birdWay(0, 1, (.12-p.Y)/.40))
		// the smudge is a soft egg that starts under the eye and runs back
		far := math.Hypot((p.X-.47)/.36, (p.Y-.085)/.24) +
			.55*noise.Gradient(dress.paint.seed+40, p.X*9, p.Y*9, p.Z*9)
		return mix(one, body.colour("ear"),
			(1-maths.Smooth(.10, 1.35, far))*math.Min(1, math.Abs(p.Z)/.25))
	}
	colour := func(ring, side float64) maths.Light {
		up := above(side)
		low := mix(body.colour("belly"), body.colour("breast"), birdWay(0, 1, (ring-34)/26))
		one := mix(low, body.colour("back"), birdWay(0, 1, (up-.30)/.40))
		rump := (1 - birdWay(0, 1, (ring-17)/7)) * birdWay(0, 1, (up-.55)/.20)
		one = mix(one, body.colour("rump"), rump)
		one = mix(one, body.colour("neck"), birdWay(0, .7, neck(ring)/.5))
		one = mix(one, head(ring, side), birdWay(0, 1, (neck(ring)-.35)/.65))
		return one.Scale(1 + dress.varied(ring, side))
	}
	size := func(ring float64) float64 {
		// largest on the breast, small and close at the bill
		return birdWay(birdWay(birdWay(.90, 1, ring/40), .62, neck(ring)),
			.30, forward(ring))
	}
	narrow := func(ring float64) float64 { return birdWay(0, 1, (neck(ring)-.2)/1.0) }
	dress.cover(hide, birdCoat{from: 3, to: last,
		stand: birdParrotStand, flat: birdParrotFlat, rise: .0006, wild: .2,
		long: func(ring, side float64) float64 {
			if ring < birdParrotNape {
				return contour * size(ring)
			}
			// very small round the eye, or those before it lie over it
			p := where(ring, side)
			near := math.Hypot(p.X-birdParrotEye.X, p.Y-birdParrotEye.Y) / birdParrotRing
			return contour * size(ring) * birdWay(.45, 1, (near-1)/2)
		},
		slims:  func(ring float64) float64 { return birdWay(birdParrotBroad, .41, narrow(ring)) },
		colour: colour, fringe: colour,
		mark: func(ring, side float64) *birdVaneMark {
			// the belly's rims are softer and browner than the back's
			wide := .55 + .45*size(ring)
			if above(side) < .30 && ring < 40 {
				wide *= .7
			}
			mark := body.marked(birdWay(wide, .30, narrow(ring)))
			mark.shaft *= 1 + .4*narrow(ring)
			return mark
		},
		bare: func(ring, side float64) bool {
			p := where(ring, side)
			return ring >= birdParrotNape && math.Abs(p.Z) > .1 &&
				math.Hypot(p.X-birdParrotEye.X-.022, p.Y-birdParrotEye.Y) <
					birdParrotRing+.026+1.7*birdParrotRingFat*(body.ringed()-1)
		}})
}

// varied is how much lighter or darker than its colour the feather at a ring
// and side is: no two are quite alike, and patches of a coat are more worn.
func (dress *birdDresser) varied(ring, side float64) float64 {
	const each, patches = .46, .30
	one := noise.Hash3(dress.paint.seed+61, int64(ring*2), int64(side*4), 0) - .5
	return each*one + patches*noise.Gradient(dress.paint.seed+62, ring*.11, side*.16, 0)
}

// laid is lay done on hide, with the feathers it adds turned over to face out
// when the hide is a mirrored one. It is not done in the sheet's own lay,
// whose sums the settled birds hold to the last bit.
func (sheet *birdSheet) laid(hide birdHide, lay func()) {
	first := len(sheet.faces)
	lay()
	if !hide.mirrored {
		return
	}
	for i, f := range sheet.faces[first:] {
		sheet.faces[first+i] = [3]int{f[0], f[2], f[1]}
	}
}

// coverWound is cover on a wound hide.
func (dress *birdDresser) coverWound(hide birdHide, coat birdCoat) {
	dress.sheet.laid(hide, func() { dress.cover(hide, coat) })
}
