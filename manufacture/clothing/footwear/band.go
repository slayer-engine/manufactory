package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How the straps of open shoes are made, in metres and radians. All picked.
const (
	thongPost  = .0034 // half the thickness of what goes between the toes
	thongIn    = .30   // of the foot's half width, from its middle to there
	thongDown  = .003  // how far a strap goes down into the sole
	heelAway   = .0055 // a heel strap's middle from the leg's own skin
	heelAhead  = .75   // radians ahead of straight aside that it begins, on the upper
	rivetWide  = .0062
	rivetHigh  = .0030
	tailBegins = .010 // how far up the strap from its buckle a loose end is seen
	panelOver  = proud
)

// Thong is the strap of a flip-flop: from a post by the great toe, at From,
// back to each side of the sole, at To, both shares of the foot.
type Thong struct {
	Stuff `yaml:",inline"`
	From  float64 `yaml:"from"`
	To    float64 `yaml:"to"`
	Wide  float64 `yaml:"wide"`
	Thick float64 `yaml:"thick"`
	// Studs are along the middle of it, down both sides.
	Studs *Studs `yaml:"studs"`
}

// Band is a strap round behind the heel, held by a rivet at each side: so
// high and so thick, and Back is how high it is behind.
type Band struct {
	Stuff `yaml:",inline"`
	High  float64 `yaml:"high"`
	Thick float64 `yaml:"thick"`
	Side  float64 `yaml:"side"`
	Back  float64 `yaml:"back"`
	Rivet *Stuff  `yaml:"rivet"`
}

// Panel is a plain piece on the outer side, from From to To along the foot
// and from Low to High up it.
type Panel struct {
	Stuff `yaml:",inline"`
	From  float64 `yaml:"from"`
	To    float64 `yaml:"to"`
	Low   float64 `yaml:"low"`
	High  float64 `yaml:"high"`
}

// arms are the two lines a thong runs along, on the plan, from its post.
func (shoe *Shoe) arms() [2][2]pattern.Flat {
	row, foot := shoe.Row.Thong, shoe.foot
	from, to := row.From*foot.long, row.To*foot.long
	post := pattern.Flat{foot.at(foot.middle, from) - shoe.outerSide()*thongIn*foot.at(foot.half, from), from}
	end := func(sign float64) pattern.Flat {
		return pattern.Flat{foot.at(foot.middle, to) + sign*(foot.at(foot.half, to)+shoe.wall), to}
	}
	return [2][2]pattern.Flat{{post, end(1)}, {post, end(-1)}}
}

// thonged is a flip-flop's strap, its post, and what is set along it.
func (shoe *Shoe) thonged() []Part {
	row, arms := shoe.Row.Thong, shoe.arms()
	thick := row.Thick * millimetre
	strap := shoe.contoured(func(x, y float64) solid.Column {
		over, under := shoe.body(x, y, 0), shoe.body(x, y, -thick)
		far := math.Inf(1)
		for _, arm := range arms {
			far = min(far, pattern.ToLine(arm[:], pattern.Flat{x, y}, false))
		}
		far -= row.Wide * millimetre / 2
		return func(z float64) float64 { return cut(cut(over(z), max(far, -thongDown-z), proud), -under(z), proud) }
	})
	top := shoe.atop(arms[0][0])
	post := []maths.Vec{shoe.foot.place(top.X, top.Y, -thongDown), shoe.foot.place(top.X, top.Y, top.Z-thick/2)}
	all := []Part{{Name: "thong", Stuff: row.Stuff, Shape: strap},
		{Name: "post", Stuff: row.Stuff, Shape: solid.Sweep(post, shoe.foot.across, func(float64) solid.Section {
			return solid.Section{Side: thongPost, Up: thongPost}
		}, 0)}}
	if row.Studs == nil {
		return all
	}
	half, high := row.Studs.Wide*millimetre/2, row.Studs.High*millimetre
	part := Part{Name: "stud", Stuff: row.Studs.Stuff, Shape: solid.Turned(coneLine(half, high), studSides)}
	for _, one := range shoe.alongThong() {
		part.Each = append(part.Each, maths.NewSubspace(one.At.Sub(one.Out.Scale(studSunk)), maths.Upright(one.Out), 1))
	}
	return append(all, part)
}

// atop is the top of the upper over a place on the plan.
func (shoe *Shoe) atop(at pattern.Flat) maths.Vec {
	return outward(shoe.grown(0), maths.V(at[0], at[1], thongDown), maths.ZAxis)
}

// alongThong is where a thong's studs stand: evenly down both arms, from past
// the post to where each goes over the side.
func (shoe *Shoe) alongThong() []Stud {
	const first, last = .16, .80 // shares of an arm
	field := shoe.grown(0)
	var made []Stud
	for _, arm := range shoe.arms() {
		x, y := arm[1][0]-arm[0][0], arm[1][1]-arm[0][1]
		count := int(math.Hypot(x, y) * (last - first) / (shoe.Row.Thong.Studs.Apart * millimetre))
		for k := range count + 1 {
			share := first + (last-first)*float64(k)/float64(max(count, 1))
			at, out := settled(field, shoe.atop(pattern.Flat{arm[0][0] + share*x, arm[0][1] + share*y}))
			made = append(made, Stud{At: shoe.foot.place(at.X, at.Y, at.Z), Out: shoe.way(out)})
		}
	}
	return made
}

// banded is a strap round behind the heel, and its two rivets.
func (shoe *Shoe) banded() []Part {
	const steps = 60
	row, foot, body := shoe.Row.Band, shoe.foot, shoe.grown(0)
	thick := row.Thick * millimetre
	var path, out []maths.Vec
	for k := range steps + 1 {
		share := float64(k) / steps
		sine, cosine := math.Sincos(-heelAhead + (math.Pi+2*heelAhead)*share)
		z := (row.Side + (row.Back-row.Side)*maths.Smooth(0, .5, min(share, 1-share))) * millimetre
		// outside the shoe where there is any, and off the leg behind it
		field := func(at maths.Vec) float64 { return min(body(at)-.7*thick, shoe.legOff(at.X, at.Y, at.Z, heelAway)) }
		at := outward(field, maths.V(foot.at(foot.middle, foot.ankle), foot.ankle, z), maths.V(cosine, -sine, 0))
		way, _ := sloped(field, at)
		way.Z = 0
		path, out = append(path, foot.place(at.X, at.Y, at.Z)), append(out, shoe.way(way.Unit()))
	}
	all := []Part{{Name: "band", Stuff: row.Stuff, Shape: solid.Ribbon(evenly(path), out, row.High*millimetre, thick)}}
	stuff := row.Stuff
	if row.Rivet != nil {
		stuff = *row.Rivet
	}
	for _, k := range []int{2, steps - 2} {
		head := solid.Outline("round")
		for i := range head {
			head[i] = [2]float64{rivetWide * head[i][0], rivetWide * head[i][1]}
		}
		all = append(all, Part{Name: "rivet", Stuff: stuff, Shape: solid.Plate(head, rivetHigh, rivetHigh/3).
			Set(path[k].Add(out[k].Scale(.4*thick)), maths.Upright(out[k]), 1)})
	}
	return all
}

// evenly is a path with its small unevennesses taken out, its ends let be.
func evenly(path []maths.Vec) []maths.Vec {
	const rounds = 6
	for range rounds {
		before := path[0]
		for k := 1; k < len(path)-1; k++ {
			was := path[k]
			path[k] = was.Scale(.5).Add(before.Add(path[k+1]).Scale(.25))
			before = was
		}
	}
	return path
}

// tail is the loose end of a strap that is undone, hanging from its buckle.
func (shoe *Shoe) tail() Part {
	const steps, stiff = 8, .55 // the last is how much of its first way out it keeps
	row := shoe.Row.Strap
	at, up, down := shoe.buckled()
	along := row.Tail * millimetre
	var line []maths.Vec
	for k := range steps + 1 {
		share := float64(k) / steps
		// out over the buckle, and then over and down of its own weight
		far := -tailBegins + (along+tailBegins)*share
		off := .0032 + .016*maths.Smooth(0, stiff, share)
		line = append(line, at.Add(down.Scale(far*.72)).Add(up.Scale(off)).Sub(maths.V(0, .42*max(far, 0)*share, 0)))
	}
	path := solid.Curved(line, 5)
	out := make([]maths.Vec, len(path))
	for k := range path {
		way := path[min(k+1, len(path)-1)].Sub(path[max(k-1, 0)])
		out[k] = shoe.foot.along.Cross(way).Scale(-shoe.outerSide()).Unit()
	}
	return Part{Name: "tail", Stuff: row.Stuff, Shape: solid.Ribbon(path, out, .92*row.Wide*millimetre, .0018)}
}

// paneled is the plain piece on the outer side.
func (shoe *Shoe) paneled() Part {
	row, foot := shoe.Row.Panel, shoe.foot
	return Part{Name: "panel", Stuff: row.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		upper := shoe.upper(x, y, panelOver)
		ends := max(row.From*foot.long-y, y-row.To*foot.long, -shoe.outerSide()*(x-foot.at(foot.middle, y)))
		return func(z float64) float64 {
			// it leans ahead, as the side of a shoe does
			lean := .35 * (z - row.Low*millimetre)
			return cut(upper(z), max(ends+lean, row.Low*millimetre-z, z-row.High*millimetre), proud)
		}
	})}
}

// Dial is a knob on a base, so wide and so high.
type Dial struct {
	Stuff `yaml:",inline"`
	Wide  float64 `yaml:"wide"`
	High  float64 `yaml:"high"`
	Base  *Stuff  `yaml:"base"`
}

// dialled is a knob that winds a wire lace tight, at the top of the laces.
func (shoe *Shoe) dialled() []Part {
	row := shoe.Row.Laces.Dial
	at, out := shoe.surface(shoe.Row.Laces.To, 0, proud)
	up, middle := shoe.way(out), shoe.foot.place(at.X, at.Y, at.Z)
	knob := func(name, outline string, wide, high, over float64, stuff Stuff) Part {
		line := solid.Outline(outline)
		for i := range line {
			line[i] = [2]float64{wide * line[i][0], wide * line[i][1]}
		}
		return Part{Name: name, Stuff: stuff, Shape: solid.Plate(line, high, high/5).
			Set(middle.Add(up.Scale(over)), maths.Upright(up), 1)}
	}
	half, high := row.Wide*millimetre/2, row.High*millimetre
	base := row.Stuff
	if row.Base != nil {
		base = *row.Base
	}
	return []Part{knob("dial-base", "round", 1.16*half, .45*high, -.12*high, base),
		knob("dial", "toothed", half, high, .33*high, row.Stuff)}
}
