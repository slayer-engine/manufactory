package visage

import (
	"fmt"
	"hash/fnv"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Person is somebody, as numbers. The zero Person is a usual woman.
type Person struct {
	// Man is where the usual values are taken from: 0 is women, 1 men, and
	// anything between is between them.
	Man float64 `yaml:"man"`
	// Survey names the people the usual values are of; empty is the US
	// workers of 2003, who were of many peoples.
	Survey string `yaml:"survey"`
	// Numbers are the controls that are not as usual, by name.
	Numbers map[string]float64 `yaml:"numbers"`
	// Left and Right are what one side has for itself.
	Left  map[string]float64 `yaml:"left"`
	Right map[string]float64 `yaml:"right"`
}

// values are every control's value on each side.
type values [2]map[string]float64

// usualOf is a control's usual value for a person, and its spread.
func (made *book) usualOf(one *Control, who Person) (usual, spread float64) {
	usual = mix(one.Women[0], one.Men[0], who.Man)
	spread = mix(one.Women[1], one.Men[1], who.Man)
	if among, known := made.Surveys[who.Survey]; known {
		usual += mix(among.Women[one.Name], among.Men[one.Name], who.Man)
	}
	return usual, spread
}

// valuesOf spells a person out, and refuses numbers nobody has.
func (made *book) valuesOf(who Person) (values, error) {
	all := values{map[string]float64{}, map[string]float64{}}
	if who.Man < 0 || who.Man > 1 {
		return all, fmt.Errorf("visage: man is from 0 to 1, not %g", who.Man)
	}
	if _, known := made.Surveys[who.Survey]; !known && who.Survey != "" {
		return all, fmt.Errorf("visage: no survey called %s", who.Survey)
	}
	for _, name := range made.names {
		usual, _ := made.usualOf(made.Controls[name], who)
		all[left][name], all[right][name] = usual, usual
	}
	for _, some := range []struct {
		numbers map[string]float64
		sides   []int
	}{{who.Numbers, []int{left, right}}, {who.Left, []int{left}},
		{who.Right, []int{right}}} {
		for name, value := range some.numbers {
			one, known := made.Controls[name]
			if !known {
				return all, fmt.Errorf("visage: no control called %s", name)
			}
			if !(value >= one.Range[0] && value <= one.Range[1]) {
				return all, fmt.Errorf("visage: %s is %g to %g, not %g", name,
					one.Range[0], one.Range[1], value)
			}
			for _, side := range some.sides {
				all[side][name] = value
			}
		}
	}
	return all, nil
}

// Check refuses a person whose numbers nobody has, or that are of nothing.
func (who Person) Check() error {
	made, err := theBook()
	if err != nil {
		return err
	}
	_, err = made.valuesOf(who)
	return err
}

// shape is how far every hold goes to make somebody of the mould.
func (made *book) shape(all values) (moves, [2]eyeSculpt) {
	gone := make(moves, len(made.shaper.rest))
	for side := range all {
		for _, name := range made.names {
			one := made.Controls[name]
			if one.direct == notDirect && !one.Sideways {
				value := all[side][name]
				one.push(gone, value-one.over(value)-one.Usual, side)
			}
		}
		made.meet(all[side], gone, side)
		for _, name := range made.names {
			one := made.Controls[name]
			if degrees := one.over(all[side][name]); degrees > 0 {
				made.shaper.turn(one.Turns, gone, degrees, side)
			}
		}
	}
	for side := range all {
		for _, name := range made.names {
			if one := made.Controls[name]; one.Sideways {
				one.push(gone, all[side][name]-one.Usual, side)
			}
		}
	}
	made.shaper.settleMiddle(gone)
	eyes := made.shaper.shapeEyes(all, gone, gone, nil, [2]lids{},
		maths.Vec{})
	made.shaper.shapeEars(all, gone)
	return gone, eyes
}

// meet moves one side until every ruler reads what was asked. What the rulers
// lack is answered all together, and again, for one that lies aslant does not
// read a move in full.
func (made *book) meet(asked map[string]float64, gone moves, side int) {
	const times = 4 // it is nearer by ten each time, or better
	for range times {
		lacks := make([]float64, len(made.direct))
		for i, one := range made.direct {
			lacks[i] = asked[one.Name] - made.reading(one.Measure, gone, side)
		}
		for i, one := range made.direct {
			amount := 0.0
			for k, lack := range lacks {
				amount += made.answer[i][k] * lack
			}
			one.push(gone, amount, side)
		}
	}
}

// Draw makes somebody up: every number drawn about its usual value, and those
// that go together drawn together. Kind says the sex, the survey and any
// numbers that are settled. A face's two sides differ a little.
func Draw(seed uint64, kind Person) (Person, error) {
	made, err := theBook()
	if err != nil {
		return Person{}, err
	}
	return made.draw(seed, kind), nil
}

// draw is Draw, out of one book.
func (made *book) draw(seed uint64, kind Person) Person {
	common := map[string]float64{}
	for i, name := range made.Factors {
		common[name] = drawn(seed, uint64(i))
	}
	who := Person{Man: kind.Man, Survey: kind.Survey,
		Numbers: map[string]float64{}, Left: map[string]float64{},
		Right: map[string]float64{}}
	for _, name := range made.names {
		one := made.Controls[name]
		usual, spread := made.usualOf(one, kind)
		if spread == 0 {
			continue
		}
		at := chances(name)
		shared, own := 0.0, 1.0
		for _, factor := range made.Factors { // in one order, to the last bit
			share := one.Goes[factor]
			shared += share * common[factor]
			own -= share * share
		}
		part := shared + math.Sqrt(max(0, own))*drawn(seed, at)
		who.Numbers[name] = one.held(usual + spread*part)
		// the two sides are nearly alike: a seventh of the spread apart
		if !one.Sideways {
			lean := spread * drawn(seed, at+1) / 7
			who.Left[name] = one.held(who.Numbers[name] + lean/2)
			who.Right[name] = one.held(who.Numbers[name] - lean/2)
		}
	}
	for name, value := range kind.Numbers {
		who.Numbers[name] = value
		delete(who.Left, name)
		delete(who.Right, name)
	}
	return who
}

// chances is where the chances of a control begin. They go by its name and not
// by its place in the book, so that a new control gives nobody another face.
func chances(name string) uint64 {
	sum := fnv.New64a()
	sum.Write([]byte(name)) // it never fails
	return sum.Sum64()
}

// held is a value kept within the control's range.
func (one *Control) held(value float64) float64 {
	return max(one.Range[0], min(one.Range[1], value))
}

// drawn is a number from the usual bell curve, never past two and a half
// spreads either way, by Box and Muller.
func drawn(seed, at uint64) float64 {
	const most = 2.5
	first := noise.Hash2(seed, int64(at), 0)
	second := noise.Hash2(seed, int64(at), 1)
	value := math.Sqrt(-2*math.Log(max(first, 1e-12))) *
		math.Cos(2*math.Pi*second)
	return max(-most, min(most, value))
}

// Head is somebody's head: at rest as New makes it, or doing what Express was
// asked for. Express always starts from the face at rest.
type Head struct {
	who    Person
	values values
	book   *book
	// net is where the net stands, and gone how far each hold has come from
	// where the mould has it.
	net  []maths.Vec
	gone moves
	eyes [2]eyeSculpt
	// beds are what the skin slides on, for each hold of a handle.
	beds []bed
	// face is what it is doing, jaw how many degrees its jaw has dropped, and
	// tongue where the tip of its tongue goes.
	face   Expression
	jaw    float64
	tongue reach
	// held is what its lips are closed round, if anything.
	held *Held
	// still is the head at rest; it is its own.
	still *Head
}

// New makes somebody's head.
func New(who Person) (*Head, error) {
	made, err := theBook()
	if err != nil {
		return nil, err
	}
	all, err := made.valuesOf(who)
	if err != nil {
		return nil, err
	}
	gone, eyes := made.shape(all)
	net, err := made.shaper.moved(gone)
	if err != nil {
		return nil, err
	}
	whole := &Head{who: who, values: all, book: made, net: net, gone: gone,
		eyes: eyes}
	whole.still = whole
	near := made.shaper.mould.frame.net.Neighbours()
	for _, one := range made.shaper.handles {
		for _, point := range one.points {
			whole.beds = append(whole.beds, bedOf(net, near, point))
		}
	}
	return whole, nil
}

// Skin is the head's surface, so finely made: see Coarse, Fine and Finest.
func (head *Head) Skin(levels int) (Skin, error) {
	skin, err := skinOf(levels)
	if err != nil {
		return Skin{}, err
	}
	faces, _ := skin.Triangles()
	made := Skin{Points: skin.Points(head.net), Faces: faces}
	if err := head.crease(made.Points, levels); err != nil {
		return Skin{}, err
	}
	if err := head.foldCheeks(made.Points, levels); err != nil {
		return Skin{}, err
	}
	return made, head.hold(made.Points, levels)
}

// Eye is an eyeball's middle, in the head's space, and how big it is.
type Eye struct {
	Middle        maths.Vec
	Radius, Bulge float64
	// Flat is its height over its width.
	Flat float64
	// Looks is the way it looks.
	Looks maths.Vec
}

// Eyes are the left and the right eyeball, for whoever makes the eyes.
func (head *Head) Eyes() [2]Eye {
	var made [2]Eye
	for side, eye := range head.eyes {
		middle := eye.Globe.At.vec()
		if side == right {
			middle = flipped(middle)
		}
		made[side] = Eye{Middle: middle, Radius: eye.Globe.Radius,
			Bulge: eye.Globe.Bulge, Flat: eye.Globe.Flat,
			Looks: gaze(head.face.Look)}
	}
	return made
}
