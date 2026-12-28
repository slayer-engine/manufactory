package sailing

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Boat is a sailboat as its author writes it: a class, and any numbers of its
// own. A number left out is nil, and is the class's.
type Boat struct {
	Class        string   `yaml:"class"`
	Length       *float64 `yaml:"length,omitempty"`
	Waterline    *float64 `yaml:"waterline,omitempty"`
	Beam         *float64 `yaml:"beam,omitempty"`
	Draft        *float64 `yaml:"draft,omitempty"`
	Displacement *float64 `yaml:"displacement,omitempty"`
	Freeboard    *float64 `yaml:"freeboard,omitempty"`
	Sheer        *float64 `yaml:"sheer,omitempty"`
	BowOverhang  *float64 `yaml:"bow-overhang,omitempty"`
	Bilge        *float64 `yaml:"bilge,omitempty"`
	Heel         *float64 `yaml:"heel,omitempty"`
	// Bow is spoon or plumb, and Stern counter or plumb.
	Bow   string `yaml:"bow,omitempty"`
	Stern string `yaml:"stern,omitempty"`
}

// The ends a boat has when nobody says.
const (
	bowUsual, sternUsual = "spoon", "counter"
)

// overhangsLeast is the shortest both overhangs may be together, a share of the
// length: a boat's ends are never quite upright.
const overhangsLeast = .006

// said are the numbers the author wrote, by name.
func (boat Boat) said() map[string]*float64 {
	return map[string]*float64{Length: boat.Length,
		Waterline: boat.Waterline, Beam: boat.Beam, Draft: boat.Draft,
		Displacement: boat.Displacement, Freeboard: boat.Freeboard,
		Sheer: boat.Sheer, BowOverhang: boat.BowOverhang,
		Bilge: boat.Bilge, Heel: boat.Heel}
}

// Says is whether her author wrote a number, by its name.
func (boat Boat) Says(name string) bool { return boat.said()[name] != nil }

// design is a boat with every number known: hers, or her class's.
type design struct {
	class      Class
	name       string
	numbers    map[string]float64
	bow, stern End
	bowName    string
	sternName  string
	said       map[string]bool // the numbers that are her author's own
	gave       string          // the end that was first given overhang by the other
}

// designed fills in what the author left out, and refuses what cannot be. A
// refusal names the number, its range and what would do.
func (boat Boat) designed() (design, error) {
	class, err := ClassNamed(boat.Class)
	if err != nil {
		return design{}, err
	}
	made := design{class: class, name: boat.Class,
		numbers: map[string]float64{}, bowName: bowUsual,
		sternName: sternUsual}
	if err := made.ends(boat); err != nil {
		return design{}, err
	}
	said := boat.said()
	var refused []error
	for _, name := range Order() {
		value, err := made.number(name, said[name])
		refused = append(refused, err)
		made.numbers[name] = value
	}
	if err := errors.Join(refused...); err != nil {
		return design{}, err
	}
	made.said = map[string]bool{}
	for name, value := range said {
		made.said[name] = value != nil
	}
	made.fitted(said)
	return made, made.overhangs()
}

// fitted moves a length or a waterline that nobody said to where the ends that
// were asked for have room, and the bow's overhang with it.
func (made *design) fitted(said map[string]*float64) {
	least := made.bow.Least + made.stern.Least
	most := made.bow.Most + made.stern.Most
	clamp := func(name string, low, high float64) {
		number := made.class.Numbers[name]
		value := min(max(made.numbers[name], low), high)
		made.numbers[name] = min(max(value, number.Least), number.Most)
	}
	if length := made.numbers[Length]; said[Waterline] == nil {
		clamp(Waterline, length*(1-most), length*(1-least))
	} else if water := made.numbers[Waterline]; said[Length] == nil {
		clamp(Length, water/(1-least), water/(1-most))
	}
	for name, of := range map[string]string{Displacement: ofWeight,
		BowOverhang: ofOverhangs} {
		number := made.class.Numbers[name]
		if said[name] == nil && number.Of == of {
			made.numbers[name] = made.usual(name, number)
		}
	}
}

// Order is the numbers in the order an author thinks of them, each after what
// its usual hangs on.
func Order() []string {
	return []string{Length, Waterline, Beam, Draft, Displacement, Freeboard,
		Sheer, BowOverhang, Bilge, Heel}
}

// ends finds the sort of bow and stern that was asked for.
func (made *design) ends(boat Boat) error {
	if boat.Bow != "" {
		made.bowName = boat.Bow
	}
	if boat.Stern != "" {
		made.sternName = boat.Stern
	}
	var known bool
	if made.bow, known = made.class.Bows[made.bowName]; !known {
		return fmt.Errorf("bow %q: a %s's is one of %s", made.bowName,
			made.name, words(made.class.Bows))
	}
	if made.stern, known = made.class.Sterns[made.sternName]; !known {
		return fmt.Errorf("stern %q: a %s's is one of %s", made.sternName,
			made.name, words(made.class.Sterns))
	}
	return nil
}

// number is one number: what was said, if it is in range, or the usual.
func (made *design) number(name string, said *float64) (float64, error) {
	number := made.class.Numbers[name]
	if said == nil {
		return made.usual(name, number), nil
	}
	return *said, number.Allows(name, *said)
}

// usual is what a number is when nobody says, which may hang on others.
func (made *design) usual(name string, number Number) float64 {
	class, numbers := made.class, made.numbers
	switch number.Of {
	case ofWeight:
		const solid = 3 // a weight grows as a length does, three ways at once
		ratio := numbers[Waterline] / class.Numbers[Waterline].Usual
		return min(max(number.Usual*math.Pow(ratio, solid), number.Least),
			number.Most)
	case ofOverhangs:
		return made.bowShare(number.Usual)
	}
	return number.Usual
}

// bowShare is how much of both overhangs is the bow's: the share, as near as
// what sort of ends they are lets it be.
func (made *design) bowShare(share float64) float64 {
	length := made.numbers[Length]
	both := length - made.numbers[Waterline]
	least := max(made.bow.Least*length, both-made.stern.Most*length)
	most := min(made.bow.Most*length, both-made.stern.Least*length)
	return min(max(share*both, least), max(least, most))
}

// overhangs refuses ends that the length and the waterline leave no room for, or
// too much.
func (made design) overhangs() error {
	length, water := made.numbers[Length], made.numbers[Waterline]
	bow := made.numbers[BowOverhang]
	both := length - water
	least := (made.bow.Least + made.stern.Least) * length
	most := (made.bow.Most + made.stern.Most) * length
	switch {
	case both < max(least, overhangsLeast*length)-nearly:
		return fmt.Errorf("length %s less waterline %s leaves %s m for both "+
			"overhangs, and a %s bow with a %s stern needs %s: a waterline of "+
			"%s would do", figure(length), figure(water), figure(both),
			made.bowName, made.sternName, figure(least), figure(length-least))
	case both > most+nearly:
		return fmt.Errorf("length %s less waterline %s leaves %s m for both "+
			"overhangs, and a %s bow with a %s stern takes no more than %s: a "+
			"waterline of %s would do", figure(length), figure(water),
			figure(both), made.bowName, made.sternName, figure(most),
			figure(length-most))
	}
	low := max(made.bow.Least*length, both-made.stern.Most*length)
	high := min(made.bow.Most*length, both-made.stern.Least*length)
	if bow < low-nearly || bow > high+nearly {
		return fmt.Errorf("bow-overhang %s: with length %s and waterline %s "+
			"there are %s m for both ends, so a %s bow with a %s stern may "+
			"have %s to %s", figure(bow), figure(length), figure(water),
			figure(both), made.bowName, made.sternName, figure(low),
			figure(high))
	}
	return nil
}

// nearly is how near two lengths are one, in metres.
const nearly = 1e-6

// figure is a number as a person writes it: to the centimetre, with no idle
// noughts.
func figure(value float64) string {
	const hundred = 100
	return fmt.Sprintf("%g", math.Round(value*hundred)/hundred)
}

// Known is whether a name is one of a boat's numbers.
func Known(name string) bool { return slices.Contains(Order(), name) }
