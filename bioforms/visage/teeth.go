package visage

import (
	_ "embed"
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"gopkg.in/yaml.v3"
)

//go:embed teeth.yaml
var teethFile []byte

// Part is something of a head that is not its skin.
type Part struct {
	// Name is upper-teeth, lower-teeth, upper-gum, lower-gum or tongue.
	Name string
	Skin
}

// tooth is one tooth's crown.
type tooth struct {
	Wide  float64 `yaml:"wide"`
	Tall  float64 `yaml:"tall"`
	Deep  float64 `yaml:"deep"`
	Thin  float64 `yaml:"thin"`
	Edge  float64 `yaml:"edge"`
	Point float64 `yaml:"point"`
	Lean  float64 `yaml:"lean"`
}

// row is the teeth of one jaw, and their gum.
type row struct {
	Arch  [][2]float64 `yaml:"arch"`
	Teeth []tooth      `yaml:"teeth"`
	Gum   struct {
		Tall    float64 `yaml:"tall"`
		Between float64 `yaml:"between"`
		Proud   float64 `yaml:"proud"`
		Deep    float64 `yaml:"deep"`
	} `yaml:"gum"`
	// down is minus one where the teeth hang and one where they stand.
	down float64
	// line is the arch as many short steps from the middle to its end, and
	// long how far each is along it.
	line []maths.Vec
	long []float64
}

// slice is one place along the tongue.
type slice struct {
	At    place   `yaml:"at"`
	Wide  float64 `yaml:"wide"`
	Thick float64 `yaml:"thick"`
}

// mouthful is what is in a mouth.
type mouthful struct {
	Upper  row     `yaml:"upper"`
	Lower  row     `yaml:"lower"`
	Tongue []slice `yaml:"tongue"`
}

// theMouthful is the usual adult's, read once.
var theMouthful = sync.OnceValues(func() (*mouthful, error) {
	made := &mouthful{}
	if err := yaml.Unmarshal(teethFile, made); err != nil {
		return nil, fmt.Errorf("visage: the teeth: %w", err)
	}
	made.Upper.down, made.Lower.down = -1, 1
	made.Upper.lay()
	made.Lower.lay()
	return made, nil
})

// lay turns the arch's few places into many short steps.
func (all *row) lay() {
	const steps = 24
	at := func(i int) [2]float64 {
		if i < 0 {
			return [2]float64{-all.Arch[-i][0], all.Arch[-i][1]}
		}
		return all.Arch[min(i, len(all.Arch)-1)]
	}
	far := 0.0
	for first := range len(all.Arch) - 1 {
		a, b, c, d := at(first-1), at(first), at(first+1), at(first+2)
		for step := range steps {
			share := float64(step) / steps
			next := maths.V(catmullRom(a[0], b[0], c[0], d[0], share), 0,
				catmullRom(a[1], b[1], c[1], d[1], share))
			if len(all.line) > 0 {
				far += next.Sub(all.line[len(all.line)-1]).Len()
			}
			all.line, all.long = append(all.line, next), append(all.long, far)
		}
	}
}

// along is a place of the arch so far from its middle, on the left where that
// is more than nought, and which way is out there.
func (all *row) along(far float64) (at, out maths.Vec) {
	side := math.Copysign(1, far)
	far = math.Abs(far)
	next := 1
	for next < len(all.long)-1 && all.long[next] < far {
		next++
	}
	from, to := all.line[next-1], all.line[next]
	share := (far - all.long[next-1]) / (all.long[next] - all.long[next-1])
	at = mixed(from, to, share)
	way := to.Sub(from).Unit()
	out = maths.V(-way.Z*side, 0, way.X)
	at.X *= side
	return at, out
}

// middles are how far along the arch each tooth's middle is on one side.
func (all *row) middles() []float64 {
	made := make([]float64, len(all.Teeth))
	far := 0.0
	for i, one := range all.Teeth {
		made[i] = far + one.Wide/2
		far += one.Wide
	}
	return made
}

// Mouth is what is inside the mouth: the teeth and the gums of each jaw, and
// the tongue. The lower ones and the tongue go with the jaw.
func (head *Head) Mouth() ([]Part, error) {
	usual, err := theMouthful()
	if err != nil {
		return nil, err
	}
	muscles, err := theMuscles()
	if err != nil {
		return nil, err
	}
	hinge := muscles.Jaw.Hinge.vec()
	upper := head.still.goneAt("gum-top")
	lower := head.still.goneAt("gum-low")
	up := func(at maths.Vec) maths.Vec { return at.Add(upper) }
	low := func(at maths.Vec) maths.Vec {
		return dropped(at.Add(lower), hinge, head.jaw)
	}
	const follows = .8 // the share of the jaw's drop the tongue takes
	lies := func(at maths.Vec) maths.Vec {
		return dropped(at.Add(lower), hinge, follows*head.jaw)
	}
	return []Part{
		{"upper-teeth", usual.Upper.teeth(up)},
		{"lower-teeth", usual.Lower.teeth(low)},
		{"upper-gum", usual.Upper.gum(up)},
		{"lower-gum", usual.Lower.gum(low)},
		{"tongue", tongueSkin(usual.Tongue, head.tongued(usual.Tongue, lies))},
	}, nil
}

// goneAt is how far a handle on the midline is from where the mould has it.
func (head *Head) goneAt(name string) maths.Vec {
	return *head.gone.handle(head.book.shaper.number[name], left)
}

// teeth are the crowns of one jaw, each put where the jaw is.
func (all *row) teeth(put func(maths.Vec) maths.Vec) Skin {
	var made Skin
	for i, far := range all.middles() {
		for _, side := range []float64{1, -1} {
			made.add(all.crown(i, side*far, put))
		}
	}
	return made
}

// add joins another skin to one.
func (skin *Skin) add(more Skin) {
	first := len(skin.Points)
	skin.Points = append(skin.Points, more.Points...)
	for _, face := range more.Faces {
		skin.Faces = append(skin.Faces,
			[3]int{face[0] + first, face[1] + first, face[2] + first})
	}
}

// How finely a crown is made: places round it, rows from the gum to where its
// edge begins to turn, and rows round that edge.
const (
	crownRound = 32
	crownRows  = 12
	crownTurns = 5
	// crownEdge is how round the edge is, in millimetres.
	crownEdge = .55
	// crownRoot is how far a crown goes on under the gum.
	crownRoot = 2.5
)

// crown is one tooth, far along the arch. Two teeth beside each other never
// stand quite alike, so each is turned a little by its own number.
func (all *row) crown(index int, far float64,
	put func(maths.Vec) maths.Vec,
) Skin {
	one := all.Teeth[index]
	at, out := all.along(far)
	seed := int64(math.Round(far * 10))
	own := func(which int64) float64 {
		return noise.Hash2(17, seed, which) - .5
	}
	const turned, nudged = 2.6, .18 // degrees and millimetres, side to side
	turn := maths.Rotation(maths.YAxis, own(0)*turned*maths.Degree)
	out = turn.Out(out)
	across := maths.V(out.Z, 0, -out.X)
	middle := at.Add(out.Scale(own(1) * nudged))
	middle.Y = one.Edge + own(2)*nudged
	var made Skin
	for step := range crownRows + crownTurns {
		for round := range crownRound {
			aside, ahead, high := one.place(step, round)
			spot := middle.Add(across.Scale(aside)).
				Add(out.Scale(ahead - one.leant(high)))
			spot.Y -= all.down * high
			made.Points = append(made.Points, put(spot))
		}
	}
	made.tube(crownRound, all.down > 0)
	tip := middle.Add(out.Scale(-one.Thin / 2))
	made.close(put(tip), crownRound, all.down > 0)
	return made
}

// place is a point of a crown: how far it is aside from its middle, ahead of
// its front at the edge, and in from the edge.
func (one tooth) place(step, round int) (aside, ahead, high float64) {
	inset := 0.0
	whole := one.Tall + crownRoot
	if step < crownRows {
		high = crownEdge + (whole-crownEdge)*
			(1-float64(step)/(crownRows-1))
	} else {
		sine, cosine := math.Sincos(math.Pi / 2 *
			float64(step-crownRows+1) / crownTurns)
		inset, high = crownEdge*(1-cosine), crownEdge*(1-sine)
	}
	up := min(1, high/one.Tall)
	const (
		neck   = .82 // of its width, at the gum
		square = 3.2 // how square it is from above; two is round
		belly  = .55 // how far its front bows out between gum and edge
	)
	wide := one.Wide*mix(1, neck, maths.Smooth(.35, 1.05, up))/2 - inset - .04
	deep := mix(one.Thin, one.Deep, maths.Smooth(-.2, 1, up))/2 - inset
	sine, cosine := math.Sincos(2 * math.Pi * float64(round) / crownRound)
	bend := func(value float64) float64 {
		return math.Copysign(math.Pow(math.Abs(value), 2/square), value)
	}
	aside = wide * bend(cosine)
	// the front is a shallow curve, and stands back at its sides
	back := .10 * one.Wide * math.Pow(aside/(one.Wide/2), 2)
	bow := belly * math.Sin(math.Pi*min(1, 1.1*up))
	ahead = deep*(bend(sine)-1) + bow*(1+bend(sine))/2 - back
	corner := math.Pow(math.Abs(aside)/(one.Wide/2), 1.6)
	high += one.Point * corner * (1 - up)
	return aside, ahead, high
}

// tube joins rows of points, each so many round, into a skin. Over is whether
// the rows go up as they go on.
func (skin *Skin) tube(round int, over bool) {
	rows := len(skin.Points) / round
	for step := range rows - 1 {
		for i := range round {
			next := (i + 1) % round
			a, b := step*round+i, step*round+next
			skin.quad(a, b, b+round, a+round, over)
		}
	}
}

// quad adds a face of four corners, turned over where asked.
func (skin *Skin) quad(a, b, c, d int, over bool) {
	if over {
		a, b, c, d = d, c, b, a
	}
	skin.Faces = append(skin.Faces, [3]int{a, b, c}, [3]int{a, c, d})
}

// close joins the last row of points to one in their middle.
func (skin *Skin) close(tip maths.Vec, round int, over bool) {
	first := len(skin.Points) - round
	skin.Points = append(skin.Points, tip)
	for i := range round {
		a, b := first+i, first+(i+1)%round
		if over {
			a, b = b, a
		}
		skin.Faces = append(skin.Faces, [3]int{a, b, first + round})
	}
}

// gumShape is a slice across a gum, from under the lip over its edge and up
// behind the teeth: the shares of how deep and of how tall it is. The third
// number is how much of the way between two teeth it takes.
var gumShape = [...][3]float64{{.12, 1, 0}, {-.02, .62, 0}, {-.05, .3, .2},
	{-.03, .1, .7}, {.0, 0, 1}, {.10, .02, 1}, {.86, .02, 1}, {.97, .1, .6},
	{1, .4, .1}, {.96, 1, 0}}

// gum is one jaw's: a band that follows the arch, with a scallop round each
// tooth.
func (all *row) gum(put func(maths.Vec) maths.Vec) Skin {
	middles := all.middles()
	last := len(all.Teeth) - 1
	end := middles[last] + all.Teeth[last].Wide/2
	const (
		step = .4 // millimetres
		back = .5 // how far it stands back between two teeth
	)
	count := int(end/step) * 2
	var made Skin
	for i := range count + 1 {
		far := end * (2*float64(i)/float64(count) - 1)
		at, out := all.along(far)
		neck, ahead, between := all.neck(middles, math.Abs(far))
		ahead += all.Gum.Proud
		for _, shape := range gumShape {
			spot := at.Add(out.Scale(ahead - back*between*shape[2] -
				shape[0]*all.Gum.Deep))
			high := all.Gum.Tall*shape[1] - all.Gum.Between*between*shape[2]
			spot.Y = neck - all.down*high
			made.Points = append(made.Points, put(spot))
		}
	}
	made.band(len(gumShape), all.down > 0)
	return made
}

// band joins rows of points, each so many across, into a skin that is open at
// its sides.
func (skin *Skin) band(across int, over bool) {
	for i := range len(skin.Points)/across - 1 {
		for k := range across - 1 {
			a := i*across + k
			skin.quad(a, a+1, a+1+across, a+across, over)
		}
	}
}

// neck is where the gum meets the teeth so far along the arch: how high its
// edge is, how far out the front of the tooth stands there, for a tooth leans,
// and how near that is to the gap beside it, from nought to one.
func (all *row) neck(middles []float64, far float64) (
	high, ahead, between float64,
) {
	near := 0
	for i, middle := range middles {
		if math.Abs(far-middle) < math.Abs(far-middles[near]) {
			near = i
		}
	}
	one := all.Teeth[near]
	off := math.Min(1, 2*math.Abs(far-middles[near])/one.Wide)
	next := one
	if other := near + int(math.Copysign(1, far-middles[near])); other >= 0 &&
		other < len(middles) {
		next = all.Teeth[other]
	}
	share := off * off / 2 // half and half in the gap itself
	high = mix(one.Edge-all.down*one.Tall, next.Edge-all.down*next.Tall, share)
	ahead = -mix(one.leant(one.Tall), next.leant(next.Tall), share)
	return high, ahead, off * off * off
}

// leant is how far behind its edge a tooth's front is, so high in from it.
func (one tooth) leant(high float64) float64 {
	return high * math.Tan(one.Lean*maths.Degree)
}

// tongueSkin is the tongue: rounds about a line from its root to its tip.
func tongueSkin(all []slice, put func(maths.Vec) maths.Vec) Skin {
	const (
		round  = 40
		steps  = 6   // between two slices
		groove = .10 // of its thickness, along its middle
	)
	at := func(i int) slice { return all[max(0, min(len(all)-1, i))] }
	var made Skin
	for step := range (len(all)-1)*steps + 1 {
		first := min(step/steps, len(all)-2)
		share := float64(step-first*steps) / steps
		a, b, c, d := at(first-1), at(first), at(first+1), at(first+2)
		wide := catmullRom(a.Wide, b.Wide, c.Wide, d.Wide, share)
		thick := catmullRom(a.Thick, b.Thick, c.Thick, d.Thick, share)
		middle := maths.V(0, catmullRom(a.At[1], b.At[1], c.At[1], d.At[1],
			share), catmullRom(a.At[2], b.At[2], c.At[2], d.At[2], share))
		for i := range round {
			sine, cosine := math.Sincos(2 * math.Pi * float64(i) / round)
			top := maths.Smooth(0, 1, sine) * math.Exp(-math.Pow(cosine/.22, 2))
			made.Points = append(made.Points, put(middle.Add(maths.V(
				wide/2*cosine, thick*(sine/2-groove*top), 0))))
		}
	}
	made.tube(round, false)
	tip := all[len(all)-1].At.vec()
	made.close(put(tip), round, false)
	return made
}
