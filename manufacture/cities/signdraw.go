package cities

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/typography"
)

// signCulture is the culture the words, colours and sizes of signs are
// drawn from.
const signCulture = "sign"

// clumpsLevel is the detail of a building seen from far, a little nearer
// than its hull, which, like the hull, draws a sign as a glowing panel
// and not as letters.
const clumpsLevel Detail = "clumps"

// SignLevel is the detail a sign is drawn at, given where it hangs, in the
// frame of the building that offers the place, and how big it is across.
// It is how a sign is made to follow the camera: far signs stay a glowing
// panel and the letters unfurl as the camera comes near.
type SignLevel func(at maths.Vec, size float64) Detail

// ConstantLevel is a SignLevel that gives one detail wherever a sign hangs.
func ConstantLevel(level Detail) SignLevel {
	return func(maths.Vec, float64) Detail { return level }
}

// signer draws the signs of one building: the culture's draws for a seed,
// the words already said, so that no two signs of a building say the same,
// the make of each sign it has drawn, and the fonts it has loaded.
type signer struct {
	drawing *drawer
	levelOf SignLevel
	used    []string
	made    []string
	faces   map[string]*typography.Font
}

// newSigner is a signer of a seed, which draws each sign's detail by a
// level.
func newSigner(seed Seed, levelOf SignLevel) (*signer, error) {
	if levelOf == nil {
		return nil, fmt.Errorf("cities: signs are drawn at a detail, and " +
			"none was given")
	}
	drawing, err := newDrawer(signCulture, seed)
	if err != nil {
		return nil, err
	}
	return &signer{drawing: drawing, levelOf: levelOf,
		faces: map[string]*typography.Font{}}, nil
}

// Signs are the signs a building carries, as parts in the building's
// frame: on each place it offers, a sign of that kind by the chance the
// culture gives, drawn by the seed. The words of no two signs of a
// building are the same.
func Signs(from Mounting, seed Seed, levelOf SignLevel) ([]Placed, error) {
	mounts, err := from.SignMounts()
	if err != nil {
		return nil, err
	}
	signing, err := newSigner(seed, levelOf)
	if err != nil {
		return nil, err
	}
	var parts []Placed
	for index, mount := range mounts {
		share := "sign-" + string(mount.Kind) + "-share"
		if signing.drawing.chance(share, Place{Opening: index}) {
			parts = append(parts, signing.hang(mount, index)...)
		}
	}
	return parts, signing.drawing.trouble
}

// FreeSign is a sign of a kind on its own, standing at the origin of its
// design with its foot on the ground, in the room the culture gives a sign
// that hangs on nothing. A blade sign hangs from a bracket at the origin,
// and an awning from the wall at the origin, over the ground. The design's
// name says the kind and how the sign is made. It refuses a kind that is
// not a way a sign hangs.
func FreeSign(kind MountKind, seed Seed, level Detail) (Design, error) {
	signing, err := newSigner(seed, ConstantLevel(level))
	if err != nil {
		return Design{}, err
	}
	drawing := signing.drawing
	mount := SignMount{Kind: kind, Out: maths.ZAxis, Along: maths.XAxis,
		Wide: drawing.fixed("sign-free-wide"),
		High: drawing.fixed("sign-free-high")}
	switch kind {
	case MountRoof:
		mount.Reach = drawing.fixed("sign-roof-set-back")
	case MountScreen:
		mount.Reach = drawing.fixed("sign-screen-reach")
	case MountBlade:
		mount.Reach = drawing.fixed("sign-blade-reach")
		mount.Point = maths.V(0, mount.High, 0)
	case MountAwning:
		mount.Reach = drawing.fixed("sign-awning-reach-most")
		mount.High = drawing.fixed("sign-awning-high")
	default:
		return Design{}, fmt.Errorf("cities: no sign hangs as a %q, only "+
			"as %q, %q, %q or %q", kind, MountRoof, MountScreen, MountBlade,
			MountAwning)
	}
	parts := signing.hang(mount, 0)
	if drawing.trouble != nil {
		return Design{}, drawing.trouble
	}
	return Design{Name: "sign " + string(kind) + " " + signing.made[0],
		Elements: parts}, nil
}

// face is the font of a name, loaded once.
func (signing *signer) face(name string) *typography.Font {
	if face, loaded := signing.faces[name]; loaded {
		return face
	}
	face, err := typography.Named(name, "")
	signing.drawing.fail(err)
	signing.faces[name] = face
	return face
}

// hang is the sign for one place, the index of the place in the building's
// offer being what the draws are for, as parts in the building's frame.
func (signing *signer) hang(mount SignMount, index int) []Placed {
	job := signing.job(mount, index)
	if signing.drawing.trouble != nil {
		return nil
	}
	signing.made = append(signing.made, job.look)
	var parts []Placed
	switch mount.Kind {
	case MountRoof:
		parts = job.roof(mount)
	case MountScreen:
		parts = job.screen(mount)
	case MountAwning:
		parts = job.awning(mount)
	default:
		parts = job.blade(mount)
	}
	return within(parts, mount.space())
}

// signJob is everything needed to draw one sign: the draws it has made
// for its make, trade, colour, font and metal, the wear it shows, and the
// detail it is drawn at. The paint is the board of a painted sign, and the
// lettering what its letters are flat in, when they are.
type signJob struct {
	signing   *signer
	drawing   *drawer
	at        Place
	level     Detail
	used      *[]string
	look      string
	trade     option
	neon      option
	face      *typography.Font
	steel     *thing.Material
	frame     *thing.Material
	paint     *thing.Material
	lettering *thing.Material
	spot      wornSpot
	cap       float64
}

// job is the job of a sign at a place of the building's offer, with its
// make, trade, colour, font and metal drawn for it, and its wear.
func (signing *signer) job(mount SignMount, index int) signJob {
	drawing := signing.drawing
	at := Place{Opening: index}
	kind := "sign-make-" + string(mount.Kind)
	look := drawing.pick(kind, drawing.options(kind), at).Name
	font := "sign-" + look + "-font"
	return signJob{signing: signing, drawing: drawing, at: at,
		level: signing.levelOf(mount.Point, math.Max(mount.Wide, mount.High)),
		used:  &signing.used, look: look,
		trade: drawing.pick("sign-trade", drawing.options("sign-trade"), at),
		neon:  drawing.pick("sign-neon", drawing.options("sign-neon"), at),
		face: signing.face(drawing.pick(font, drawing.options(font),
			at).Name),
		steel: paint("sign body", drawing.pick("sign-body-colour",
			drawing.options("sign-body-colour"), at)),
		frame: paint("sign frame", drawing.pick("sign-frame-colour",
			drawing.options("sign-frame-colour"), at)),
		spot: drawing.wear(look, at),
		cap:  drawing.fixed("sign-cap-share")}.painted()
}

// painted is the job with the paint and ink its make needs: a painted
// board and letters in a colour against it, from the dark and light
// paints, or for an awning's valance letters in a light paint, or for a lit
// box letters in the dark metal.
func (job signJob) painted() signJob {
	drawing := job.drawing
	dark, light := drawing.options("sign-paint-dark"),
		drawing.options("sign-paint-light")
	switch job.look {
	case lookLamped:
		board, ink := dark, light
		if drawing.chance("sign-paint-light-board", job.at) {
			board, ink = light, dark
		}
		job.paint = paint("sign board paint", drawing.pick("sign-paint-dark",
			board, job.at))
		job.lettering = paint("sign letter paint", drawing.pick(
			"sign-paint-light", ink, job.at))
	case lookValance:
		job.lettering = paint("sign letter paint", drawing.pick(
			"sign-paint-light", light, job.at))
	default:
		job.lettering = job.steel
	}
	return job
}

// tubed is the job with its letters pillowed tube neon, in the culture's
// tube font: a screen's letters are always so, whatever the make of the
// sign.
func (job signJob) tubed() signJob {
	font := "sign-" + lookTube + "-font"
	job.look = lookTube
	job.face = job.signing.face(job.drawing.pick(font,
		job.drawing.options(font), job.at).Name)
	return job
}

// lettered is whether the sign is drawn with letters. Far off, at the hull
// and the clumps, it is one glowing panel.
func (job signJob) lettered() bool {
	return job.level != hullLevel && job.level != clumpsLevel
}

// word is words of a kind that no sign of the building says yet, drawn
// from the culture's list for a place, which are then said.
func (job signJob) word(kind string, at Place) string {
	name := "sign-" + kind
	one := job.drawing.pick(name, job.drawing.options(name), at, *job.used...)
	*job.used = append(*job.used, one.Name)
	return one.Name
}

// tradeWord is a word of a kind, a long one or a short one, from the
// list of the sign's trade, that no sign of the building says yet.
func (job signJob) tradeWord(kind string) string {
	name := "sign-" + kind + "-" + job.trade.Name
	one := job.drawing.pick(name, job.drawing.options(name), job.at,
		*job.used...)
	*job.used = append(*job.used, one.Name)
	return one.Name
}

// shining is a material that glows a colour, a number of times brighter
// than the colour, named for what it is and the colour's name. It is dark
// in itself: a lit tube's glass gives back little of what falls on it.
func (job signJob) shining(of, colour string, light maths.Light,
	scale string) *thing.Material {
	return &thing.Material{Name: "cities sign " + of + " " + colour,
		Colour: maths.Grey(job.drawing.fixed("sign-unlit")),
		Glow:   light.Scale(job.drawing.fixed(scale))}
}

// glow is the material of lit letters of a colour: the glow of the sign's
// make.
func (job signJob) glow(neon option) *thing.Material {
	return job.shining(job.look, neon.Name, colourOf(neon),
		"sign-"+job.look+"-glow")
}

// board is the material of a sign's board: dark metal for a sign with
// letters, paint for a painted one, and for one without letters, from far
// off, a panel that glows the colour of the sign.
func (job signJob) board() *thing.Material {
	switch {
	case !job.lettered():
		return job.shining("panel", job.neon.Name, colourOf(job.neon),
			"sign-panel-glow")
	case job.look == lookLamped:
		return job.paint
	}
	return job.steel
}

// lamps are the lights a sign throws on what is near it, in the colour of
// the sign: as many as its width has room for, capped, in a row across it
// at a height and a distance out of its frame, each a small lit box of the
// glass given. The luminance is the sign's, shared among its lamps, and
// among the sides it has, which this row is one of.
func (job signJob) lamps(across float64, at maths.Vec, luminance float64,
	sides int, glass *thing.Material, colour maths.Light) []Placed {
	drawing := job.drawing
	count := int(math.Ceil(across / drawing.fixed("sign-lamp-spacing")))
	count = max(1, min(count, int(drawing.fixed("sign-lamp-most"))))
	size := drawing.fixed("sign-lamp-size")
	lamp := &Lamp{Luminance: luminance / float64(count*sides), Tint: colour}
	var parts []Placed
	for index := range count {
		x := at.X + across*(float64(index)+1.0/half)/float64(count) -
			across/half
		parts = append(parts, Placed{Element: Solid{Name: "sign lamp",
			Form: Box{size, size, size}, Material: glass, Lamp: lamp},
			Place: standingAt(maths.V(x-size/half, at.Y-size/half,
				at.Z-size/half))})
	}
	return parts
}
