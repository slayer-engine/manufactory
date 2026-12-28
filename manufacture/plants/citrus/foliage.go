package citrus

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A tree has some seven hundred leaves, and no eye tells one from another of the
// same curl. So a leaf is cut once for each of a few forms, and each leaf of the
// tree is the form nearest its own, at its own length, in its own place. The
// forms are leaves of this tree, so no two trees have the same.

// How many forms and shades there are; picked.
const (
	formsGrown = 24 // of the dark leaves, which are most of them
	formsOther = 10 // of each of the other ages
	leafShades = 4  // from the palest leaf of an age to the darkest
	// What makes two leaves unlike: a turn of so much, in radians, counts as
	// much as a tenth of a leaf's length in its width.
	unlikeTurn = .10
)

// sprig is one leaf as it hangs on the tree: its form, its shade and its place.
type sprig struct {
	form, shade int
	at          maths.Subspace
}

// unlike is how far one leaf's shape is from another's, their lengths apart.
func (one leaf) unlike(other leaf) float64 {
	return math.Abs(one.wide/one.long-other.wide/other.long) +
		unlikeTurn*(math.Abs(one.recurve-other.recurve)+
			math.Abs(one.fold-other.fold))
}

// forms are the leaves that are cut, and the sprigs what is made of them.
func (made *tree) forms() ([]leaf, []sprig) {
	var cut []leaf
	var hung []sprig
	ofAge := map[int][]int{}
	for _, one := range made.leaves {
		most := formsOther
		if one.age == leafGrown {
			most = formsGrown
		}
		if len(ofAge[one.age]) < most {
			ofAge[one.age] = append(ofAge[one.age], len(cut))
			cut = append(cut, one)
		}
	}
	for _, one := range made.leaves {
		near := ofAge[one.age][0]
		for _, form := range ofAge[one.age] {
			if one.unlike(cut[form]) < one.unlike(cut[near]) {
				near = form
			}
		}
		hung = append(hung, sprig{form: near, shade: shadeOf(one.tone),
			at: one.hangs(cut[near])})
	}
	return cut, hung
}

// shadeOf is which shade a tone is, from minus one to one.
func shadeOf(tone float64) int {
	which := int(math.Floor((tone + 1) / 2 * leafShades))
	return min(max(which, 0), leafShades-1)
}

// hangs is where a leaf is, for a form that lies along y with its face to z.
func (one leaf) hangs(form leaf) maths.Subspace {
	at := framed(one.along, one.along.Cross(one.facing))
	return maths.NewSubspace(one.base, maths.Orientation{X: at.side,
		Y: at.along, Z: at.over}, one.long/form.long)
}

// laid is a form cut out flat: its upper face and its lower.
func (one leaf) laid(row Leaf, number int) (upper, lower skin) {
	one.base, one.along, one.facing = maths.Vec{}, maths.YAxis, maths.ZAxis
	one.blade(row, number).lay(&upper, &lower)
	return upper, lower
}

// foliage is every leaf of the tree: two things each, which share their skins
// with all the other leaves of their form.
func (made *tree) foliage() ([]thing.Thing, error) {
	cut, hung := made.forms()
	above, below := made.leafLooks(cut)
	faces := make([][2]thing.Thing, len(cut))
	for i, form := range cut {
		upper, lower := form.laid(made.row.Leaf, i)
		for k, sewn := range [2]skin{upper, lower} {
			solid, err := sewn.mesh()
			if err != nil {
				return nil, fmt.Errorf("a leaf: %w", err)
			}
			faces[i][k].Shape = solid
		}
	}
	var things []thing.Thing
	for _, one := range hung {
		upper, lower := faces[one.form][0], faces[one.form][1]
		upper.Material, lower.Material = above[one.shade], below[one.shade]
		upper.Motion, lower.Motion = thing.Still(one.at), thing.Still(one.at)
		things = append(things, upper, lower)
	}
	return things, nil
}

// leafLooks are the materials of the two faces, one for each shade.
func (made *tree) leafLooks(cut []leaf) (above, below []*thing.Material) {
	c, seed := made.row.Colours, made.from.seed+11
	for shade := range leafShades {
		tone := (float64(shade)+.5)/leafShades*2 - 1
		var tones []leafTone
		for _, one := range cut {
			tones = append(tones, leafTone{long: one.long, tone: tone,
				age: one.age})
		}
		up := looked(fmt.Sprintf("%s, %d", LookAbove, shade), c.Above,
			leafGloss, leafSatin, leafPaint{c, tones, false, seed})
		// a leaf is not flat between its veins, and breaks the light a little
		up.Crinkle = &thing.Crinkle{Size: .011, Slope: .055, Seed: 21}
		above = append(above, up)
		below = append(below, looked(fmt.Sprintf("%s, %d", LookBelow, shade),
			c.Below, underGloss, underSatin, leafPaint{c, tones, true, seed}))
	}
	return above, below
}
