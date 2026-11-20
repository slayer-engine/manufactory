package cities

import (
	"fmt"
	"math"
	"strings"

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
// and the fonts it has loaded.
type signer struct {
	drawing *drawer
	levelOf SignLevel
	used    []string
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
// that hangs on nothing. A blade sign hangs from a bracket at the origin.
// It refuses a kind that is not a way a sign hangs.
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
	default:
		return Design{}, fmt.Errorf("cities: no sign hangs as a %q, only "+
			"as %q, %q or %q", kind, MountRoof, MountScreen, MountBlade)
	}
	parts := signing.hang(mount, 0)
	return Design{Name: "sign " + string(kind), Elements: parts},
		drawing.trouble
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
	var parts []Placed
	switch mount.Kind {
	case MountRoof:
		parts = job.roof(mount)
	case MountScreen:
		parts = job.screen(mount)
	default:
		parts = job.blade(mount)
	}
	return within(parts, mount.space())
}

// signJob is everything needed to draw one sign: the draws it has made
// for its look, colour and font, and the detail it is drawn at.
type signJob struct {
	signing *signer
	drawing *drawer
	at      Place
	level   Detail
	used    *[]string
	look    string
	neon    option
	face    *typography.Font
	steel   *thing.Material
	cap     float64
}

// job is the job of a sign at a place of the building's offer, with its
// look, colour, font and body drawn for it.
func (signing *signer) job(mount SignMount, index int) signJob {
	drawing := signing.drawing
	at := Place{Opening: index}
	look := drawing.pick("sign-look", drawing.options("sign-look"), at).Name
	font := "sign-" + look + "-font"
	return signJob{signing: signing, drawing: drawing, at: at,
		level: signing.levelOf(mount.Point, math.Max(mount.Wide, mount.High)),
		used:  &signing.used, look: look,
		neon: drawing.pick("sign-neon", drawing.options("sign-neon"), at),
		face: signing.face(drawing.pick(font, drawing.options(font),
			at).Name),
		steel: paint("sign body", drawing.pick("sign-body-colour",
			drawing.options("sign-body-colour"), at)),
		cap: drawing.fixed("sign-cap-share")}
}

// tubed is the job with its letters tube neon, in the culture's tube font:
// a screen's letters are always so, whatever the look of the sign.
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
// look.
func (job signJob) glow(neon option) *thing.Material {
	return job.shining(job.look, neon.Name, colourOf(neon),
		"sign-"+job.look+"-glow")
}

// board is the material of a sign's board: dark metal for a sign with
// letters, and for one without, from far off, a panel that glows the
// colour of the sign.
func (job signJob) board() *thing.Material {
	if job.lettered() {
		return job.steel
	}
	return job.shining("panel", job.neon.Name, colourOf(job.neon),
		"sign-panel-glow")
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

// frameOf is a rim of four bars round the front of a board, which is the
// neon tube that frames a tube sign's board, each as wide as the culture
// says in ems and standing out of the board's front as far as it says.
func (job signJob) frameOf(corner maths.Vec, wide, high, em float64) []Placed {
	drawing := job.drawing
	across, out := em*drawing.fixed("sign-rim-width"),
		em*drawing.fixed("sign-rim-depth")
	look := job.glow(job.neon)
	return []Placed{
		put("sign rim", Box{wide, across, out}, look, corner),
		put("sign rim", Box{wide, across, out}, look,
			corner.Add(maths.V(0, high-across, 0))),
		put("sign rim", Box{across, high - 2*across, out}, look,
			corner.Add(maths.V(0, across, 0))),
		put("sign rim", Box{across, high - 2*across, out}, look,
			corner.Add(maths.V(wide-across, across, 0)))}
}

// roof is a roof sign: big words on a board that stands on two posts at the
// edge of a roof, a tube sign with a rim of neon round its board. The
// letters are as big as the culture draws, made smaller to fit the room
// the mount gives. Its frame has its x along the edge, middle at the
// mount's point, its y up from the roof, and its z out, the back of its
// board at the point.
func (job signJob) roof(mount SignMount) []Placed {
	drawing := job.drawing
	words := job.word("roof-word", job.at)
	span, err := job.width(words)
	drawing.fail(err)
	lift, depth := drawing.fixed("sign-roof-lift"),
		drawing.fixed("sign-roof-panel-depth")
	margin := drawing.fixed("sign-roof-margin")
	em := math.Min(drawing.number("sign-roof-em", job.at), math.Min(
		mount.Wide*drawing.fixed("sign-roof-fit")/(span+2*margin),
		(mount.High-lift)/(job.cap+2*margin)))
	wide, high := em*(span+2*margin), em*(job.cap+2*margin)
	if drawing.trouble != nil {
		return nil
	}
	parts := job.posts(wide, lift, depth)
	parts = append(parts, put("sign board", Box{wide, high, depth},
		job.board(), maths.V(-wide/half, lift, 0)))
	if job.lettered() {
		parts = append(parts, job.roofLetters(words, em, wide, high, lift,
			depth)...)
	}
	front := maths.V(0, lift+high/half, depth+job.stand(em)+
		drawing.fixed("sign-lamp-out"))
	return append(parts, job.lamps(wide, front,
		drawing.fixed("sign-roof-luminance"), 1, job.glow(job.neon),
		colourOf(job.neon))...)
}

// posts are the two posts a roof sign's board stands on, at its two ends.
func (job signJob) posts(wide, lift, depth float64) []Placed {
	post := job.drawing.fixed("sign-roof-post")
	back := maths.V(0, 0, (depth-post)/half)
	return []Placed{
		put("sign post", Box{post, lift, post}, job.steel,
			back.Add(maths.V(-wide/half+post, 0, 0))),
		put("sign post", Box{post, lift, post}, job.steel,
			back.Add(maths.V(wide/half-2*post, 0, 0)))}
}

// roofLetters are the letters of a roof sign whose board is of a width and
// a height, standing a height up on its posts, and the rim of neon round
// the board if it is tube neon.
func (job signJob) roofLetters(words string, em, wide, high, lift,
	depth float64) []Placed {
	margin := job.drawing.fixed("sign-roof-margin")
	parts, err := job.ink(words, em, maths.V(0, lift+margin*em, depth), false,
		job.neon)
	job.drawing.fail(err)
	if job.look == lookTube {
		parts = append(parts, job.frameOf(maths.V(-wide/half, lift, depth),
			wide, high, em)...)
	}
	return parts
}

// screen is a Times Square style screen on a wall: a dark housing with a
// glowing panel in it, a dark tint of its own, and on the panel two to
// four lines of words, each in a colour of its own, in tube neon whatever
// the look of the sign. Its frame has its x along the wall, middle at the
// mount's point, its y up from the screen's foot, its z out of the wall.
func (job signJob) screen(mount SignMount) []Placed {
	drawing := job.drawing
	tint := drawing.pick("sign-screen-colour",
		drawing.options("sign-screen-colour"), job.at)
	bezel, depth := drawing.fixed("sign-screen-bezel"),
		drawing.fixed("sign-screen-depth")
	face := job.shining("screen", tint.Name, colourOf(tint),
		"sign-screen-glow")
	parts := []Placed{put("screen housing", Box{mount.Wide, mount.High,
		depth}, job.steel, maths.V(-mount.Wide/half, 0, 0)),
		put("screen face", Box{mount.Wide - 2*bezel, mount.High - 2*bezel,
			drawing.fixed("sign-screen-skin")}, face,
			maths.V(-mount.Wide/half+bezel, bezel, depth))}
	if job.lettered() {
		parts = append(parts, job.tubed().screenLines(mount)...)
	}
	front := maths.V(0, mount.High/half, depth+drawing.fixed(
		"sign-screen-skin")+drawing.fixed("sign-lamp-out"))
	return append(parts, job.lamps(mount.Wide, front,
		drawing.fixed("sign-screen-luminance"), 1, face, colourOf(tint))...)
}

// screenLines are the lines of letters on a screen's panel, from the top
// of the panel down, each in the middle of a row of its own and each
// as tall as the culture fills a row, made smaller to fit its width.
func (job signJob) screenLines(mount SignMount) []Placed {
	drawing := job.drawing
	bezel := drawing.fixed("sign-screen-bezel")
	rows := drawing.count("sign-screen-lines", job.at)
	tall := (mount.High - 2*bezel) / float64(rows)
	front := drawing.fixed("sign-screen-depth") +
		drawing.fixed("sign-screen-skin")
	var parts []Placed
	for row := range rows {
		at := job.at
		at.Storey = row
		words, neon := job.word("screen-line", at),
			drawing.pick("sign-neon", drawing.options("sign-neon"), at)
		span, err := job.width(words)
		drawing.fail(err)
		em := math.Min(tall*drawing.fixed("sign-screen-fill")/job.cap,
			(mount.Wide-2*bezel)*drawing.fixed("sign-screen-fit")/span)
		foot := mount.High - bezel - float64(row+1)*tall +
			(tall-job.cap*em)/half
		lines, err := job.ink(words, em, maths.V(0, foot, front), false, neon)
		drawing.fail(err)
		parts = append(parts, lines...)
	}
	return parts
}

// blade is a blade sign: a board that stands out of a wall on a bracket of
// two arms, with the letters of a short word one under the next, upright,
// on both of its faces, which face along the wall. Its frame has its x
// out of the wall, its y up from the top of the bracket, and its z across,
// the board between the two faces, from the top of the bracket down.
func (job signJob) blade(mount SignMount) []Placed {
	drawing := job.drawing
	word := strings.ReplaceAll(job.word("blade-word", job.at), " ", "")
	cells := float64(len([]rune(word)))
	pitch, margin := drawing.fixed("sign-blade-pitch"),
		drawing.fixed("sign-blade-margin")
	em := math.Min(drawing.number("sign-blade-em", job.at),
		mount.High/(cells*pitch+2*margin))
	wide, high := em*(drawing.fixed("sign-blade-width")+2*margin),
		em*(cells*pitch+2*margin)
	thick, arm := drawing.fixed("sign-blade-depth"),
		drawing.fixed("sign-blade-arm")
	reach := math.Max(mount.Reach, wide+arm)
	parts := job.bracket(reach, high, arm)
	parts = append(parts, put("sign board", Box{wide, high, thick},
		job.board(), maths.V(reach-wide, -high, -thick/half)))
	foot := maths.V(reach-wide/half, -high, thick/half)
	if job.lettered() {
		parts = append(parts, job.bladeLetters(word, em, foot)...)
	}
	return append(parts, job.bladeLamps(em, foot, high)...)
}

// bracket is the two arms a blade sign's board hangs from, which run out
// of the wall, one near the top of the board and one near its foot.
func (job signJob) bracket(reach, high, arm float64) []Placed {
	hang := job.drawing.fixed("sign-blade-hang")
	across := -arm / half
	return []Placed{
		put("sign arm", Box{reach, arm, arm}, job.steel,
			maths.V(0, -hang-arm, across)),
		put("sign arm", Box{reach, arm, arm}, job.steel,
			maths.V(0, hang-high, across))}
}

// bladeLetters are the letters of a blade sign: on each face of the board,
// a letter in each cell, one under the next. The foot is the middle of the
// board's foot on its front face.
func (job signJob) bladeLetters(word string, em float64,
	foot maths.Vec) []Placed {
	drawing := job.drawing
	pitch, margin := drawing.fixed("sign-blade-pitch"),
		drawing.fixed("sign-blade-margin")
	high := float64(len([]rune(word)))*pitch + 2*margin
	var parts []Placed
	for index, letter := range []rune(word) {
		top := foot.Y + em*(high-margin-float64(index)*pitch)
		base := top - em*(pitch+job.cap)/half
		for _, back := range []bool{false, true} {
			plane := foot.Z
			if back {
				plane = -plane
			}
			made, err := job.ink(string(letter), em,
				maths.V(foot.X, base, plane), back, job.neon)
			drawing.fail(err)
			parts = append(parts, made...)
		}
	}
	return parts
}

// bladeLamps are the lamps of a blade sign, one row on each face, in front
// of the letters and in the middle of the board's height.
func (job signJob) bladeLamps(em float64, foot maths.Vec,
	high float64) []Placed {
	drawing := job.drawing
	out := foot.Z + job.stand(em) + drawing.fixed("sign-lamp-out")
	middle := foot.Y + em*high/half
	var parts []Placed
	for _, side := range []float64{1, -1} {
		parts = append(parts, job.lamps(0, maths.V(foot.X, middle,
			side*out), drawing.fixed("sign-blade-luminance"), 2,
			job.glow(job.neon), colourOf(job.neon))...)
	}
	return parts
}
