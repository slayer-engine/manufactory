package manufacture

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/assess/coach"
	"github.com/slayer-engine/manufactory/manufacture/groom"
	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"
)

// VehicleProfileKind names a scene recipe which loads an authored vehicle.
const VehicleProfileKind = "vehicle"

type vehicleSpec struct {
	Version    int                     `yaml:"version"`
	Name       string                  `yaml:"name"`
	BaseTruck  string                  `yaml:"base-truck"`
	Paint      [3]float64              `yaml:"paint"`
	Trim       [3]float64              `yaml:"trim"`
	Mounts     map[string]vehicleMount `yaml:"mounts"`
	Parts      []vehiclePartSpec       `yaml:"parts"`
	PowerUnits []VehiclePowerUnit      `yaml:"power-units"`
	Bays       []vehicleBaySpec        `yaml:"bays"`
	// Lamps are the lights it carries.
	Lamps []vehicleLamp `yaml:"lamps,omitempty"`
	// Root is the mount that everything hangs on which names no other.
	Root string `yaml:"root,omitempty"`
	// Turns and slides are where the file's own pose has its joints, Clips
	// what moves them, by name, and Clip the one that plays.
	vehicleStance `yaml:",inline"`
	Clip          string                 `yaml:"clip,omitempty"`
	Clips         map[string]vehicleClip `yaml:"clips,omitempty"`
	// Tacks is for a boat that can go about: which tack she is written on and
	// what goes across on the other. Tack is the one she is on.
	Tacks *vehicleTacks `yaml:"tacks,omitempty"`
	Tack  string        `yaml:"tack,omitempty"`
	// Readings are numbers a clip moves, by name, for a lamp and an ember to
	// follow and a dial to read.
	Readings map[string]vehicleReading `yaml:"readings,omitempty"`
	// The names of the file's own pose and variant, and the others.
	BasePose    string                    `yaml:"base-pose"`
	BaseVariant string                    `yaml:"base-variant"`
	Poses       map[string]vehicleOverlay `yaml:"poses"`
	Variants    map[string]vehicleOverlay `yaml:"variants"`
	// AsAuthored builds every part with straight lines between its
	// sections, for a vehicle whose look was settled that way.
	AsAuthored bool `yaml:"as-authored,omitempty"`
	// Facts are the real car's published sizes, and KnownBy what people know
	// it by. Neither changes what is built: the coach holds it to them.
	Facts   *coach.Facts     `yaml:"facts,omitempty"`
	KnownBy []coach.KnownFor `yaml:"known-by,omitempty"`
	// Outline is the real car's top from the side, traced by the author.
	Outline [][2]float64 `yaml:"outline,omitempty"`
	// Class is the class of vessel it was built to, as j is.
	Class string `yaml:"class,omitempty"`
	// Sailboat makes a whole boat from her numbers. The parts written beside
	// it replace hers of the same name, or are added, and Drop takes hers out.
	Sailboat *vehicleSailboat `yaml:"sailboat,omitempty"`
	Drop     []string         `yaml:"drop,omitempty"`
	// Pictures names a list in hangings/. Its rows for this room are hung here.
	Pictures string `yaml:"pictures,omitempty"`
	// Wings are stiff wing sails, each made into two mounts and two parts.
	Wings []vehicleWing `yaml:"wings,omitempty"`
	// said is what was worked out while it was read, for its table.
	said []string
	// gone are the parts its variant did without, which a pose may drop too.
	gone []string
}

// VehiclePowerUnit identifies a standalone gadget associated with a vehicle profile.
type VehiclePowerUnit struct {
	Kind  string `yaml:"kind" json:"kind"`
	Count int    `yaml:"count" json:"count"`
}

type vehicleSocket struct {
	At      [3]float64 `yaml:"at"`
	TurnDeg [3]float64 `yaml:"turn-deg"`
}

type vehiclePartSpec struct {
	vehicleSocket `yaml:",inline"`
	On            *vehicleOn   `yaml:"on,omitempty"`
	Name          string       `yaml:"name"`
	Shape         string       `yaml:"shape"`
	Finish        string       `yaml:"finish"`
	Mount         string       `yaml:"mount"`
	Stock         string       `yaml:"stock"`
	Mirror        bool         `yaml:"mirror"`
	Repeat        int          `yaml:"repeat"`
	Step          [3]float64   `yaml:"step"`
	Size          [3]float64   `yaml:"size"`
	Sections      [][]float64  `yaml:"sections"`
	Points        [][3]float64 `yaml:"points"`
	// Limb are the stations of a carved limb: x, y, z, and half its size
	// across z and the other way.
	Limb [][5]float64 `yaml:"limb,omitempty"`
	// Slack lets a limb's cloth fall in, as a sleeve's does with no arm in it,
	// and Cloth is a towel or a jersey over a rail.
	Slack *vehicleSlack `yaml:"slack,omitempty"`
	Cloth *vehicleCloth `yaml:"cloth,omitempty"`
	// Outline is a turned part's section, closed: [radius, y] once round it.
	Outline [][2]float64 `yaml:"outline,omitempty"`
	// Around repeats the part round an axis.
	Around           *vehicleAround    `yaml:"around,omitempty"`
	Radius           float64           `yaml:"radius"`
	Count            int               `yaml:"count"`
	Rate             *float64          `yaml:"rate-hz"`
	Panels           *vehiclePanels    `yaml:"panels"`
	FitCover         bool              `yaml:"fit-cover"`
	FitOpening       *[2]int           `yaml:"fit-opening"`
	Start            [3]float64        `yaml:"start"`
	End              [3]float64        `yaml:"end"`
	Up               [3]float64        `yaml:"up"`
	StartRadius      float64           `yaml:"start-radius"`
	EndRadius        float64           `yaml:"end-radius"`
	InnerStartRadius float64           `yaml:"inner-start-radius"`
	InnerEndRadius   float64           `yaml:"inner-end-radius"`
	OpenEnds         bool              `yaml:"open-ends"`
	Knots            []warpKnotSpec    `yaml:"knots"`
	StartProfile     [3]float64        `yaml:"start-profile"`
	EndProfile       [3]float64        `yaml:"end-profile"`
	TwistDeg         float64           `yaml:"twist-deg"`
	StartRake        [3]float64        `yaml:"start-rake"`
	EndRake          [3]float64        `yaml:"end-rake"`
	Coons            *warpCoonsSpec    `yaml:"coons"`
	Combine          []warpCombineSpec `yaml:"combine"`
	Subtract         []warpCutSpec     `yaml:"subtract"`
	Habit            string            `yaml:"habit"`
	Crowding         float64           `yaml:"crowding"`
	Seed             uint64            `yaml:"seed"`
	// Picture is the painting on a canvas, and Glow how brightly it shines.
	Picture string `yaml:"picture,omitempty"`
	// strokes is that painting's own file, where it has been read already.
	strokes []byte
	Glow    float64     `yaml:"glow,omitempty"`
	Colour  *[3]float64 `yaml:"colour"`
	// Gloss is how much of a mirror a wooden part's finish is, nought to one, where
	// it is not the finish's own. A wall wants next to none.
	Gloss *float64 `yaml:"gloss,omitempty"`
	// Grain is the colour rubbed into a varnished part's open grain.
	Grain   *[3]float64       `yaml:"grain,omitempty"`
	Screw   *vehicleScrewSpec `yaml:"screw"`
	Cockpit *vehicleCockpit   `yaml:"cockpit,omitempty"`
	// Canopy is a bubble of glass on a body.
	Canopy *vehicleCanopy `yaml:"canopy,omitempty"`
	// Upholstery is how a cushion is covered.
	Upholstery *vehicleUpholstery `yaml:"upholstery,omitempty"`
	// Ply is how a shell of bent plywood is curved, and the pad in it.
	Ply *vehiclePly `yaml:"ply,omitempty"`
	// Gas is what glows in a gas tube.
	Gas *vehicleGas `yaml:"gas,omitempty"`
	// Leaded is the glass of a leaded lampshade.
	Leaded *vehicleLeaded `yaml:"leaded,omitempty"`
	// LeadedWing is an insect's wing of glass in lead, and Carapace half a
	// domed shell.
	LeadedWing *vehicleLeadedWing `yaml:"leaded-wing,omitempty"`
	Carapace   *vehicleCarapace   `yaml:"carapace,omitempty"`
	// Dial is what a round gauge says.
	Dial *vehicleDial `yaml:"dial,omitempty"`
	// Cut is how a piece of glass is cut, and Ice how ice is heaped.
	Cut *vehicleCut `yaml:"cut,omitempty"`
	Ice *vehicleIce `yaml:"ice,omitempty"`
	// Throw is how a cloth hangs over something.
	Throw *vehicleThrow `yaml:"throw,omitempty"`
	// Ember lights a body from inside.
	Ember *vehicleEmber `yaml:"ember,omitempty"`
	// Pillow is how a pillow is filled, and Rug how a rug is tied.
	Pillow *vehiclePillow `yaml:"pillow,omitempty"`
	Rug    *vehicleRug    `yaml:"rug,omitempty"`
	// Quilt is a patchwork let fall on a bed.
	Quilt *vehicleBedding  `yaml:"quilt,omitempty"`
	Worn  *vehicleWornSpec `yaml:"worn"`
	// Ports are the holes in a plated hull with glass in them.
	Ports []vehiclePort `yaml:"ports,omitempty"`
	// Vessel is a bottle or a jar, and what is in it.
	Vessel *vehicleVessel `yaml:"vessel,omitempty"`
	// turnedBy is how far round what is in a stowed vessel is, in radians.
	turnedBy float64
	// Ware is a tin, a crock, a keg or a lacquer box.
	Ware *larder.Ware `yaml:"ware,omitempty"`
	// Rope is laid rope, along its points or coiled down.
	Rope *larder.Rope `yaml:"rope,omitempty"`
	// Cradle is what a lying vessel rests in, and StayBar the bar before it.
	Cradle  *larder.Cradle  `yaml:"cradle,omitempty"`
	StayBar *larder.StayBar `yaml:"stay-bar,omitempty"`
	// Rows repeat what is repeated, each another way: tins along a shelf, and
	// then the shelf's length of them again on top.
	Rows []vehicleRow `yaml:"rows,omitempty"`
	// Stowed keeps a row of copies from being all alike.
	Stowed *vehicleStowed `yaml:"stowed,omitempty"`
	// Bookcase is a case's shelves and the books on them.
	Bookcase *vehicleBookcase `yaml:"bookcase,omitempty"`
	// Glazed is the part of a plated hull that is glass over the top.
	Glazed *vehicleGlazed `yaml:"glazed,omitempty"`
	// Panes are more lengths of it that are glass, or open.
	Panes []vehicleGlazed `yaml:"panes,omitempty"`
	// Under is the hull's round that a bulkhead is cut to.
	Under *vehicleUnder `yaml:"under,omitempty"`
	// Lining is the inside of a sail, that the part is one side of.
	Lining *vehicleLining `yaml:"lining,omitempty"`
	// House is a deckhouse, and the hull it stands on.
	House *vehicleHouse `yaml:"house,omitempty"`
	// Spiral is a spiral stair, by its numbers.
	Spiral *vehicleSpiral `yaml:"spiral,omitempty"`
	// LetIn is a hull the part goes in through: it is cut off at its round.
	LetIn *vehicleLetIn `yaml:"let-in,omitempty"`
	// DogBed is a dog's bed: its ring, its cushion and its fleece.
	DogBed *vehicleDogBed `yaml:"dog-bed,omitempty"`
	// Arc is how much of a turned part there is, in degrees round its axis
	// from x toward z. Left out, it goes all the way round.
	Arc *[2]float64 `yaml:"arc,omitempty"`
	// OpenTop is where a trellis cage has no top: forward of the first place
	// along it nothing stands more degrees above level than the second.
	OpenTop *[2]float64  `yaml:"open-top,omitempty"`
	Groom   []groom.Coat `yaml:"groom"`
	// Faceted says the flats are wanted: the part is built as authored,
	// and no check asks why it is not round.
	Faceted bool `yaml:"faceted,omitempty"`
	// Crease are the sections, counted from nought, where the loft has a
	// real edge: a chine, a step or a crank.
	Crease []int `yaml:"crease,omitempty"`
	// CrossSection is what a body is round, flat or sharp at, by section.
	CrossSection []vehicleCross `yaml:"cross-section,omitempty"`
	// Ends says how a body is closed, first and last: round or flat.
	Ends []string `yaml:"ends,omitempty"`
	// Rails make a body from the lines that run along it, in place of
	// sections, and Openings are what is cut out of it.
	Rails    []vehicleRail    `yaml:"rails,omitempty"`
	Openings []vehicleOpening `yaml:"openings,omitempty"`
	// Rake leans the after end of a body made of rails, as a transom leans.
	Rake *vehicleRake `yaml:"rake,omitempty"`
	// Trace is a piece of a body's skin inside an outline.
	Trace *vehicleTrace `yaml:"trace,omitempty"`
	// Sail is a sail's corners, and how it is cut and filled.
	Sail *vehicleSail `yaml:"sail,omitempty"`
	// Coats are the paint on a body below a line: a boot top, a bottom.
	Coats []vehicleCoat `yaml:"coats,omitempty"`
	// Laid is a planked deck on a hull.
	Laid *vehicleLaid `yaml:"laid,omitempty"`
	// Wing is one element of a wing sail, which wings at the top makes.
	Wing *vehicleWing `yaml:"wing,omitempty"`
}

type vehiclePart struct {
	spec   vehiclePartSpec
	frame  maths.Subspace
	hand   float64
	finish slot
	stock  Kind
	duct   vehicleDuctLoft
	// patch is a piece of a body, already in place, and its box.
	patch       bentSkin
	patchBounds maths.Box
	// hole is what a cockpit cuts out of a body or a canopy.
	hole *cockpitCut
	// straight builds the part with straight lines between sections.
	straight bool
	// deck is a laid deck, measured from its hull.
	deck *laidPlan
	// moves is what carries the part from where frame has it at nought, or
	// nil for one that stays there.
	moves *vehicleSwing
	// level is the reading its ember follows or its dial reads, or nil.
	level *vehicleLevel
}

type vehicleProfile struct {
	paint, trim maths.Light
	// mounts are where they are at nought, port twins among them, and moves
	// the motion of each that the clip moves.
	mounts map[string]maths.Subspace
	moves  map[string]*vehicleSwing
	// readings are the file's, and levels each through time.
	readings map[string]vehicleReading
	levels   map[string]*vehicleLevel
	// root is the mount the whole vehicle hangs on, or nil. All else here is
	// in its space, as if it never moved.
	root       *vehicleSwing
	clip       *vehicleClip
	parts      []vehiclePart
	bounds     maths.Box
	powerUnits []VehiclePowerUnit
	bays       []vehicleBay
	mounted    bool
	baseTruck  *truck
	model      string
	asAuthored bool
	// skins keeps each body that is traced on, closed, by its name.
	skins map[string]bentSkin
	lamps []vehicleLamp
	// notes are what was worked out for it from a few numbers.
	notes []string
}

var vehicleMaterials = map[string]slot{
	"": showcaseBody, "body": showcaseBody, "lacquer": showcaseLacquer, "trim": showcaseAccent,
	"rubber": showcaseRubber, "metal": showcaseMetal, "dark": showcaseDark, "glass": showcaseGlass,
	"clear-glass": showcaseClearGlass, "coated-glass": showcaseCoatedGlass,
	"window-glass": showcaseWindowGlass, "screen-glass": showcaseScreenGlass,
	"watch-glass": showcaseWatchGlass, "worn-brass": showcaseWornBrass,
	"hide": showcaseHide, "exhaust": showcaseHot,
	"brass": showcaseBrass, "ruby": showcaseRuby,
	"amber": showcaseAmber, "chrome": showcaseChrome, "gunmetal": showcaseGunmetal,
	"plate": showcasePlate, "nickel": showcaseNickel,
	"polished-brass": showcasePolishedBrass, "old-brass": showcaseAgedBrass,
	"varnish": showcaseVarnish, "burr-walnut": showcaseBurr, "sole": showcaseSole, "painted-boards": showcasePainted,
	"leather": showcaseLeather, "paper": showcasePaper, "lamp": showcaseLamp,
	"alcantara": showcaseAlcantara, "copper": showcaseCopper,
	"water": showcaseWater, "live": showcaseLive, "carbon": showcaseCarbon,
}

//go:embed vehicles/*.yaml machines/vehicles/*/*/*/*.yaml
var vehicleProfiles embed.FS

// vehicleFiles is where each vehicle is read from, by its name: the folder its
// kind path names, or the old one that holds those not yet moved. In a folder of
// its own only the file with the folder's name is a vehicle.
var vehicleFiles = sync.OnceValue(func() map[string]string {
	files := map[string]string{}
	for _, look := range []string{"vehicles/*.yaml", "machines/vehicles/*/*/*/*.yaml"} {
		found, err := fs.Glob(vehicleProfiles, look)
		if err != nil {
			panic(err)
		}
		for _, file := range found {
			name := strings.TrimSuffix(path.Base(file), ".yaml")
			folder := path.Base(path.Dir(file))
			if folder != "vehicles" && folder != name {
				continue
			}
			if other, twice := files[name]; twice {
				panic(fmt.Sprintf("manufacture: %s and %s are both %q", other, file, name))
			}
			files[name] = file
		}
	}
	return files
})

// VehicleFile is the file a vehicle is made from, or nothing if it has none.
func VehicleFile(name string) string { return vehicleFiles()[name] }

var vehicleRows = sync.OnceValue(func() map[string]maker {
	rows := make(map[string]maker, len(vehicleFiles()))
	for name := range vehicleFiles() {
		rows[name] = &builtinVehicle{name: name}
	}
	return rows
})

// builtinVehicle is an embedded vehicle file in one pose and variant.
// Left empty, each is the file's own.
type builtinVehicle struct {
	name, pose, variant string
	once                sync.Once
	row                 vehicleProfile
	err                 error
}

// load builds and checks the embedded profile once.
func (row *builtinVehicle) load() (vehicleProfile, error) {
	row.once.Do(func() {
		spec, err := builtinSpec(row.name)
		if err == nil {
			spec, err = spec.posed(row.pose, row.variant)
		}
		if err == nil {
			row.row, err = spec.compile()
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", VehicleFile(row.name), err)
		}
		row.err = err
	})
	return row.row, row.err
}

// vehicleSpecs keeps each embedded file as it was first read.
var vehicleSpecs sync.Map

// builtinSpec reads an embedded vehicle file once, and checks that it
// says the name it is filed under. It builds nothing.
func builtinSpec(name string) (vehicleSpec, error) {
	read, _ := vehicleSpecs.LoadOrStore(name, sync.OnceValues(
		func() (vehicleSpec, error) {
			if _, filed := vehicleRows()[name]; !filed {
				return vehicleSpec{}, fmt.Errorf("manufacture: %q is not "+
					"a vehicle or a boat", name)
			}
			file := VehicleFile(name)
			raw, err := vehicleProfiles.ReadFile(file)
			if err != nil {
				return vehicleSpec{}, err
			}
			spec, err := readVehicleSpec(file, raw)
			if err == nil && spec.Name != name {
				err = fmt.Errorf("%s: profile names %q", file, spec.Name)
			}
			return spec, err
		}))
	return read.(func() (vehicleSpec, error))()
}

// extent returns the embedded vehicle’s checked bounds without building its parts.
func (row *builtinVehicle) extent(from seed) (maths.Box, error) {
	profile, err := row.load()
	if err != nil {
		return maths.Box{}, err
	}
	return profile.extent(from)
}

// made builds the embedded profile at the default detail.
func (row *builtinVehicle) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt loads the embedded profile before building the requested representation.
func (row *builtinVehicle) madeAt(from seed, detail string) (good, error) {
	profile, err := row.load()
	if err != nil {
		return good{}, err
	}
	return profile.madeAt(from, detail)
}

// vehicleVec reads an authored coordinate triple in vehicle space.
func vehicleVec(values [3]float64) maths.Vec {
	return maths.V(values[0], values[1], values[2])
}

// frame applies the socket’s rotations in local order and mirrors them across X for the opposite side.
func (socket vehicleSocket) frame(hand float64) maths.Subspace {
	at := vehicleVec(socket.At)
	at.X *= hand
	x := maths.Rotation(maths.XAxis, socket.TurnDeg[0]*maths.Degree)
	y := maths.Rotation(maths.YAxis, hand*socket.TurnDeg[1]*maths.Degree)
	z := maths.Rotation(maths.ZAxis, hand*socket.TurnDeg[2]*maths.Degree)
	return maths.NewSubspace(at, z.Then(y).Then(x), 1)
}

// vehicleValues rejects NaN and magnitudes outside the allowed range.
func vehicleValues(values []float64, limit float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.Abs(value) > limit {
			return false
		}
	}
	return true
}

// vehicleDims keeps authored dimensions strictly positive and within the vehicle size limit.
func vehicleDims(values ...float64) bool {
	if !vehicleValues(values, 10000) {
		return false
	}
	for _, value := range values {
		if value < .00001 {
			return false
		}
	}
	return true
}

// valid checks a socket’s position and Euler angles before constructing a frame.
func (socket vehicleSocket) valid() bool {
	return vehicleValues(socket.At[:], 10000) && vehicleValues(socket.TurnDeg[:], 360)
}

// vehicleName accepts lowercase names with nonempty slash-separated components.
func vehicleName(name string) bool {
	if name == "" || len(name) > 96 {
		return false
	}
	return strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789-/") == "" &&
		!strings.HasPrefix(name, "/") && !strings.HasSuffix(name, "/") && !strings.Contains(name, "//")
}

// readVehicleSpec decodes one vehicle document, refusing unknown keys.
func readVehicleSpec(file string, raw []byte) (vehicleSpec, error) {
	return readVehicleSpecBeside(file, raw, nil)
}

// readVehicleSpecBeside is readVehicleSpec for a file that may have others with
// it, as its pictures are. beside reads one by its path from the file's folder.
func readVehicleSpecBeside(file string, raw []byte,
	beside func(string) ([]byte, error)) (vehicleSpec, error) {
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	var spec vehicleSpec
	if err := reader.Decode(&spec); err != nil {
		return vehicleSpec{}, fmt.Errorf("%s: %w", file, err)
	}
	if err := reader.Decode(new(any)); err != io.EOF {
		return vehicleSpec{}, fmt.Errorf("%s: expected one vehicle document",
			file)
	}
	spec, err := spec.built()
	if err == nil {
		spec, err = spec.hung(beside)
	}
	if err == nil {
		err = spec.checkTacks()
	}
	if err != nil {
		return vehicleSpec{}, fmt.Errorf("%s: %w", file, err)
	}
	return spec, nil
}

// ReadVehicleProfile validates one YAML profile for ordinary scene staging:
// the file's own pose and variant, which it gives, and every other.
func ReadVehicleProfile(file string, raw []byte) (Kind, error) {
	return ReadVehicleProfileBeside(file, raw, nil)
}

// ReadVehicleProfileBeside is ReadVehicleProfile for a file that came with
// others: beside reads one by its path from the file's own folder, and says
// fs.ErrNotExist of one that is not there, which is then looked for here.
func ReadVehicleProfileBeside(file string, raw []byte,
	beside func(string) ([]byte, error)) (Kind, error) {
	spec, err := readVehicleSpecBeside(file, raw, beside)
	if err != nil {
		return Kind{}, err
	}
	if err := spec.checkChoices(); err != nil {
		return Kind{}, fmt.Errorf("%s: %w", file, err)
	}
	own, err := spec.posed("", "")
	if err != nil {
		return Kind{}, fmt.Errorf("%s: %w", file, err)
	}
	profile, err := own.compile()
	if err != nil {
		return Kind{}, fmt.Errorf("%s: %w", file, err)
	}
	return Kind{name: spec.Name, how: profile}, nil
}

// compile validates the authored profile and assembles its placement and bounds data.
func (spec vehicleSpec) compile() (vehicleProfile, error) {
	if spec.Version != 1 || !vehicleName(spec.Name) || strings.Contains(spec.Name, "/") ||
		(len(spec.Parts) == 0 && spec.BaseTruck == "") || len(spec.Parts) > 512 || len(spec.Mounts) > 512 {
		return vehicleProfile{}, fmt.Errorf("vehicle requires version 1, a name and 1–512 parts")
	}
	for _, colour := range [][3]float64{spec.Paint, spec.Trim} {
		for _, channel := range colour {
			if !(channel >= 0 && channel <= 1) {
				return vehicleProfile{}, fmt.Errorf("paint and trim require linear RGB channels between 0 and 1")
			}
		}
	}
	if len(spec.PowerUnits) > 16 {
		return vehicleProfile{}, fmt.Errorf("vehicle declares more than 16 power units")
	}
	powerKinds := make(map[string]bool, len(spec.PowerUnits))
	for _, unit := range spec.PowerUnits {
		_, known := propulsionBook()[unit.Kind]
		if !known || powerKinds[unit.Kind] || unit.Count <= 0 || unit.Count > 64 {
			return vehicleProfile{}, fmt.Errorf("invalid or repeated power-unit gadget %q", unit.Kind)
		}
		powerKinds[unit.Kind] = true
	}
	row := vehicleProfile{
		powerUnits: slices.Clone(spec.PowerUnits),
		model:      spec.Name,
		asAuthored: spec.AsAuthored,
		paint:      maths.RGB(spec.Paint[0], spec.Paint[1], spec.Paint[2]),
		trim:       maths.RGB(spec.Trim[0], spec.Trim[1], spec.Trim[2]),
		mounts:     make(map[string]maths.Subspace, len(spec.Mounts)),
		skins:      make(map[string]bentSkin),
		lamps:      slices.Clone(spec.Lamps),
		notes:      spec.said,
	}
	for _, lamp := range spec.Lamps {
		if _, err := lamp.light(); err != nil {
			return vehicleProfile{}, err
		}
	}
	if spec.BaseTruck != "" {
		base, known := truckRows()[spec.BaseTruck].(truck)
		if !known {
			return vehicleProfile{}, fmt.Errorf("unknown truck chassis %q", spec.BaseTruck)
		}
		rig, err := base.rigged()
		if err != nil {
			return vehicleProfile{}, err
		}
		row.baseTruck = &base
		row.bounds = rig.bounds()
	}
	if err := row.hang(spec); err != nil {
		return vehicleProfile{}, err
	}
	seen := make(map[string]bool, len(spec.Parts))
	for _, part := range spec.Parts {
		if !vehicleName(part.Name) || seen[part.Name] {
			return vehicleProfile{}, fmt.Errorf("invalid or duplicate part %q", part.Name)
		}
		seen[part.Name] = true
		if err := row.add(part); err != nil {
			return vehicleProfile{}, fmt.Errorf("part %q: %w", part.Name, err)
		}
		if len(row.parts) > 2048 {
			return vehicleProfile{}, fmt.Errorf("vehicle expands to more than 2048 parts")
		}
	}
	if len(spec.Bays) > 24 {
		return vehicleProfile{}, fmt.Errorf("vehicle declares more than 24 installation bays")
	}
	remaining := make(map[string]int, len(spec.PowerUnits))
	for _, unit := range spec.PowerUnits {
		remaining[unit.Kind] = unit.Count
	}
	for _, bay := range spec.Bays {
		if remaining[bay.Guest] == 0 {
			return vehicleProfile{}, fmt.Errorf("bay %q exceeds catalogue count for %q", bay.Name, bay.Guest)
		}
		remaining[bay.Guest]--
		if err := row.addBay(bay); err != nil {
			return vehicleProfile{}, fmt.Errorf("bay %q: %w", bay.Name, err)
		}
	}
	return row, nil
}

// add checks a part, resolves its mount and records every requested placement.
func (row *vehicleProfile) add(spec vehiclePartSpec) error {
	switch spec.Shape {
	case "cockpit":
		return row.addCockpit(spec)
	case "canopy":
		return row.addCanopy(spec)
	case "trace":
		return row.addTrace(spec)
	case "laid-deck":
		return row.addLaid(spec)
	}
	if spec.Shape == "flintlock" {
		return row.addFlintlock(spec)
	}
	if spec.Shape == "panelling" {
		return row.addPanelling(spec)
	}
	finish, known := vehicleMaterials[spec.Finish]
	if !known || !spec.vehicleSocket.valid() || !vehicleValues(spec.Step[:], 10000) ||
		spec.Repeat < 0 || spec.Repeat > 128 || (spec.Rate != nil && !vehicleValues([]float64{*spec.Rate}, 1000)) {
		return fmt.Errorf("invalid finish, placement, repeat count or rate")
	}
	if spec.Panels != nil && ((spec.Shape != "body" && spec.Shape != "foil") || !spec.Panels.valid(len(spec.Sections))) {
		return fmt.Errorf("panels require a valid layout on a body or foil")
	}
	if opening := spec.FitOpening; opening != nil &&
		(spec.Shape != "body" || spec.Panels == nil || spec.FitCover || spec.Panels.Around%2 != 0 ||
			opening[0] < 0 || opening[1] <= opening[0] || opening[1] >= len(spec.Sections)) {
		return fmt.Errorf("fit opening requires an even body panel layout and a valid pair of station indices")
	}
	if _, twinned := row.mounts[portSide+spec.Mount]; spec.Mirror &&
		spec.Mount != "" && !twinned {
		return fmt.Errorf("mirror does not go with mount: take out mount " +
			"and give the part its own at, or give the mount mirror: true")
	}
	if err := errors.Join(spec.checkWarpKeys(), spec.checkRows()); err != nil {
		return err
	}
	if err := spec.LetIn.check(); err != nil {
		return err
	}
	if len(spec.Rails) > 0 {
		if err := spec.checkRails(); err != nil {
			return err
		}
		spec.Sections = railSections(spec.Rails)
	}
	if err := errors.Join(spec.checkOpenings(), spec.checkRake()); err != nil {
		return err
	}
	if err := spec.checkCoats(); err != nil {
		return err
	}
	if _, found := row.mounts[spec.Mount]; spec.Mount != "" && !found {
		return fmt.Errorf("unknown mount %q", spec.Mount)
	}
	item := vehiclePart{spec: spec, finish: finish,
		straight: spec.Faceted || row.asAuthored}
	if err := spec.checkOn(); err != nil {
		return err
	}
	if err := item.read(row); err != nil {
		return err
	}
	bounds, err := item.localBounds()
	if err != nil {
		return err
	}
	if spec.On != nil {
		return row.addOn(item)
	}
	if err := spec.checkCrease(); err != nil {
		return err
	}
	if err := spec.checkEmber(); err != nil {
		return err
	}
	if err := spec.checkSection(item.straight); err != nil {
		return err
	}
	if err := errors.Join(spec.checkWorn(), spec.checkStowed()); err != nil {
		return err
	}
	if room := spec.grownRoom(); room > 0 {
		out := maths.V(room, room, room)
		bounds = maths.NewBox(bounds.Min.Sub(out), bounds.Max.Add(out))
	}
	hands := []float64{1}
	if spec.Mirror {
		hands = append(hands, -1)
	}
	turns, err := spec.Around.turns()
	if err != nil {
		return err
	}
	for _, hand := range hands {
		for index := range spec.copies() * len(turns) {
			turn := turns[index%len(turns)]
			index := index / len(turns)
			item.hand = hand
			socket := spec.vehicleSocket
			for axis, off := range spec.strides(index) {
				socket.At[axis] += off
			}
			if spec.Shape == "cushion" {
				// no two cushions in a row have been sat on alike
				item.spec.Seed = spec.Seed + uint64(index)*1009
			}
			at := socket.frame(hand)
			if spec.Stowed != nil {
				if slices.Contains(spec.Stowed.Gone, index) {
					continue
				}
				item.spec, at = spec.Stowed.put(spec, at, index)
			}
			placed := row.mount(&item, at, turn, bounds)
			if len(row.parts) == 0 && row.baseTruck == nil {
				row.bounds = placed
			} else {
				row.bounds = enclosing(row.bounds, placed)
			}
			row.parts = append(row.parts, item)
		}
	}
	return nil
}

// mount places one copy of a part on the mount it hangs on, or on the
// vehicle, and gives the box that holds it through all the mount does.
func (row *vehicleProfile) mount(item *vehiclePart, at, turn maths.Subspace,
	bounds maths.Box) maths.Box {
	name, parent := item.spec.Mount, maths.Local()
	if name != "" {
		if item.hand < 0 {
			// on the port twin everything is in the mirror, the ring it is
			// repeated round too
			name, turn = portSide+name, mirroredFrame(turn)
		}
		parent = row.mounts[name]
	}
	local := at.Within(turn)
	item.frame, item.moves = local.Within(parent), row.moves[name]
	if item.moves != nil {
		return item.moves.swept(transformed(item.handed(bounds), local))
	}
	return transformed(item.handed(bounds), item.frame)
}

// checkCrease refuses a crease on a part with no sections to have one,
// or at an end, where there is an edge already.
func (spec vehiclePartSpec) checkCrease() error {
	if len(spec.Crease) == 0 {
		return nil
	}
	lofts := []string{"body", "foil", "tub", "duct-loft"}
	for _, at := range spec.Crease {
		if !slices.Contains(lofts, spec.Shape) || at < 1 ||
			at > len(spec.Sections)-2 {
			return fmt.Errorf("crease names the inner sections of a body, "+
				"foil, tub or duct-loft, counted from nought: %d", at)
		}
	}
	return nil
}

// handed is a part's own box, turned over for the shapes that are drawn
// mirrored on the port hand.
func (item vehiclePart) handed(bounds maths.Box) maths.Box {
	shape := item.spec.Shape
	if item.hand < 0 && (shape == "foil" || shape == "beam" ||
		shape == "duct-loft" || shape == "limb" ||
		shape == "leaded-wing" || shape == "carapace" ||
		(isWarpShape(shape) && shape != "warp-wheel")) {
		bounds.Min.X, bounds.Max.X = -bounds.Max.X, -bounds.Min.X
	}
	return bounds
}

// vehicleCentred builds a box from positive half extents about the origin.
func vehicleCentred(x, y, z float64) maths.Box {
	hi := maths.V(x, y, z)
	return maths.NewBox(hi.Neg(), hi)
}

// localBounds checks the part’s geometry and computes its bounds before placement.
func (item *vehiclePart) localBounds() (maths.Box, error) {
	spec := item.spec
	x, y, z := spec.Size[0], spec.Size[1], spec.Size[2]
	switch spec.Shape {
	case "body", "foil", "tub":
		if spec.lifting() {
			return item.liftingBounds()
		}
		if len(spec.Rails) > 0 {
			return railBounds(spec.skin()), nil
		}
		if spec.Shape == "body" && spec.Count != 0 && (spec.Count < 8 || spec.Count > 256 || spec.Count%4 != 0) {
			return maths.Box{}, fmt.Errorf("body facet count must be a multiple of four from 8 to 256")
		}
		return spec.sectionBounds()
	case "plated-hull":
		loft := spec
		loft.Shape = "body"
		bounds, err := loft.sectionBounds()
		if err == nil {
			err = errors.Join(spec.checkPorts(), spec.checkGlazed())
		}
		for _, pane := range spec.glass() {
			if !pane.Open {
				// The sill wraps the pane and extends past the end hoop.
				rim := maths.V(glazedSill, glazedSill, glazedSill)
				bounds.Min = bounds.Min.Sub(rim)
				bounds.Max = bounds.Max.Add(rim)
				break
			}
		}
		if spec.Worn != nil && spec.Worn.Scar != nil {
			// the lips of the scar and its staples stand proud
			bounds.Min = bounds.Min.Sub(maths.V(.4, .4, .4))
			bounds.Max = bounds.Max.Add(maths.V(.4, .4, .4))
		}
		return bounds, err
	case "patch":
		if !vehicleDims(x, y, z) || !vehicleValues([]float64{spec.Radius}, 10000) || spec.Radius < 0 {
			return maths.Box{}, fmt.Errorf("patch requires size [width round the body, how proud, length along it]")
		}
		return vehicleCentred(x/2, y, z/2), nil
	case "limb":
		return spec.checkLimb()
	case "turned":
		return spec.checkTurned()
	case "stud":
		if vehicleDims(spec.Radius) {
			return maths.NewBox(maths.V(-spec.Radius, -spec.Radius, 0),
				maths.V(spec.Radius, spec.Radius, studSquash*spec.Radius)), nil
		}
	case "harbor-seal-pelt":
		return maths.NewBox(maths.V(-.72, 0, -.82), maths.V(.62, .06, .82)), nil
	case "sail":
		return spec.checkSail()
	case "wing":
		return spec.checkWing()
	case "bent-ply":
		return spec.checkPly()
	case "bookcase":
		return spec.checkBookcase()
	case "vessel":
		return spec.checkVessel()
	case "ware", "rope", "cradle", "stay-bar":
		return spec.checkStowage()
	case "gas-tube":
		return spec.checkGasTube()
	case "bulkhead":
		return spec.checkBulkhead()
	case "sail-lining":
		return spec.checkLining()
	case "deckhouse":
		return spec.checkHouse()
	case "spiral-stair":
		return spec.checkSpiral()
	case "dog-bed":
		return spec.checkDogBed()
	case "soil":
		return spec.checkSoil()
	case "canvas":
		return spec.checkCanvas()
	case "quilt":
		return spec.checkQuilt()
	case "pillow":
		return spec.checkPillow()
	case "rug":
		return spec.checkRug()
	case "hung-cloth":
		return spec.checkCloth()
	case "leaded-shade":
		return spec.checkLeaded()
	case "dial":
		return spec.checkDial()
	case "cut-glass":
		return spec.checkCut()
	case "throw":
		return spec.checkThrow()
	case "ice":
		return spec.checkIce()
	case "leaded-wing":
		return spec.checkLeadedWing()
	case "carapace":
		return spec.checkCarapace()
	case "ore":
		if vehicleDims(x, y, z) {
			return vehicleCentred(.6*x, .6*y, .6*z), nil
		}
	case "cushion":
		made := spec.cushion()
		if err := made.check(); err != nil {
			return maths.Box{}, err
		}
		// the piping and the puckers stand a little proud
		proud := made.cover.Welt + 2*puckerDeep
		return maths.NewBox(maths.V(-x/2-proud, -y/2-proud, 0),
			maths.V(x/2+proud, y/2+proud+made.cover.Camel, z+proud)), nil
	case "raised-panel":
		if vehicleDims(x, y, z) && min(x, y) > 2*panelBevel+.01 {
			return maths.NewBox(maths.V(-x/2, -y/2, 0), maths.V(x/2, y/2, z)), nil
		}
	case "box":
		if vehicleDims(x, y, z) {
			return vehicleCentred(x/2, y/2, z/2), nil
		}
	case "beam":
		if vehicleDims(spec.Radius) && len(spec.Points) >= 2 && len(spec.Points) <= 32 {
			bounds := vehicleCentred(spec.Radius, spec.Radius, spec.Radius)
			var last maths.Vec
			var total maths.Box
			for i, point := range spec.Points {
				at := vehicleVec(point)
				if !vehicleValues(point[:], 10000) || (i > 0 && at.Near(last, .00001)) {
					return maths.Box{}, fmt.Errorf("invalid beam point %d", i+1)
				}
				placed := transformed(bounds, engineFrameAt(at))
				if i == 0 {
					total = placed
				} else {
					total = enclosing(total, placed)
				}
				last = at
			}
			return total, nil
		}
	case "wheel":
		if vehicleDims(x, y) && spec.Count >= 1 && spec.Count <= 48 {
			return vehicleCentred(.55*y, x*math.Sqrt2, x*math.Sqrt2), nil
		}
	case "duct":
		if vehicleDims(x, y, z) && y < x && spec.Count >= 0 && spec.Count <= 48 {
			return vehicleCentred(x*math.Sqrt2, x*math.Sqrt2, z/2), nil
		}
	case "rotor":
		if vehicleDims(x, y, z) && y < x && z < y && spec.Count >= 2 && spec.Count <= 48 {
			diagonal := math.Hypot(x, y/2) * math.Sqrt2
			return vehicleCentred(diagonal, diagonal, z*2), nil
		}
	case "screw":
		return screwBounds(spec)
	case "duct-loft":
		loft, bounds, err := readVehicleDuct(spec.Sections)
		item.duct = loft
		return bounds, err
	case "warp-tube", "warp-sweep", "warp-profile", "warp-coons":
		solid, err := buildWarpSolid(spec, 1)
		if err != nil {
			return maths.Box{}, err
		}
		return solid.Bounds(), nil
	case "warp-wheel":
		if vehicleDims(x, y) && z >= 0 && z < y*0.45 && spec.Count >= 1 && spec.Count <= 48 {
			return vehicleCentred(.52*y, x*math.Sqrt2, x*math.Sqrt2), nil
		}
	case "porcupine-array":
		spec, err := checkPorcupineArray(spec)
		if err != nil {
			return maths.Box{}, err
		}
		h := spec.Side * math.Sqrt(3) / 2.0
		return vehicleCentred(float64(spec.Cols+1)*spec.Side*0.26, float64(spec.Rows)*h*0.52, 0.08), nil
	case "porcupine-cell-exploded":
		if _, err := checkPorcupineCell(spec); err != nil {
			return maths.Box{}, err
		}
		// The studio cove (floor 1.9 by 1.4, wall 1.9 by 1.2 standing at
		// z -0.28) is the widest and tallest part; the box holds it.
		return maths.NewBox(maths.V(-0.96, -0.078, -0.71), maths.V(0.96, 1.73, 0.71)), nil
	case "porcupine-cell":
		if _, err := checkPorcupineCell(spec); err != nil {
			return maths.Box{}, err
		}
		return vehicleCentred(0.16, 0.16, 0.12), nil
	case "porcupine-shell":
		if _, err := checkPorcupine(spec); err != nil {
			return maths.Box{}, err
		}
		return vehicleCentred(y+0.3, y+0.3, x/2+y+0.3), nil
	case "porcupine-quills":
		if _, err := checkPorcupine(spec); err != nil {
			return maths.Box{}, err
		}
		return vehicleCentred(y+1, y+1, x/2+y+1), nil
	case "trellis-cage":
		if _, err := checkTrellis(spec); err != nil {
			return maths.Box{}, err
		}
		// The Canadarm claws reach x 21.47, so the beam is 22 either side.
		return maths.NewBox(maths.V(-22, -8, -62), maths.V(22, 12, 36)), nil
	case "gauge-wall":
		if _, err := checkGaugeWall(spec); err != nil {
			return maths.Box{}, err
		}
		return vehicleCentred(x/2, y/2, z), nil
	case "stock":
		if _, ok := vehicleRows()[spec.Stock]; ok {
			return maths.Box{}, fmt.Errorf("stock needs an installed component kind")
		}
		row, err := KindNamed(spec.Stock)
		if err != nil {
			return maths.Box{}, fmt.Errorf("unknown stock component %q", spec.Stock)
		}
		item.stock = row
		return ExtentOf(row, spec.sown())
	}
	return maths.Box{}, fmt.Errorf("invalid %q geometry", spec.Shape)
}

// sown is the seed a stock part is made from: its own, or the first where the
// file says none. Two lemon trees of two seeds are two trees.
func (spec vehiclePartSpec) sown() seed {
	return Sow(max(1, spec.Seed))
}

// sectionBounds bounds one loft by its strictly ordered authored sections.
func (spec vehiclePartSpec) sectionBounds() (maths.Box, error) {
	if len(spec.Sections) < 2 || len(spec.Sections) > 48 {
		return maths.Box{}, fmt.Errorf("loft requires 2–48 sections")
	}
	var total maths.Box
	last := math.Inf(-1)
	for _, s := range spec.Sections {
		var box maths.Box
		switch {
		case spec.Shape == "body" && len(s) == 4 && vehicleValues(s, 10000) && s[0] > last && vehicleDims(s[1], s[3]-s[2]):
			box = maths.NewBox(maths.V(-s[1], s[2], s[0]), maths.V(s[1], s[3], s[0]))
		case spec.Shape == "tub" && len(s) == 6 && vehicleValues(s, 10000) && s[0] > last &&
			vehicleDims(s[4], s[1]-s[4], s[5]-s[2], s[3]-s[5]):
			box = maths.NewBox(maths.V(-s[1], s[2], s[0]), maths.V(s[1], s[3], s[0]))
		case spec.Shape == "foil" && len(s) == 5 && vehicleValues(s, 10000) && s[0] > last && vehicleDims(s[3], s[4]):
			box = maths.NewBox(maths.V(s[0], s[1]-s[4]/2, s[2]), maths.V(s[0], s[1]+s[4]/2, s[2]+s[3]))
		default:
			return maths.Box{}, fmt.Errorf("invalid or unordered %s sections", spec.Shape)
		}
		if math.IsInf(last, -1) {
			total = box
		} else {
			total = enclosing(total, box)
		}
		last = s[0]
	}
	return total, nil
}

// extent bounds the vehicle through all that its root and its clip do.
func (row vehicleProfile) extent(seed) (maths.Box, error) {
	if row.root != nil {
		return row.root.swept(row.upright()), nil
	}
	return row.upright(), nil
}

// upright bounds the vehicle in its root's own space, and includes bay loads
// when requested.
func (row vehicleProfile) upright() maths.Box {
	bound := row.bounds
	if row.mounted {
		for _, bay := range row.bays {
			bound = enclosing(bound, bay.bound())
		}
	}
	return bound
}

// made builds the authored profile at the default detail.
func (row vehicleProfile) made(from seed) (good, error) { return row.madeAt(from, "quick") }

// madeAt makes the vehicle, and leans it whole as its root does.
func (row vehicleProfile) madeAt(from seed, detail string) (good, error) {
	made, err := row.assembled(from, detail)
	if err != nil || row.root == nil {
		return made, err
	}
	return row.leant(made)
}

// assembled puts together the vehicle’s geometry, finishes and optional bay
// loads, in its root's own space.
func (row vehicleProfile) assembled(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	finishes := vehicleFinishes(row.paint, row.trim)
	fine := cut{around: max(24, int(spacecraftValue("sides-"+detail)))}
	bound := row.upright()
	result := good{extent: &bound, dressed: finishes}
	kept := newLarderStore()
	bindings := newBookBindings()        // one bindery for all its bookcases
	first := make([]int, len(row.parts)) // each part's first piece in native
	for index, item := range row.parts {
		first[index] = len(result.native)
		if row.mounted && item.spec.FitCover {
			continue
		}
		if row.mounted && item.spec.FitOpening != nil {
			panels := *item.spec.Panels
			panels.openStations = *item.spec.FitOpening
			item.spec.Panels = &panels
		}
		parts := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{
			fine: fine, object: good{dressed: finishes},
		}}, seed: uint64(from.number), kept: kept, bindings: bindings}
		if item.spec.Shape == "stock" {
			installed, err := MakeWithComplexity(item.stock, item.spec.sown(), detail)
			if err != nil {
				return good{}, err
			}
			native, err := installed.things(item.frame)
			if err != nil {
				return good{}, err
			}
			result.native = append(result.native, native...)
			continue
		}
		item.draw(parts)
		if parts.trouble != nil {
			return good{}, fmt.Errorf("part %q: %w", item.spec.Name, parts.trouble)
		}
		if item.spec.Worn != nil || len(item.spec.Groom) > 0 ||
			item.glazed() || item.timbered() || item.spec.Shape == "cushion" ||
			item.spec.Shape == "ore" || item.spec.Shape == "plated-hull" ||
			item.spec.Shape == "trace" || item.spec.Shape == "wing" ||
			item.finish == showcaseCarbon || item.spec.Ember != nil {
			// a trace is a mesh of its own, so that two may share an edge
			pieces, err := item.apart(parts, finishes)
			if err == nil && item.spec.Ember != nil {
				item.kindled(pieces, index)
			} else if err == nil && item.spec.Shape == "ore" {
				item.mined(pieces, index)
			} else if err == nil && item.spec.Shape == "cushion" {
				item.covered(pieces, index)
			} else if err == nil && item.timbered() {
				item.grained(pieces, index)
			} else if err == nil {
				item.woven(pieces, index)
			}
			if err == nil {
				pieces, err = item.aged(pieces, index)
			}
			if err != nil {
				return good{}, fmt.Errorf("part %q: %w", item.spec.Name, err)
			}
			result.native = append(result.native, pieces...)
			continue
		}
		if item.spec.Colour != nil {
			// Emit this part's solids directly into result.native with a local
			// material copy and a distinct Name so renderers that deduplicate
			// materials by name do not overwrite the base finish slot.
			c := *item.spec.Colour
			mat := *finishes[item.finish]
			mat.Name = fmt.Sprintf("%s #%02x%02x%02x", mat.Name,
				int(math.Round(min(max(c[0], 0), 1)*255)),
				int(math.Round(min(max(c[1], 0), 1)*255)),
				int(math.Round(min(max(c[2], 0), 1)*255)))
			mat.Colour = maths.RGB(c[0], c[1], c[2])
			if mat.Glow != (maths.Light{}) {
				// a lit thing shines in the colour it is given
				bright := max(mat.Glow.R, mat.Glow.G, mat.Glow.B)
				mat.Glow = mat.Colour.Scale(bright)
			}
			for _, piece := range parts.object.parts {
				mesh, err := piece.ownMesh()
				if err != nil {
					return good{}, fmt.Errorf("part %q: %w", item.spec.Name, err)
				}
				m := finishes[piece.of]
				if piece.of == item.finish {
					m = &mat
				}
				result.native = append(result.native, thing.Thing{
					Shape:    mesh,
					Material: m,
					Motion:   thing.Still(piece.space.Within(item.frame)),
				})
			}
			for _, piece := range parts.object.native {
				piece.Material = &mat
				piece.Motion = thing.PlaceMotion(piece.Motion, item.frame)
				result.native = append(result.native, piece)
			}
			continue
		}
		if item.moves != nil {
			// what moves is never fused with what does not
			pieces, err := parts.object.things(item.frame)
			if err != nil {
				return good{}, fmt.Errorf("part %q: %w", item.spec.Name, err)
			}
			result.native = append(result.native, pieces...)
			continue
		}
		for _, piece := range parts.object.parts {
			piece.space = piece.space.Within(item.frame)
			result.parts = append(result.parts, piece)
		}
		for _, piece := range parts.object.native {
			piece.Motion = thing.PlaceMotion(piece.Motion, item.frame)
			result.native = append(result.native, piece)
		}
	}
	row.carry(result.native, first)
	if row.mounted {
		for _, bay := range row.bays {
			hardware := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{fine: fine, object: good{dressed: finishes}}}}
			bay.draw(hardware)
			for _, piece := range hardware.object.parts {
				piece.space = piece.space.Within(bay.frame)
				result.parts = append(result.parts, piece)
			}
			made, err := bay.model.madeAt(from, detail)
			if err != nil {
				return good{}, err
			}
			pieces, err := made.things(bay.guest)
			if err != nil {
				return good{}, err
			}
			result.native = append(result.native, pieces...)
		}
	}
	if row.baseTruck != nil {
		base, err := row.baseTruck.detailed(from, row.model, row.mounted)
		if err != nil {
			return good{}, err
		}
		if len(result.native) == 0 && len(result.parts) == 0 {
			return base, nil
		}
		return gather(base, result)
	}
	return row.lampsLit(result)
}

// VehicleNamed resolves a built-in YAML vehicle.
func VehicleNamed(name string) (Kind, error) {
	how, found := vehicleRows()[name]
	if !found {
		return Kind{}, fmt.Errorf("unknown vehicle %q", name)
	}
	return kind{name: name, how: how}, nil
}

// vehicleProfileOf retrieves the checked profile from a built-in or explicitly loaded vehicle.
func vehicleProfileOf(row Kind) (vehicleProfile, error) {
	switch built := row.how.(type) {
	case vehicleProfile:
		return built, nil
	case *builtinVehicle:
		return built.load()
	default:
		return vehicleProfile{}, nil
	}
}

// VehiclePowerUnits returns the catalogue associations for a vehicle recipe.
func VehiclePowerUnits(row Kind) ([]VehiclePowerUnit, error) {
	profile, err := vehicleProfileOf(row)
	return slices.Clone(profile.powerUnits), err
}

// VehicleMount returns a named installation frame in the vehicle's space.
func VehicleMount(row Kind, name string) (maths.Subspace, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return maths.Subspace{}, err
	}
	if frame, ok := profile.mounts[name]; ok {
		if profile.root != nil {
			frame = frame.Within(profile.root.frame(0))
		}
		return frame, nil
	}
	return maths.Subspace{}, fmt.Errorf("vehicle %q has no mount %q", row.name, name)
}
