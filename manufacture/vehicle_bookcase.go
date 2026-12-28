package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A bookcase is shelves and what stands on them, each book its own. It stands
// on y nought with its middle on x nought, its back at z nought, and looks along
// plus z. Under a curved hull each shelf stops where the hull comes down on it.
type vehicleBookcase struct {
	// Pitch is from one shelf to the next.
	Pitch float64 `yaml:"pitch"`
	// Thick is a book's usual thickness; most are near it and a few are far off.
	Thick float64 `yaml:"thick"`
	// Plinth is how high the lowest shelf is off the ground. Nought hangs the case.
	Plinth float64 `yaml:"plinth"`
	// Under is a circle the whole case has to stay inside, as a hull is: its
	// middle in the case's own x and y, and its radius. Nought is no such thing.
	Under struct {
		Middle [2]float64 `yaml:"middle"`
		Radius float64    `yaml:"radius"`
	} `yaml:"under"`
}

var errBookcase = errors.New("a bookcase wants size [width, height, depth] and its " +
	"bookcase: a pitch of 0.2 to 0.6 m, books 0.012 to 0.06 m thick, and room under " +
	"its hull for one shelf")

const (
	caseBoard   = .022 // a shelf's thickness
	caseBay     = .92  // from one upright to the next, at most
	caseLeast   = .22  // the shortest shelf worth having
	bookSquare  = .003
	bookSpine   = 5 // flats round a spine
	bookBacking = .012
)

// bookCloths are the colours of cloth and leather that books are bound in,
// picked by eye from old college libraries; the first ones are the commonest.
var bookCloths = [][3]float64{
	{.105, .034, .016}, {.150, .062, .024}, {.062, .026, .014}, {.200, .110, .045},
	{.020, .045, .030}, {.032, .070, .048}, {.018, .026, .062}, {.030, .048, .105},
	{.115, .014, .018}, {.170, .028, .022}, {.024, .020, .020}, {.060, .056, .050},
	{.290, .215, .120}, {.380, .310, .200}, {.075, .020, .045}, {.110, .095, .040},
	{.045, .085, .090}, {.240, .075, .030}, {.140, .130, .110}, {.052, .038, .080},
}

// shelfRoom is one shelf: how high its boards' top is, and from where to where.
type shelfRoom struct{ y, from, to float64 }

// shelves are the shelves there is room for.
func (spec vehiclePartSpec) shelves() []shelfRoom {
	c, wide := spec.Bookcase, spec.Size[0]/2
	var rooms []shelfRoom
	for y := c.Plinth + caseBoard; y+c.Pitch <= spec.Size[1]+1e-9; y += c.Pitch {
		room := shelfRoom{y: y, from: -wide, to: wide}
		if r := c.Under.Radius; r > 0 {
			up := max(math.Abs(y+c.Pitch-c.Under.Middle[1]), math.Abs(y-c.Under.Middle[1]))
			if up >= r {
				continue
			}
			half := math.Sqrt(r*r - up*up)
			room.from, room.to = max(room.from, c.Under.Middle[0]-half), min(room.to, c.Under.Middle[0]+half)
		}
		if room.to-room.from >= caseLeast {
			rooms = append(rooms, room)
		}
	}
	return rooms
}

// checkBookcase refuses a bookcase that cannot be built, and says the room one
// takes.
func (spec vehiclePartSpec) checkBookcase() (maths.Box, error) {
	c := spec.Bookcase
	w, h, d := spec.Size[0], spec.Size[1], spec.Size[2]
	if c == nil || !vehicleDims(w, h, d) || !(c.Pitch >= .2 && c.Pitch <= .6) ||
		!(c.Thick >= .012 && c.Thick <= .06) || !(c.Under.Radius >= 0) || !(c.Plinth >= 0 && c.Plinth <= .5) || d < .15 || d > .6 ||
		w > 40 || h > 12 || len(spec.shelves()) == 0 {
		return maths.Box{}, fmt.Errorf("%q: %w", spec.Name, errBookcase)
	}
	return maths.NewBox(maths.V(-w/2-.03, 0, 0), maths.V(w/2+.03, h+.03, d+.03)), nil
}

// prismPile gathers closed prisms into one skin.
type prismPile struct{ pile glassPile }

// prism adds an outline of x and z, turned left as seen from above, from one
// height to another, all put where the frame says.
func (s *prismPile) prism(outline [][2]float64, low, high float64, at func(maths.Vec) maths.Vec) {
	first, n := len(s.pile.corners), len(outline)
	for _, y := range []float64{low, high} {
		for _, p := range outline {
			s.pile.corners = append(s.pile.corners, at(maths.V(p[0], y, p[1])))
		}
	}
	for i := range n {
		j := (i + 1) % n
		a, b, c, d := first+i, first+j, first+n+i, first+n+j
		s.pile.faces = append(s.pile.faces, [3]int{a, c, b}, [3]int{b, c, d})
	}
	for i := 1; i < n-1; i++ {
		s.pile.faces = append(s.pile.faces, [3]int{first, first + i, first + i + 1},
			[3]int{first + n, first + n + i + 1, first + n + i})
	}
}

// block is a prism that is a plain box.
func (s *prismPile) block(x0, x1, y0, y1, z0, z1 float64, at func(maths.Vec) maths.Vec) {
	s.prism([][2]float64{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}, y0, y1, at)
}

// shelvedBook is how one book is made.
type shelvedBook struct {
	thick, high, deep float64
	cloth             int
	bands, gilded     bool
}

// stock fills a shelf between two uprights.
func (l *library) stock(seed uint64, row, bay int64, from, to, y, clear, deep, usual float64) {
	use := int64(0)
	draw := func() float64 { use++; return noise.Hash3(seed, row*64+bay, use, 0) }
	fresh := func() shelvedBook {
		// most are near the usual thickness, and the odd one is a brick
		t := usual * (.50 + .55*draw() + .55*draw()*draw() + 1.1*math.Pow(draw(), 7))
		return shelvedBook{thick: t, high: clear * (.60 + .37*math.Sqrt(draw())), deep: (deep - .042) * (.70 + .30*draw()),
			cloth: min(int(float64(len(bookCloths))*math.Pow(draw(), 1.25)), len(bookCloths)-1),
			bands: draw() < .38, gilded: draw() < .62}
	}
	const air = .0008
	x, end := from+.004, to-.004
	set, of := 0, shelvedBook{}
	for {
		one := of
		if set == 0 {
			one = fresh()
			if draw() < .055 {
				set, of = 4+int(draw()*12), one
			}
		} else {
			set--
		}
		// a set of volumes is of one height and cloth, and not of one thickness
		if set > 0 {
			one.thick *= .85 + .3*draw()
		}
		one = one.stepped()
		if x+one.thick > end {
			return
		}
		front := deep - .018 - .022*draw()
		stand := func(x, lean float64) maths.Subspace {
			return maths.NewSubspace(maths.V(x, y, front-one.deep),
				maths.Rotation(maths.ZAxis, lean), 1)
		}
		if set == 0 && draw() < .016 && end-x > .34 {
			// a few laid flat, the biggest at the bottom
			up, wide := y, min(one.high, .26)
			for range 2 + int(draw()*4) {
				flat := fresh()
				flat.high = wide
				flat = flat.stepped()
				if up+flat.thick > y+clear*.9 {
					break
				}
				l.put(flat, maths.NewSubspace(
					maths.V(x+wide, up, front-flat.deep),
					maths.Rotation(maths.ZAxis, math.Pi/2), 1))
				up += flat.thick + air
				wide *= .97
			}
			x += min(one.high, .26) + .006
			continue
		}
		if set == 0 && draw() < .020 && end-x > .20 {
			// somebody has it out, and its neighbour has fallen into the room
			lean := .13 + .10*draw()
			l.put(one, stand(x+one.high*math.Sin(lean), lean))
			x += one.high*math.Sin(lean) + one.thick*math.Cos(lean) + .004
			continue
		}
		l.put(one, stand(x, 0))
		x += one.thick + air
	}
}

// books are the case's books, their bindings cut in a bindery that other cases
// may share. Its boards are drawn by bookcase.
func (spec vehiclePartSpec) books(kept *bookBindings) *library {
	c, deep := spec.Bookcase, spec.Size[2]
	made := &library{bookBindings: kept,
		bound: make([][]shape.MeshMember, len(bookCloths))}
	for row, room := range spec.shelves() {
		bays := max(1, int(math.Ceil((room.to-room.from)/caseBay)))
		wide := (room.to - room.from) / float64(bays)
		for bay := range bays {
			from := room.from + wide*float64(bay)
			made.stock(spec.Seed, int64(row), int64(bay), from+caseBoard/2, from+wide-caseBoard/2,
				room.y, c.Pitch-caseBoard, deep-bookBacking, c.Thick)
		}
	}
	return made
}

// bookcase draws the boards and the books on them.
func (spec vehiclePartSpec) bookcase(b *showcaseBuild) error {
	c, deep := spec.Bookcase, spec.Size[2]
	var flat, tall prismPile
	rooms := spec.shelves()
	for i, room := range rooms {
		flat.block(room.from-caseBoard/2, room.to+caseBoard/2, room.y-caseBoard, room.y, 0, deep, still)
		tall.block(room.from, room.to, room.y, room.y+c.Pitch-caseBoard, 0, bookBacking, still)
		bays := max(1, int(math.Ceil((room.to-room.from)/caseBay)))
		wide := (room.to - room.from) / float64(bays)
		for bay := range bays + 1 {
			x := room.from + wide*float64(bay)
			tall.block(x-caseBoard/2, x+caseBoard/2, room.y, room.y+c.Pitch-caseBoard, bookBacking, deep-.002, still)
		}
		if i == len(rooms)-1 || rooms[i+1].y-room.y > c.Pitch*1.01 {
			top := room.y + c.Pitch
			flat.block(room.from-caseBoard/2, room.to+caseBoard/2, top-caseBoard, top, 0, deep+.012, still)
		}
	}
	if low := rooms[0]; c.Plinth > 0 && low.y == c.Plinth+caseBoard {
		flat.block(low.from, low.to, 0, c.Plinth, 0, deep-.03, still)
	}
	put := func(from prismPile, of thing.Material) error {
		if len(from.pile.faces) == 0 {
			return nil
		}
		made, err := mesh.New(from.pile.corners, from.pile.faces, nil, false)
		if err != nil {
			return fmt.Errorf("bookcase's %s: %w", of.Name, err)
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: made,
			Motion: thing.Still(maths.Local()), Material: &of})
		return nil
	}
	stack := func(from []shape.MeshMember, of thing.Material) error {
		if len(from) == 0 {
			return nil
		}
		made, err := shape.NewMeshGroup(from)
		if err != nil {
			return fmt.Errorf("bookcase's %s: %w", of.Name, err)
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: made,
			Motion: thing.Still(maths.Local()), Material: &of})
		return nil
	}
	oak := maths.RGB(.36, .115, .034)
	board := func(name string, along, across maths.Vec) thing.Material {
		return thing.Material{Name: fmt.Sprintf("bookcase %s, %d", name, spec.Seed), Colour: oak,
			Gloss: .8, Index: 1.5, Satin: .22,
			Texture: weathering.Timber{Base: oak, Along: along, Across: across, Seed: spec.Seed}}
	}
	if b.bindings == nil {
		b.bindings = newBookBindings()
	}
	held := spec.books(b.bindings)
	if held.fault != nil {
		return held.fault
	}
	faults := []error{put(flat, board("shelves", maths.V(1, 0, 0), maths.V(0, 0, 1))),
		put(tall, board("uprights", maths.V(0, 1, 0), maths.V(0, 0, 1))),
		stack(held.leaves, thing.Material{Name: "book leaves", Colour: maths.RGB(.56, .48, .34)}),
		stack(held.gilt, thing.Material{Name: "book gilding", Colour: maths.RGB(.40, .27, .08),
			Metal: brassMetal(), Gloss: .8, Satin: .35})}
	for i, cloth := range held.bound {
		faults = append(faults, stack(cloth, thing.Material{Name: fmt.Sprintf("book cloth %d", i),
			Colour: maths.RGB(bookCloths[i][0], bookCloths[i][1], bookCloths[i][2]),
			Gloss:  .28, Index: 1.45, Satin: .5}))
	}
	return errors.Join(faults...)
}
