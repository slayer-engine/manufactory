package manufacture

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/swatches"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A stack is a craft that is a body of revolution: a capsule, a service
// module, a stage, or a launcher made of them. It is data. stacks.yaml
// lists each as its sections from the bottom up, each with its fittings,
// and whatever stands beside it, as a launcher's boosters do, and this
// file turns any such list into a thing standing on its own zero.

//go:embed stacks.yaml
var stacksRaw []byte

// stackSection is one length of a stack: how wide it is at its bottom
// and at its top, how long it is, what it is made of and how that was
// finished, and where its numbers were read. A painted section names
// its paint, one of the swatches, and no other section names one.
type stackSection struct {
	Part                   string
	Bottom, Top, Length    float64
	Material, Finish, Read string
	Paint                  string
	// Open is how much of the section's foot has no skin, where engines
	// hang; a Bare section has none at all and is only its fittings. Bow
	// is how far the skin swells out halfway up, for a rounded body.
	Open, Bow float64
	Bare      bool
	Fittings  []stackFit
	// made is the section's look, made once when the file is read and
	// held to be sound, so that building a stack afterwards has nothing
	// left to refuse.
	made *thing.Material
}

// painted is the finish the book calls paint.
const painted = "painted"

// look is a section's look: its material under its finish, or, painted,
// under paint of the swatch it names. A painted section with no swatch
// the swatches know, and a paint named on a section that is not painted,
// are refused, saying whose section it was.
func (each stackSection) look(whose string) (*thing.Material, error) {
	part := whose + "'s " + each.Part
	if each.Finish != painted {
		if each.Paint != "" {
			return nil, fmt.Errorf("manufacture: %s names the paint %q and "+
				"is not painted", part, each.Paint)
		}
		return surfaceOf(part, each.Material, each.Finish)
	}
	colour, known := swatches.Named(each.Paint)
	if !known {
		return nil, fmt.Errorf("manufacture: %s is painted %q, which is no "+
			"swatch", part, each.Paint)
	}
	kind, err := materials.ByName(each.Material)
	if err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", part, err)
	}
	made, err := thing.Made(kind, thing.Painted(swatches.Light(colour)))
	if err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", part, err)
	}
	return made, nil
}

// stackBeside is so many of one smaller stack standing round the main
// one, evenly, each against its foot's side: a launcher's boosters.
// Raised is how far above the main stack's foot their own feet are.
type stackBeside struct {
	Part     string
	Count    int
	Raised   float64
	Sections []stackSection
}

// stackRow is one craft: its name, what it is, its sections from the
// bottom up, and what stands beside it.
type stackRow struct {
	Name, Says string
	Sections   []stackSection
	Beside     []stackBeside
}

// stack is the maker of one such craft.
type stack struct{ row stackRow }

// stacksRead is every craft the file lists, read and checked once.
var stacksRead, stacksError = readStacks(stacksRaw)

// sound is whether a length or a width is a number above nought that
// can be built.
func sound(value float64) bool {
	return value > spaceZero && !math.IsInf(value, spaceOne)
}

// soundSections checks one run of sections, the main stack's or a
// booster's: at least one, each with a part named, somewhere its numbers
// were read, a width at each end and a length above nought, and a look
// for its material and finish.
func soundSections(whose string, sections []stackSection,
	engines []rocketEngine,
) error {
	if len(sections) == spaceZero {
		return fmt.Errorf("manufacture: stacks: %s has no sections", whose)
	}
	for at := range sections {
		each := &sections[at]
		if each.Part == "" || each.Read == "" {
			return fmt.Errorf("manufacture: stacks: %s has a section with "+
				"no part named, or nowhere its numbers were read", whose)
		}
		part := whose + "'s " + each.Part
		if !sound(each.Bottom) || !sound(each.Top) || !sound(each.Length) {
			return fmt.Errorf("manufacture: stacks: %s is %v wide at its "+
				"bottom, %v at its top and %v long", part, each.Bottom,
				each.Top, each.Length)
		}
		look, err := each.look(whose)
		if err != nil {
			return err
		}
		if !(each.Open >= spaceZero) || !(each.Open < each.Length) ||
			!(each.Bow >= spaceZero) || math.IsInf(each.Bow, spaceOne) {
			return fmt.Errorf("manufacture: stacks: %s is open %v and "+
				"bowed %v", part, each.Open, each.Bow)
		}
		for fit := range each.Fittings {
			if err := each.Fittings[fit].read(part, engines); err != nil {
				return err
			}
		}
		look.Name = each.Part
		each.made = look
	}
	return nil
}

// readStacks reads the craft a file lists and checks all of each, so
// that making one afterwards cannot fail: a name, no name twice, sound
// sections, and for whatever stands beside it a part named, a count
// above nought, a height that is a number not below nought, and sound
// sections of its own. Nonsense is refused, naming the craft.
func readStacks(raw []byte) ([]stackRow, error) {
	var read struct {
		Engines []rocketEngine
		Stacks  []stackRow
	}
	if err := yamlfile.Read("stacks.yaml", raw, &read); err != nil {
		return nil, err
	}
	for at := range read.Engines {
		if err := read.Engines[at].sound(); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	for _, row := range read.Stacks {
		if row.Name == "" || seen[row.Name] {
			return nil, fmt.Errorf("manufacture: stacks: %q is no name, "+
				"or is a name twice", row.Name)
		}
		seen[row.Name] = true
		if err := soundSections(row.Name, row.Sections, read.Engines); err != nil {
			return nil, err
		}
		for _, each := range row.Beside {
			if each.Part == "" || each.Count <= spaceZero ||
				!(each.Raised >= spaceZero) || math.IsInf(each.Raised, spaceOne) {
				return nil, fmt.Errorf("manufacture: stacks: %s has %d of "+
					"%q beside it, raised %v", row.Name, each.Count,
					each.Part, each.Raised)
			}
			whose := row.Name + "'s " + each.Part
			if err := soundSections(whose, each.Sections, read.Engines); err != nil {
				return nil, err
			}
		}
	}
	return read.Stacks, nil
}

// stackRows supplies every craft the file lists, by name. A file that
// cannot be read is a broken build, and stops it here, as the other
// embedded data files do: a craft that quietly was no kind would be
// worse.
func stackRows() map[string]maker {
	if stacksError != nil {
		panic(stacksError)
	}
	rows := map[string]maker{}
	for _, row := range stacksRead {
		rows[row.Name] = stack{row: row}
	}
	tank, err := coreTankOf(stacksRead)
	if err != nil {
		panic(err)
	}
	rows[tank.Name] = stack{row: tank}
	return rows
}

// sizeOf is how wide a run of sections is at its widest, and how tall.
func sizeOf(sections []stackSection) (wide, tall float64) {
	for _, each := range sections {
		wide = math.Max(wide, math.Max(each.Bottom, each.Top))
		tall += each.Length
	}
	return wide, tall
}

// standoff is how far from the main stack's axis a thing beside it
// stands: the main stack's half width at its foot and the thing's own
// half width, so the two touch.
func (row stack) standoff(beside stackBeside) float64 {
	wide, _ := sizeOf(beside.Sections)
	return (row.row.Sections[spaceZero].Bottom + wide) * spaceHalf
}

// extent is a stack's box, from its recipe and not by making it.
func (row stack) extent(from seed) (maths.Box, error) {
	return row.reach(), nil
}

// reach is a stack's box: as wide as its widest section or fitting and
// whatever stands beside it, and as tall as the tallest of them.
func (row stack) reach() maths.Box {
	_, tall := sizeOf(row.row.Sections)
	var out float64
	for _, each := range row.row.Sections {
		out = math.Max(out, each.reachOf())
	}
	for _, each := range row.row.Beside {
		_, height := sizeOf(each.Sections)
		for _, section := range each.Sections {
			out = math.Max(out, row.standoff(each)+section.reachOf())
		}
		tall = math.Max(tall, each.Raised+height)
	}
	return maths.SegmentBox(maths.V(-out, spaceZero, -out),
		maths.V(out, tall, out), spaceZero)
}

// made keeps quick as a stack's default detail.
func (row stack) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// A stackCraft is one stack being built: its matters, each with a name
// and a look, and the count of its nozzles.
type stackCraft struct {
	assembly    *instrumentAssembly
	matters     map[stackMatter]slot
	nozzles     int
	dark, truss *thing.Material
	iron, pale  *thing.Material
}

// stackMatter is what one matter is known by.
type stackMatter struct {
	name string
	look *thing.Material
}

// matter is the slot for a name in a look, dressed the first time it is
// asked for. Each craft made has its own copy of the look.
func (craft *stackCraft) matter(name string, look *thing.Material) slot {
	key := stackMatter{name, look}
	if where, known := craft.matters[key]; known {
		return where
	}
	where := slot(len(craft.matters))
	worn := *look
	worn.Name = name
	craft.matters[key] = where
	craft.assembly.object.dressed[where] = &worn
	return where
}

// nozzleSlot is a matter of its own for the next nozzle, named so that a
// reader of the made craft can find it.
func (craft *stackCraft) nozzleSlot(engine *rocketEngine) slot {
	craft.nozzles++
	return craft.matter(fmt.Sprintf("%s%s %d", nozzlePrefix, engine.Name,
		craft.nozzles), engine.look)
}

// engineSlots are the matters an engine's fittings share.
func (craft *stackCraft) engineSlots(engine *rocketEngine) engineSlots {
	return engineSlots{
		jacket: craft.matter(engine.Name+" cooling jacket", craft.pale),
		iron:   craft.matter(engine.Name+" mounts and pump", craft.iron),
		duct:   craft.matter(engine.Name+" ducts and chamber", engine.pale),
	}
}

// stood turns a run of sections one on the next at a place, each about
// its own axis in its own look, and draws each one's fittings.
func (craft *stackCraft) stood(sections []stackSection, at maths.Vec) {
	var foot float64
	for _, each := range sections {
		if !each.Bare {
			craft.skin(each, at, foot)
		}
		for _, fit := range each.Fittings {
			craft.fitted(each, at, foot, fit)
		}
		foot += each.Length
	}
}

// skin is a section's own closed body, above whatever of its foot is open.
func (craft *stackCraft) skin(section stackSection, at maths.Vec, foot float64) {
	steps := spaceOne
	if section.Bow != spaceZero {
		steps = bowSteps
	}
	points := [][2]float64{{spaceZero, foot + section.Open}}
	for step := range steps + spaceOne {
		height := section.Open + (section.Length-section.Open)*float64(step)/float64(steps)
		points = append(points, [2]float64{section.radiusAt(height), foot + height})
	}
	points = append(points, [2]float64{spaceZero, foot + section.Length})
	craft.assembly.add(roundProfile{turnedProfile{points: points}},
		maths.NewSubspace(at, maths.Identity, spaceOne),
		craft.matter(section.Part, section.made))
}

// launcherSides is the fewest sides a launcher is cut round at the close
// details: picked, so that nothing ten metres across shows its flats.
const launcherSides = 96

// madeAt builds the stack at a detail: its own sections on its axis,
// and each thing beside it so many times round, evenly.
func (row stack) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, errGood
	}
	around := int(spacecraftValue("sides-" + detail))
	if around >= spacecraftSides {
		around = max(around, launcherSides)
	}
	assembly := &instrumentAssembly{fine: cut{around: around},
		object: good{dressed: looks{}}}
	craft := &stackCraft{assembly: assembly, matters: map[stackMatter]slot{}}
	for _, each := range []struct {
		into             **thing.Material
		material, finish string
	}{
		{&craft.dark, "titanium", "weathered"},
		{&craft.truss, "aluminium", "satin"},
		{&craft.iron, "titanium", "brushed"},
		{&craft.pale, "aluminium", "brushed"},
	} {
		look, err := surfaceOf(row.row.Name, each.material, each.finish)
		if err != nil {
			return good{}, err
		}
		*each.into = look
	}
	craft.stood(row.row.Sections, maths.V(spaceZero, spaceZero, spaceZero))
	for _, each := range row.row.Beside {
		out := row.standoff(each)
		for one := range each.Count {
			round := fullTurn * float64(one) / float64(each.Count)
			craft.stood(each.Sections, maths.V(out*math.Cos(round), each.Raised,
				-out*math.Sin(round)))
		}
	}
	object, err := assembly.finish(row.reach())
	if err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	return *object, nil
}
