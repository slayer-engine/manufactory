package manufacture

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/groom"
	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// What the years do to a vehicle's part: old paint, dents, and what grows.
// Any part may ask for either; neither changes a part that does not.

// vehicleWornSpec is how old a part looks.
type vehicleWornSpec struct {
	Wear   float64      `yaml:"wear"` // nought is new, one is half a century
	Seed   uint64       `yaml:"seed"`
	Plates bool         `yaml:"plates"` // painted as riveted strakes
	Planks bool         `yaml:"planks"` // timber boards, not metal
	Rings  float64      `yaml:"rings"`  // the marks barnacles left
	Scar   *vehicleScar `yaml:"scar"`   // a plated hull's only
}

// vehicleScar is a gouge along a plated hull that was closed with staples.
// From and To are a place along the hull and an angle round it in degrees,
// nought to starboard and ninety up.
type vehicleScar struct {
	From [2]float64 `yaml:"from"`
	To   [2]float64 `yaml:"to"`
	Wide float64    `yaml:"wide"`
	Deep float64    `yaml:"deep"`
}

var errWorn = errors.New("worn needs a wear and rings of 0 to 1, and a scar " +
	"only on a plated hull, wide and deep over nought and under a metre")

// checkWorn says whether a part's age and growth can be made.
func (spec vehiclePartSpec) checkWorn() error {
	if worn := spec.Worn; worn != nil {
		if !(worn.Wear >= 0 && worn.Wear <= 1) || !(worn.Rings >= 0 && worn.Rings <= 1) {
			return errWorn
		}
		if scar := worn.Scar; scar != nil && (spec.Shape != "plated-hull" ||
			!(scar.Wide > 0 && scar.Wide < 1) || !(scar.Deep > 0 && scar.Deep < 1) ||
			!vehicleValues([]float64{scar.From[0], scar.From[1], scar.To[0], scar.To[1]}, 10000)) {
			return errWorn
		}
	}
	for _, coat := range spec.Groom {
		if err := coat.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// grownRoom is how far a part's growth can stand out from it.
func (spec vehiclePartSpec) grownRoom() float64 {
	room := 0.0
	for _, coat := range spec.Groom {
		room = max(room, coat.Most)
	}
	return room
}

// apart is a part's pieces as placed things, in its own colour if it has one.
func (item vehiclePart) apart(parts *showcaseBuild, finishes looks) ([]thing.Thing, error) {
	own := finishes[item.finish]
	if c := item.spec.Colour; c != nil {
		tinted := *own
		tinted.Colour = maths.RGB(c[0], c[1], c[2])
		if item.spec.Shape == "plated-hull" {
			// a renderer may keep one look to a name
			tinted.Name = fmt.Sprintf("%s, %.4f %.4f %.4f", own.Name, c[0], c[1], c[2])
		}
		own = &tinted
	}
	var pieces []thing.Thing
	for _, piece := range parts.object.parts {
		made, err := piece.ownMesh()
		if err != nil {
			return nil, err
		}
		look := finishes[piece.of]
		if piece.of == item.finish {
			look = own
		}
		pieces = append(pieces, thing.Thing{Shape: made, Material: look,
			Motion: thing.Still(piece.space.Within(item.frame))})
	}
	for _, piece := range parts.object.native {
		if piece.Material == finishes[item.finish] {
			piece.Material = own
		}
		piece.Motion = thing.PlaceMotion(piece.Motion, item.frame)
		pieces = append(pieces, piece)
	}
	// a clear dome lets the light through: it throws no solid shadow. Nor do the
	// panes in a hull that is plate round them.
	whole, panes := item.glazed(), item.spec.Shape == "plated-hull"
	for i := range pieces {
		if whole || panes && pieces[i].Material == finishes[showcaseClearGlass] {
			pieces[i].Attrs.Clear = true
		}
	}
	return pieces, nil
}

// aged is a part's pieces with their old paint and what grows on them. index
// tells one part's materials from another's.
func (item vehiclePart) aged(pieces []thing.Thing, index int) ([]thing.Thing, error) {
	bare := append([]thing.Thing(nil), pieces...)
	if worn := item.spec.Worn; worn != nil {
		for i := range pieces {
			made := pieces[i].Material
			if !takesGrowth(made) || made.Texture != nil {
				continue
			}
			old := *made
			old.Name = fmt.Sprintf("%s, worn %d.%d", made.Name, index, i)
			old.Gloss *= 1 - .75*worn.Wear
			old.Texture = weathering.Metal{Space: pieces[i].Motion.At(0), Base: made.Colour,
				Seed: worn.Seed, Wear: worn.Wear, Plates: worn.Plates, Rings: worn.Rings,
				Copper: made.Colour.G > 1.5*made.Colour.B}
			if worn.Planks {
				old.Texture = weathering.Planks{Space: pieces[i].Motion.At(0),
					Base: made.Colour, Seed: worn.Seed, Wear: worn.Wear}
			}
			pieces[i].Material = &old
		}
	}
	for number, coat := range item.spec.Groom {
		// what stands still is one skin, so a colony crosses from piece to
		// piece; what moves carries its own
		var still groom.Skin
		for i, piece := range bare {
			if !takesGrowth(piece.Material) {
				continue
			}
			skin, err := groomSkin(piece.Shape)
			if err != nil {
				return nil, fmt.Errorf("groom: %w", err)
			}
			space := piece.Motion.At(0)
			if piece.Motion.At(1e9) != space {
				grown, err := grownOn(skin, coat, space, piece.Motion, fmt.Sprintf("%d.%d.%d", index, number, i))
				if err != nil {
					return nil, err
				}
				pieces = append(pieces, grown...)
				continue
			}
			still = joinedSkin(still, skin, space)
		}
		grown, err := grownOn(still, coat, maths.Local(), thing.Still(maths.Local()), fmt.Sprintf("%d.%d", index, number))
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, grown...)
	}
	return pieces, nil
}

// takesGrowth is whether a surface wears and is grown on: not glass, nor a
// lamp.
func takesGrowth(made *thing.Material) bool {
	return made != nil && made.Through == 0 && made.Glow == (maths.Light{}) && made.Shine == nil
}

// joinedSkin is a skin with another added, placed by its space.
func joinedSkin(whole, piece groom.Skin, space maths.Subspace) groom.Skin {
	first := len(whole.Points)
	for _, p := range piece.Points {
		whole.Points = append(whole.Points, space.Out(p))
	}
	for _, f := range piece.Faces {
		whole.Faces = append(whole.Faces, [3]int{f[0] + first, f[1] + first, f[2] + first})
	}
	return whole
}

// groomSkin is a shape's triangles.
func groomSkin(made shape.Shape) (groom.Skin, error) {
	switch made := made.(type) {
	case *shape.Mesh:
		return groom.Skin{Points: made.Vertices, Faces: made.Faces}, nil
	case *mesh.Mesh:
		return groom.Skin{Points: made.Points(), Faces: made.Faces()}, nil
	}
	return groom.Skin{}, fmt.Errorf("nothing grows on a %T", made)
}

// The colours of what grows; picked after photographs.
var groomLooks = [groom.Tissues]struct {
	name         string
	clean, dirty maths.Light
	gloss        float64
}{
	groom.Shell: {"barnacle shell", maths.RGB(.66, .60, .49), maths.RGB(.20, .185, .135), .06},
	groom.Flesh: {"barnacle flesh", maths.RGB(.36, .13, .065), maths.RGB(.12, .05, .035), .25},
	groom.Nacre: {"mussel shell", maths.RGB(.024, .030, .058), maths.RGB(.13, .125, .125), .40},
	groom.Frond: {"weed", maths.RGB(.115, .125, .028), maths.RGB(.050, .040, .014), .12},
}

// grownOn grows a coat on a skin that stands in a space and moves as given.
func grownOn(skin groom.Skin, coat groom.Coat, space maths.Subspace, motion thing.Motion, name string) ([]thing.Thing, error) {
	if len(skin.Faces) == 0 {
		return nil, nil
	}
	fore := space.Orientation.In(maths.V(0, 0, -1))
	roots, err := coat.Roots(skin, space.Orientation.In(maths.YAxis), fore)
	if err != nil {
		return nil, err
	}
	// a hold of roots at a time, so that no mesh is vast and each is built
	// on a core of its own
	const hold = 1500
	holds := make([]*groom.Bodies, (len(roots)+hold-1)/hold)
	skins := make([][groom.Tissues]*shape.Mesh, len(holds))
	faults := make([]error, len(holds))
	var all sync.WaitGroup
	for i := range holds {
		all.Go(func() {
			holds[i] = coat.Grown(roots[i*hold:min((i+1)*hold, len(roots))], fore.Neg())
			for tissue, body := range holds[i] {
				if len(body.Faces) > 0 && faults[i] == nil {
					skins[i][tissue], faults[i] = shape.NewSurfaceMesh(body.Points, body.Faces, body.Normals)
				}
			}
		})
	}
	all.Wait()
	if err := errors.Join(faults...); err != nil {
		return nil, fmt.Errorf("groom %s: %w", coat.Grow, err)
	}
	var things []thing.Thing
	for at := range len(skins) * int(groom.Tissues) {
		tissue := at % int(groom.Tissues)
		made := skins[at/int(groom.Tissues)][tissue]
		if made == nil {
			continue
		}
		look := groomLooks[tissue]
		things = append(things, thing.Thing{Shape: made, Motion: motion, Material: &thing.Material{
			Name: fmt.Sprintf("%s %s", look.name, name), Colour: look.clean, Gloss: look.gloss,
			Texture: weathering.Shell{Space: space, Clean: look.clean, Dirty: look.dirty, Seed: coat.Seed},
		}})
	}
	return things, nil
}

// The plated hull's facets and hurts, in metres; picked.
const (
	platedCell  = .16
	platedDish  = .045 // how far a plate sags between its frames
	platedLap   = .014 // how far every other strake stands proud
	platedKnock = 16   // the dents in a hull with all its wear
)

// platedHull is a loft through body sections, skinned in riveted plates that
// have sagged between their frames, and dented and gouged by its wear.
func (b *showcaseBuild) platedHull(role slot, spec vehiclePartSpec) {
	worn := vehicleWornSpec{}
	if spec.Worn != nil {
		worn = *spec.Worn
	}
	rows := spec.Sections
	from, to, wide := rows[0][0], rows[len(rows)-1][0], 0.0
	for _, row := range rows {
		wide = max(wide, row[1], (row[3]-row[2])/2)
	}
	count := max(2, int(math.Ceil((to-from)/platedCell)))
	sides := max(24, int(math.Ceil(fullTurn*wide/platedCell)))
	hull := func(z, angle float64) maths.Vec {
		at, _ := hullAt(rows, z, angle)
		return at
	}
	ports, panes := spec.cutPorts(), spec.glass()
	var knocks [platedKnock]struct {
		at         maths.Vec
		size, deep float64
	}
	for i := range knocks {
		draw := func(use uint64) float64 { return noise.Hash2(worn.Seed+90, int64(i), int64(use)) }
		knocks[i].at = hull(from+(to-from)*draw(0), fullTurn*draw(1))
		knocks[i].size, knocks[i].deep = .4+1.5*draw(2)*draw(2), .06+.30*draw(3)*draw(3)
	}
	skin := func(row, side int) maths.Vec {
		z := from + (to-from)*float64(row)/float64(count)
		angle := fullTurn * float64(side) / float64(sides)
		for _, pane := range panes {
			z, angle = pane.drawn(z, angle, (to-from)/float64(count), fullTurn/float64(sides))
		}
		at := hull(z, angle)
		whole, drawn := trued(ports, at)
		for _, pane := range panes {
			whole *= pane.whole(z, angle, wide)
		}
		if worn.Wear == 0 || whole == 0 {
			return drawn
		}
		strake, column, along, around := weathering.Plate(at)
		sag := math.Sin(math.Pi*min(along/weathering.Strake, .5)) * math.Sin(math.Pi*min(around/weathering.Course, .5))
		in := platedDish*sag*(.4+1.2*noise.Hash3(worn.Seed+91, strake, column, 0)) + platedLap*float64(strake&1)
		for _, knock := range knocks {
			far := at.Sub(knock.at).Len() / knock.size
			in += knock.deep * math.Exp(-far*far*2.2)
		}
		in *= worn.Wear
		if worn.Scar != nil {
			off, inside := worn.Scar.off(z, angle, wide, worn.Seed)
			in += inside * worn.Scar.Deep * (math.Exp(-off*off*3) - .34*math.Exp(-(off-1.25)*(off-1.25)*9))
		}
		in *= whole
		middle := maths.V(0, at.Y-math.Sin(angle)*wide, z)
		return at.Sub(maths.V(at.X, at.Y-middle.Y, 0).Unit().Scale(in * min(1, math.Hypot(at.X, at.Y))))
	}
	var body groom.Body
	body.Grid(count+1, sides, skin)
	pierced(&body, ports)
	for _, pane := range panes {
		pane.opened(&body)
	}
	ends := [2]int{0, count * sides}
	for end, first := range ends {
		if len(panes) > 0 {
			break
		}
		middle := maths.V(0, 0, [2]float64{from, to}[end])
		tip, facing := len(body.Points), maths.V(0, 0, float64(2*end-1))
		body.Points, body.Normals = append(body.Points, middle), append(body.Normals, facing)
		for k := range sides {
			a, c := first+k, first+(k+1)%sides
			if end == 0 {
				a, c = c, a
			}
			body.Faces = append(body.Faces, [3]int{a, c, tip})
		}
	}
	b.surfaceMesh(role, body)
	for _, port := range ports {
		b.portFittings(role, port)
	}
	for _, pane := range panes {
		b.glazing(role, rows, pane)
	}
	if worn.Scar != nil {
		b.staples(role, *worn.Scar, func(z, angle float64) maths.Vec { return hull(z, angle) })
	}
}

// off is how far a place is from the scar's middle, in its half widths, and
// how much of the scar there is there: none past its ends.
func (scar vehicleScar) off(z, angle, radius float64, seed uint64) (float64, float64) {
	t := (z - scar.From[0]) / (scar.To[0] - scar.From[0])
	path := (scar.From[1] + (scar.To[1]-scar.From[1])*t) * maths.Degree
	path += .10 * noise.Gradient(seed+92, z*.55, 0, 0)
	away := math.Abs(math.Remainder(angle-path, fullTurn)) * radius
	narrow := math.Sqrt(max(0, 4*t*(1-t)))
	if narrow == 0 {
		return math.Inf(1), 0
	}
	torn := scar.Wide * narrow * (.75 + .6*math.Abs(noise.Gradient(seed+93, z*1.7, 0, 0)))
	return away / torn, narrow
}

// staples are bent iron bars driven across the scar to hold it shut.
func (b *showcaseBuild) staples(role slot, scar vehicleScar, hull func(z, angle float64) maths.Vec) {
	long := math.Abs(scar.To[0] - scar.From[0])
	count := max(2, int(long/1.05))
	for i := range count {
		t := (float64(i) + .5 + .3*(noise.Hash(uint64(count), int64(i))-.5)) / float64(count)
		z := scar.From[0] + (scar.To[0]-scar.From[0])*t
		angle := (scar.From[1] + (scar.To[1]-scar.From[1])*t) * maths.Degree
		slant := .5 * (noise.Hash(uint64(count)+1, int64(i)) - .5)
		var bar []maths.Vec
		for _, step := range [][2]float64{{-1, -.05}, {-1, .13}, {-.45, .17}, {.45, .17}, {1, .13}, {1, -.05}} {
			at := hull(z+slant*step[0], 0)
			reach := 2.1 * scar.Wide / max(math.Abs(at.X), .5)
			at = hull(z+slant*step[0], angle+reach*step[0])
			bar = append(bar, at.Add(maths.V(at.X, at.Y, 0).Unit().Scale(step[1])))
		}
		b.beam(role, .058, bar...)
	}
}

// surfaceMesh adds a ready skin in one finish.
func (b *showcaseBuild) surfaceMesh(role slot, body groom.Body) {
	made, err := shape.NewSurfaceMesh(body.Points, body.Faces, body.Normals)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native, thing.Thing{
		Shape: made, Material: b.object.dressed[role], Motion: thing.Still(maths.Local())})
}
