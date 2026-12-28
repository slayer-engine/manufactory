package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A carapace is half of a beetle's domed back, hollow beneath: a wing case, or
// one side of the shield before the cases. It runs along z from its first
// station to its last and falls away from its inner edge to its outer one, out
// along x. It is thick at the edge, may be ribbed along its length as a scarab's
// is, and may have metal laid over it: a bead round the rim, studs along the
// ribs' hollows, and drawn lines that end in scrolls.

// vehicleCarapace is what a carapace is made from.
type vehicleCarapace struct {
	// Stations are [z, inner x, outer x, crown y, edge y], front first.
	Stations [][5]float64 `yaml:"stations"`
	// Full is how full the dome is: 2 is round, more is squarer.
	Full float64 `yaml:"full"`
	// Thick is the shell's thickness, in metres.
	Thick float64 `yaml:"thick"`
	// Ribs are how many hollows run along it, and Deep how deep they are.
	Ribs int     `yaml:"ribs"`
	Deep float64 `yaml:"deep"`
	// Lining is the finish of its inside, and Metal of what is laid on it.
	Lining string `yaml:"lining"`
	Metal  string `yaml:"metal"`
	// Bead is the radius of the bar round the rim, and Stud of the studs in the
	// hollows, Apart from one another.
	Bead  float64 `yaml:"bead"`
	Stud  float64 `yaml:"stud"`
	Apart float64 `yaml:"apart"`
	// Inlay is the lines drawn on it in metal.
	Inlay []carapaceLine `yaml:"inlay"`
	// Port turns it over for the other side.
	Port bool `yaml:"port,omitempty"`
}

// carapaceLine is a line of metal on a carapace. Its places are shares, along
// from the front and across from the inner edge. Curl gives each end a scroll,
// in turns: under nought curls the other way.
type carapaceLine struct {
	Points [][2]float64 `yaml:"points"`
	Wide   float64      `yaml:"wide"`
	Curl   [2]float64   `yaml:"curl"`
	// Round is the radius of a scroll where it leaves the line, in metres.
	Round float64 `yaml:"round"`
}

// The numbers a carapace is drawn with, picked by eye.
const (
	carapaceAlong  = 150  // squares along it
	carapaceAcross = 110  // and across
	carapaceEase   = .10  // the share of its length where ribs fade at each end
	carapaceGroove = .16  // how wide a hollow is, of the way from one to the next
	carapaceLift   = .35  // how much of a bar of metal is above the skin
	carapaceTaper  = .55  // how much thinner a line is at its ends
	scrollShrink   = .16  // a scroll's radius at its heart, of what it began at
	liningGap      = .003 // between the shell and its lining, metres
	liningThick    = .006
	liningIn       = .02 // how far the lining stops short of the edge, as a share
	mostInlay      = 200
)

// checkCarapace refuses a carapace that cannot be made.
func (spec vehiclePartSpec) checkCarapace() (maths.Box, error) {
	c := spec.Carapace
	if c == nil || len(c.Stations) < 3 || len(c.Stations) > 48 {
		return maths.Box{}, fmt.Errorf("a carapace wants 3 to 48 stations, " +
			"each [z, inner x, outer x, crown y, edge y]")
	}
	for i, s := range c.Stations {
		if !vehicleValues(s[:], 10000) || s[2] <= s[1] || s[3] <= s[4] ||
			(i > 0 && s[0] <= c.Stations[i-1][0]) {
			return maths.Box{}, fmt.Errorf("carapace station %d: z grows from one to the "+
				"next, outer is past inner, and the crown is over the edge", i+1)
		}
	}
	if !(c.Full >= 1.2 && c.Full <= 8) || !vehicleDims(c.Thick) || c.Ribs < 0 || c.Ribs > 40 ||
		!(c.Deep >= 0) || c.Deep > c.Thick/2 || !(c.Bead >= 0) || !(c.Stud >= 0) ||
		(c.Stud > 0 && c.Apart < 2*c.Stud) {
		return maths.Box{}, fmt.Errorf("a carapace wants full from 1.2 to 8, thick, up to " +
			"40 ribs no deeper than half its thickness, and studs apart by two radii or more")
	}
	if err := c.checkMetal(); err != nil {
		return maths.Box{}, err
	}
	return spec.arched(1).bounds(), nil
}

// checkMetal refuses a finish there is not, and a line with no line in it.
func (c vehicleCarapace) checkMetal() error {
	for _, name := range []string{c.Lining, c.Metal} {
		if _, known := vehicleMaterials[name]; !known {
			return fmt.Errorf("carapace finish %q is not one", name)
		}
	}
	if len(c.Inlay) > mostInlay {
		return fmt.Errorf("a carapace takes up to %d lines of inlay", mostInlay)
	}
	for i, line := range c.Inlay {
		if len(line.Points) < 2 || !vehicleDims(line.Wide) || !(line.Round >= 0) {
			return fmt.Errorf("inlay %d wants 2 points or more and a width", i+1)
		}
		for _, p := range line.Points {
			if !(p[0] >= 0 && p[0] <= 1 && p[1] >= 0 && p[1] <= 1) {
				return fmt.Errorf("inlay %d: %v is a share along and across, 0 to 1", i+1, p)
			}
		}
	}
	return nil
}

// arch is a carapace ready to be drawn.
type arch struct {
	vehicleCarapace
	hand float64
	long float64 // along the crown, metres
}

// arched is a carapace for one hand.
func (spec vehiclePartSpec) arched(hand float64) arch {
	made := arch{vehicleCarapace: *spec.Carapace, hand: spec.side(hand)}
	for i := range 40 {
		made.long += made.smooth(float64(i+1)/40, .3).Sub(made.smooth(float64(i)/40, .3)).Len()
	}
	return made
}

// station is the carapace's five numbers at a share of the way along.
func (made arch) station(along float64) (s [5]float64) {
	last := len(made.Stations) - 1
	at := min(max(along, 0), 1) * float64(last)
	k := min(int(at), last-1)
	a, b := made.Stations[max(k-1, 0)], made.Stations[k]
	c, d := made.Stations[k+1], made.Stations[min(k+2, last)]
	for i := range s {
		one := catmullRom(maths.V(a[i], 0, 0), maths.V(b[i], 0, 0), maths.V(c[i], 0, 0),
			maths.V(d[i], 0, 0), at-float64(k))
		s[i] = one.X
	}
	return s
}

// smooth is a place on the dome before its ribs are cut.
func (made arch) smooth(along, across float64) maths.Vec {
	s := made.station(along)
	turn := min(max(across, 0), 1) * math.Pi / 2
	sine, cosine := math.Sincos(turn)
	power := 2 / made.Full
	x := s[1] + (s[2]-s[1])*math.Pow(sine, power)
	y := s[4] + (s[3]-s[4])*math.Pow(max(cosine, 0), power)
	return maths.V(x*made.hand, y, s[0])
}

// out is the way out of the dome at a place.
func (made arch) out(along, across float64) maths.Vec {
	const near = .004
	a := made.smooth(min(along+near, 1), across).Sub(made.smooth(max(along-near, 0), across))
	b := made.smooth(along, min(across+near, 1)).Sub(made.smooth(along, max(across-near, 0)))
	return a.Cross(b).Scale(made.hand).Unit()
}

// hollow is how deep the ribs cut at a place.
func (made arch) hollow(along, across float64) float64 {
	if made.Ribs == 0 {
		return 0
	}
	ease := func(far float64) float64 {
		t := min(max(far/carapaceEase, 0), 1)
		return t * t * (3 - 2*t)
	}
	at := across * float64(made.Ribs+1)
	line := math.Round(at)
	if line < 1 || line > float64(made.Ribs) {
		return 0
	}
	off := (at - line) / carapaceGroove
	return made.Deep * math.Exp(-off*off) * ease(along-.02) * ease(.98-along)
}

// place is a place on the skin, or off it along the way out.
func (made arch) place(along, across, off float64) maths.Vec {
	return made.smooth(along, across).
		Add(made.out(along, across).Scale(off - made.hollow(along, across)))
}

// bounds hold the dome and all that is laid on it.
func (made arch) bounds() maths.Box {
	var box maths.Box
	room := made.Thick + 3*made.Bead + 3*made.Stud + .06
	out := maths.V(room, room, room)
	for i := range 33 {
		for j := range 9 {
			at := made.smooth(float64(i)/32, float64(j)/8)
			one := maths.NewBox(at.Sub(out), at.Add(out))
			if i+j == 0 {
				box = one
			}
			box = enclosing(box, one)
		}
	}
	return box
}

// crowded is a share of the way over the grid's squares, closer together toward
// both ends, where the dome turns most.
func crowded(share float64) float64 {
	return .5*share + .5*(.5-.5*math.Cos(math.Pi*share))
}

// slab is a closed shell between two depths under the skin, short of the
// dome's edges by a share.
func (made arch) slab(high, low, in float64) shell {
	var top, under [carapaceAlong + 1][carapaceAcross + 1]maths.Vec
	for i := range carapaceAlong + 1 {
		for j := range carapaceAcross + 1 {
			along := in + (1-2*in)*crowded(float64(i)/carapaceAlong)
			across := in + (1-2*in)*float64(j)/carapaceAcross
			out := made.out(along, across)
			skin := made.smooth(along, across)
			cut := made.hollow(along, across)
			top[i][j] = skin.Add(out.Scale(high - cut))
			under[i][j] = skin.Add(out.Scale(low))
		}
	}
	var whole shell
	whole.sheetOf(&top, made.hand)
	whole.sheetOf(&under, -made.hand)
	const back, side = carapaceAlong, carapaceAcross
	for i := range back {
		whole.flat(top[i+1][0], top[i][0], under[i][0], under[i+1][0])
		whole.flat(top[i][side], top[i+1][side], under[i+1][side], under[i][side])
	}
	for j := range side {
		whole.flat(top[0][j], top[0][j+1], under[0][j+1], under[0][j])
		whole.flat(top[back][j+1], top[back][j], under[back][j], under[back][j+1])
	}
	return whole
}

// sheetOf adds one face of a slab, shaded by the way its own squares lie.
// facing is the hand of an upper face, and minus the hand of a lower one.
func (made *shell) sheetOf(at *[carapaceAlong + 1][carapaceAcross + 1]maths.Vec, facing float64) {
	out := func(i, j int) maths.Vec {
		a := at[min(i+1, carapaceAlong)][j].Sub(at[max(i-1, 0)][j])
		b := at[i][min(j+1, carapaceAcross)].Sub(at[i][max(j-1, 0)])
		way := a.Cross(b).Scale(facing)
		if way.Len() < 1e-14 {
			return maths.YAxis
		}
		return way.Unit()
	}
	hand := math.Copysign(1, at[carapaceAlong/2][carapaceAcross].X-at[carapaceAlong/2][0].X)
	under := hand*facing < 0
	for i := range carapaceAlong {
		for j := range carapaceAcross {
			p := [4]maths.Vec{at[i][j], at[i+1][j], at[i+1][j+1], at[i][j+1]}
			n := [4]maths.Vec{out(i, j), out(i+1, j), out(i+1, j+1), out(i, j+1)}
			if under {
				p[1], p[3], n[1], n[3] = p[3], p[1], n[3], n[1]
			}
			made.quad(p, n)
		}
	}
}
