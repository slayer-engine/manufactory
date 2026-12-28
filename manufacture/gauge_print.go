package manufacture

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	valued "github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/typography"
)

// The numbers the prints are worked by.
const (
	// printHalf is one half, as in half a cell's height. Defined.
	printHalf = 0.5
	// printQuarters is how many quarters make a whole, so that a
	// quarter of a cell's height is its height over this. Defined.
	printQuarters = 4.0
	// printTurn is the radians in one whole turn. Defined.
	printTurn = 2 * math.Pi
	// printTenFaces is how many faces a counter with Faces of
	// nought has. Defined by cluster.Counter's comment.
	printTenFaces = 10
	// printEm is the size, in the scene units of typography, at
	// which a capital is measured. Picked by the cluster work,
	// 2026-12-15: any size would do, as the capital is scaled to
	// the height asked, and one is plain.
	printEm = 1.0
	// printCapital is the letter a capital's height is measured
	// from. Picked by the cluster work, 2026-12-15: it has a flat
	// top, and no overshoot as a round letter has.
	printCapital = "H"
)

// The sizes a horizon's ball is printed by. Each was picked by the
// cluster work, 2026-12-15, by eye.
const (
	// ballLine is half the width of the line between sky and ground,
	// in degrees of the ball.
	ballLine = 1.0
	// ballBar is half the width of a pitch bar, in degrees.
	ballBar = 0.5
	// ballEvery is how many degrees of pitch lie between bars.
	ballEvery = 10.0
	// ballBars is how many bars there are above the line, and below.
	ballBars = 3
	// ballReach is half the length of a bar, as a share of the
	// ball's radius.
	ballReach = 0.25
)

// markRoom is how far past its own bounds a mark's box reaches, in
// millimetres. Picked, 2026-12-23: a micron, a thousand times the slack
// that artwork counts an edge by, and far under any place that matters.
const markRoom = 1e-3

// laidMark is a mark and the box round it, from its low corner to its
// high one, outside which the mark covers nothing.
type laidMark struct {
	mark      artwork.Mark
	low, high artwork.Point
}

// layMarks is marks with their boxes round them. A print is asked for its
// colour at every ray that meets it, and a dial has a hundred marks, each
// letter a hundred strokes: the box says at once that a mark is not near.
func layMarks(marks ...artwork.Mark) []laidMark {
	laid := make([]laidMark, len(marks))
	for i, mark := range marks {
		low, high := mark.Bounds()
		laid[i] = laidMark{mark: mark,
			low:  artwork.Point{X: low.X - markRoom, Y: low.Y - markRoom},
			high: artwork.Point{X: high.X + markRoom, Y: high.Y + markRoom}}
	}
	return laid
}

// covers is whether the mark covers a place, as artwork says it.
func (laid laidMark) covers(at artwork.Point) bool {
	if at.X < laid.low.X || at.X > laid.high.X ||
		at.Y < laid.low.Y || at.Y > laid.high.Y {
		return false
	}
	return laid.mark.Covers(at)
}

// printedInk is some marks, the colour they are printed in, and
// where their artwork's origin lies on the instrument's plane.
type printedInk struct {
	marks  []laidMark
	colour maths.Light
	lies   artwork.Point
}

// covers is whether any of the ink's marks covers a place on its artwork.
func (ink printedInk) covers(at artwork.Point) bool {
	for i := range ink.marks {
		if ink.marks[i].covers(at) {
			return true
		}
	}
	return false
}

// printedFlat is flat artwork on a part: the ground where nothing is
// printed, and the colour of the first ink whose marks cover the
// place. A point of the part is a place on the artwork by its x and
// y alone: the point in millimetres, plus the part's origin on the
// instrument's plane, less where that ink's artwork lies.
type printedFlat struct {
	ground maths.Light
	inks   []printedInk
	origin artwork.Point // the part's own origin, on the plane
}

// At is the colour at a point of the part.
func (print printedFlat) At(point maths.Vec) maths.Light {
	for _, ink := range print.inks {
		place := artwork.Point{
			X: point.X/gaugeMetre + print.origin.X - ink.lies.X,
			Y: point.Y/gaugeMetre + print.origin.Y - ink.lies.Y,
		}
		if ink.covers(place) {
			return ink.colour
		}
	}
	return print.ground
}

// printLights is the lights of the scheme's roles, in order. It is
// an error, from the scheme, when a role has no colour.
func printLights(scheme cluster.Scheme,
	roles ...string) ([]maths.Light, error) {
	lights := make([]maths.Light, len(roles))
	for i, role := range roles {
		light, err := scheme.Light(role)
		if err != nil {
			return nil, err
		}
		lights[i] = light
	}
	return lights, nil
}

// printRole is the role asked, or the one to fall back to when it is
// empty.
func printRole(role, otherwise string) string {
	if role == "" {
		return otherwise
	}
	return role
}

// flatPrint is the flat print of a laid-out solid: every group of
// the instrument's artwork whose part is the solid's source, the
// fixed face's being empty, each in its role's colour over the
// solid's own role as ground. It is an error when the artwork cannot
// be made or a role has no colour.
func flatPrint(made cluster.Instrument, part gaugeSolid,
	by artwork.Outliner) (printedFlat, error) {
	laid, err := made.Artwork(by)
	if err != nil {
		return printedFlat{}, err
	}
	// The solid's own role comes first in the roles, then one for
	// each ink, in the order the inks are made.
	roles := []string{part.role}
	var inks []printedInk
	for _, each := range laid {
		if each.Part != part.source {
			continue
		}
		for _, group := range each.Printed {
			inks = append(inks, printedInk{
				marks: layMarks(group.Marks...), lies: each.At})
			roles = append(roles, group.Role)
		}
	}
	lights, err := printLights(made.Scheme, roles...)
	if err != nil {
		return printedFlat{}, err
	}
	for i := range inks {
		inks[i].colour = lights[i+1]
	}
	return printedFlat{ground: lights[0], inks: inks,
		origin: part.origin}, nil
}

// printedDrum is the characters round a counter's drum. The drum's
// own space is the cylinder's, its axis along z and its middle at the
// origin, in metres. It is laid out turned a quarter turn about y, so
// that its own z lies along the instrument's x and its own x points away
// from the reader.
//
// Round it is measured as the instrument sees it at rest: an angle of
// nought faces the reader, which is the drum's own minus x, and angles
// grow downward, toward its own minus y, so character n is centred n
// faces below the first. A point's angle is so atan2 of minus its y and
// minus its x.
//
// Each character's marks are flat artwork in millimetres, its middle
// at the origin, x along the drum's axis as the reader sees it and y
// up. A point on the drum is in a character's cell by its angle, and
// is at a height in that cell of the radius times the angle from the
// cell's middle, upward being toward the character before.
type printedDrum struct {
	ground, ink maths.Light
	radius      float64 // millimetres
	faces       [][]artwork.Mark
}

// At is the ink where the point's place in its cell is covered by
// that cell's character, and the ground elsewhere.
func (print printedDrum) At(point maths.Vec) maths.Light {
	angle := math.Atan2(-point.Y, -point.X)
	if angle < 0 {
		angle += printTurn
	}
	faces := len(print.faces)
	step := printTurn / float64(faces)
	// The nearest cell's middle, counted in faces, may be the turn's
	// last, which is the first again; the offset is from that middle.
	cell := math.Round(angle / step)
	below := angle - cell*step
	place := artwork.Point{
		X: point.Z / gaugeMetre,
		Y: -below * print.radius,
	}
	if artwork.Covered(print.faces[int(cell)%faces], place) {
		return print.ink
	}
	return print.ground
}

// printCharacters is each of the words lettered by the outliner as
// one character's marks, capitals as tall as the height and the whole
// centred, across and up, on the origin.
func printCharacters(words []string, font string, height float64,
	by artwork.Outliner) ([][]artwork.Mark, error) {
	middle := artwork.Point{X: 0, Y: -height * printHalf}
	faces := make([][]artwork.Mark, len(words))
	for i, word := range words {
		marks, err := artwork.Lettered(word, font, height, middle,
			artwork.Middle, by)
		if err != nil {
			return nil, err
		}
		faces[i] = marks
	}
	return faces, nil
}

// printNumerals is the numerals from nought, as many as the count.
func printNumerals(count int) []string {
	numerals := make([]string, count)
	for i := range numerals {
		numerals[i] = strconv.Itoa(i)
	}
	return numerals
}

// drumPrint is the print of a counter's drum: the numerals from
// nought, one for each face, each lettered by the outliner in the
// counter's font at the picked share of the window's height and
// centred, across and up, on its cell. It is an error when the
// outliner fails or a role has no colour.
func drumPrint(made cluster.Instrument, counter cluster.Counter,
	by artwork.Outliner) (printedDrum, error) {
	lights, err := printLights(made.Scheme,
		printRole(counter.Ground, cluster.RoleFace),
		printRole(counter.Ink, cluster.RoleInk))
	if err != nil {
		return printedDrum{}, err
	}
	faces := counter.Faces
	if faces == 0 {
		faces = printTenFaces
	}
	marks, err := printCharacters(printNumerals(faces), counter.Font,
		gaugeCapital*counter.Tall, by)
	if err != nil {
		return printedDrum{}, err
	}
	return printedDrum{ground: lights[0], ink: lights[1],
		radius: float64(faces) * counter.Tall / printTurn,
		faces:  marks}, nil
}

// printedBall is a horizon's ball: sky where a point is above the
// ball's middle, ground below, and ink on the line between them and
// on the pitch bars. The ball's own space has its middle at the
// origin, y up and z toward the reader, as the instrument's is.
//
// A point's elevation is the angle its direction from the middle
// makes above the plane of x and z. The line is every point within
// the line's half width of an elevation of nought. A bar is every
// point within the bar's half width of a whole number of bar steps
// of elevation, up to the count of bars either way, that is on the
// front half of the ball and no further across than the bar's reach.
type printedBall struct {
	sky, ground, ink maths.Light
	radius           float64 // metres
}

// At is the colour at a point of the ball.
func (print printedBall) At(point maths.Vec) maths.Light {
	elevation := math.Asin(point.Y/point.Len()) / maths.Degree
	away := math.Abs(elevation)
	if away <= ballLine || print.onBar(point, away) {
		return print.ink
	}
	if elevation > 0 {
		return print.sky
	}
	return print.ground
}

// onBar is whether a point, at an elevation of that many degrees
// from the line either way, is on one of the bars: the front of the
// ball, no further across than a bar reaches, and within a bar's
// half width of one of the bar steps, of which there are only so
// many.
func (print printedBall) onBar(point maths.Vec, away float64) bool {
	step := math.Round(away / ballEvery)
	return point.Z > 0 &&
		math.Abs(point.X) <= ballReach*print.radius &&
		step <= ballBars &&
		math.Abs(away-step*ballEvery) <= ballBar
}

// printedFlap is one solid of a flap cell, as a texture that moves
// with time. Faces holds each face's character as flat artwork in
// millimetres about the middle of the cell. Which says which solid
// it is: printUpper, printLower or printLeaf.
type printedFlap struct {
	ground, ink maths.Light
	flap        valued.Flap
	faces       [][]artwork.Mark
	which       int
	tall        float64 // the cell's height, millimetres
}

// At is the print as at time nought.
func (print printedFlap) At(point maths.Vec) maths.Light {
	return print.Tick(0).At(point)
}

// printedFlapNow is a printed flap at a time, with the flap's state
// worked out once for it.
type printedFlapNow struct {
	print printedFlap
	fall  valued.Fall
}

// At is the colour at a point of the solid, by the face and the
// place the solid shows there. The upper half and the lower half do
// not read z, and the leaf does only for its front and its back.
func (now printedFlapNow) At(point maths.Vec) maths.Light {
	across := point.X / gaugeMetre
	up := point.Y / gaugeMetre
	quarter := now.print.tall / printQuarters
	face := now.fall.Showing
	place := artwork.Point{X: across, Y: up + quarter}
	switch {
	case now.print.which == printUpper:
		face = now.fall.Next
	case now.print.which == printLower:
		place.Y = up - quarter
	case point.Z <= 0:
		face, place.Y = now.fall.Next, -(up + quarter)
	}
	if artwork.Covered(now.print.faces[face], place) {
		return now.print.ink
	}
	return now.print.ground
}

// Tick is the print at a time, with the flap's state worked out
// once. A place on the cell is x and y in millimetres from the
// cell's middle. The upper half shows the face the flap is falling
// to, and the lower half the face that showed before, each at its
// own places: the solid's point, moved by a quarter of the cell's
// height up or down, since each is made about its own middle.
//
// The leaf is made about its own middle and stands a quarter of the
// cell's height above the hinge. Its front, where a point's z is
// above nought, shows the face that showed before at the point's
// place. Its back shows the face it is falling to at the place
// mirrored below the hinge, so that it reads the right way up once
// the leaf has fallen.
func (print printedFlap) Tick(elapsed time.Duration) texture.Texture {
	return printedFlapNow{print: print, fall: print.flap.State(elapsed)}
}

// flapPrint is the print of one solid of one cell of a board: each
// face's character, the board's glyphs or the numerals from nought,
// lettered by the outliner in the board's font at the picked share
// of the cell's height and centred, across and up, on the cell. It
// is an error when the outliner fails or a role has no colour.
func flapPrint(made cluster.Instrument, board cluster.Board,
	flap valued.Flap, which int, by artwork.Outliner) (printedFlap, error) {
	lights, err := printLights(made.Scheme,
		printRole(board.Ground, cluster.RoleFace),
		printRole(board.Ink, cluster.RoleInk))
	if err != nil {
		return printedFlap{}, err
	}
	var words []string
	for _, glyph := range board.Glyphs {
		words = append(words, string(glyph))
	}
	if board.Glyphs == "" {
		words = printNumerals(board.Faces)
	}
	faces, err := printCharacters(words, board.Font,
		gaugeCapital*board.Tall, by)
	if err != nil {
		return printedFlap{}, err
	}
	return printedFlap{ground: lights[0], ink: lights[1], flap: flap,
		faces: faces, which: which, tall: board.Tall}, nil
}

// printedChart is a chart's window onto its strip, as a texture that
// moves with time. The plate's own place is x across and y up from its
// middle, in metres. Its inks are the strip's drawing, in the strip's
// own plane in millimetres, the first to cover a place on top.
//
// The run is the chart's mover, whose pose at a time is the strip's run,
// in metres up y, and tall is the window's height in millimetres. At a
// time the plate's bottom is the run along the strip, so a point of the
// plate is on the strip at its own x across, and along the strip at its
// own y plus half the window's height plus the run.
type printedChart struct {
	ground maths.Light
	inks   []printedInk
	run    cluster.Mover
	tall   float64 // the window's height, millimetres
}

// At is the print as at time nought.
func (print printedChart) At(point maths.Vec) maths.Light {
	return print.Tick(0).At(point)
}

// Tick is the print at a time: the strip's drawing as flat artwork,
// moved so that the strip's run then is at the plate's bottom.
func (print printedChart) Tick(elapsed time.Duration) texture.Texture {
	run := print.run.At(elapsed).Origin.Y / gaugeMetre
	return printedFlat{ground: print.ground, inks: print.inks,
		origin: artwork.Point{Y: run + print.tall*printHalf}}
}

// glowing is the print with every colour, the ground's too, times a
// glow: what a lit chart shines.
func (print printedChart) glowing(glow float64) printedChart {
	inks := make([]printedInk, len(print.inks))
	for i, ink := range print.inks {
		ink.colour = ink.colour.Scale(glow)
		inks[i] = ink
	}
	print.ground, print.inks = print.ground.Scale(glow), inks
	return print
}

// chartPrint is the print of a chart, whose strip runs by the mover
// given. Its inks, the first to cover a place on top, are its words as
// the outliner letters them, its marks as discs, its lines as strokes
// with round ends, and its grid. Each is in its own role, or the
// chart's ink, and the ground is the chart's ground. It is an error
// when the outliner fails or a role has no colour.
func chartPrint(made cluster.Instrument, chart cluster.Chart,
	run cluster.Mover, by artwork.Outliner) (printedChart, error) {
	ink := printRole(chart.Ink, cluster.RoleInk)
	roles := []string{printRole(chart.Ground, cluster.RoleFace)}
	var inks []printedInk
	draw := func(role string, marks ...artwork.Mark) {
		inks = append(inks, printedInk{marks: layMarks(marks...)})
		roles = append(roles, printRole(role, ink))
	}
	for _, word := range chart.Words {
		marks, err := artwork.Lettered(word.Text, word.Font, word.Tall,
			word.At, word.Anchor, by)
		if err != nil {
			return printedChart{}, fmt.Errorf("%w: the word %q of "+
				"the chart %q cannot be lettered: %w",
				cluster.ErrCluster, word.Text, chart.ID, err)
		}
		draw(word.Role, marks...)
	}
	for _, mark := range chart.Marks {
		draw(mark.Role, artwork.Mark{Kind: artwork.Circle,
			Centre: mark.At, Radius: mark.Radius})
	}
	for _, line := range chart.Lines {
		draw(line.Role, artwork.Mark{Kind: artwork.Line,
			Points: []artwork.Point{line.From, line.To},
			Width:  line.Stroke})
	}
	if chart.Grid > 0 {
		draw("", chartGrid(chart)...)
	}
	lights, err := printLights(made.Scheme, roles...)
	if err != nil {
		return printedChart{}, err
	}
	for i := range inks {
		inks[i].colour = lights[i+1]
	}
	return printedChart{ground: lights[0], inks: inks, run: run,
		tall: chart.Tall}, nil
}

// chartGrid is a chart's grid as strokes: a line across the strip at
// its start and at every Grid along it to its end, and a line along the
// strip at its middle and at every Grid either side of it within half
// its width. Each is half as wide as the GridStroke.
func chartGrid(chart cluster.Chart) []artwork.Mark {
	var marks []artwork.Mark
	width := chart.GridStroke * printHalf
	side := chart.Wide * printHalf
	for step := 0; float64(step)*chart.Grid <= chart.Long; step++ {
		along := float64(step) * chart.Grid
		marks = append(marks, artwork.Mark{Kind: artwork.Line,
			Points: []artwork.Point{{X: -side, Y: along},
				{X: side, Y: along}}, Width: width})
	}
	reach := int(side / chart.Grid)
	for step := -reach; step <= reach; step++ {
		across := float64(step) * chart.Grid
		marks = append(marks, artwork.Mark{Kind: artwork.Line,
			Points: []artwork.Point{{X: across, Y: 0},
				{X: across, Y: chart.Long}}, Width: width})
	}
	return marks
}

// typeOutliner is package typography as an outliner for artwork.
// A font is a face typography knows by name; an empty font is the
// face named by gaugeFace.
type typeOutliner struct{}

// gaugeFace is the face lettering is set in when an instrument
// names none. Picked by the cluster work, 2026-12-15: the plain
// face of go's own that typography carries.
const gaugeFace = "go"

// Outline is words as closed loops in millimetres, the baseline
// along y nought, the words' left end at x nought and capitals as
// tall as the height asked, as artwork.Outliner asks. Each ring of
// each letter typography gives is one loop.
//
// Typography sets a line centred on its advance, in ems of the size
// asked. Here the line is set at one em, the least x of its loops is
// moved to nought, and every loop is scaled about the baseline by
// the height asked over the height of typography's own capital H at
// that size.
func (typeOutliner) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	if font == "" {
		font = gaugeFace
	}
	face, err := typography.Named(font, "")
	if err != nil {
		return nil, fmt.Errorf("manufacture: the face %q cannot be "+
			"read: %w", font, err)
	}
	var set [2][][]artwork.Point
	for i, text := range [len(set)]string{printCapital, words} {
		set[i], err = printLoops(face, text)
		if err != nil {
			return nil, fmt.Errorf("manufacture: %q cannot be "+
				"outlined in %q: %w", text, font, err)
		}
	}
	capital, line := set[0], set[1]
	top, left := 0.0, math.Inf(1)
	for _, loop := range capital {
		for _, point := range loop {
			top = math.Max(top, point.Y)
		}
	}
	for _, loop := range line {
		for _, point := range loop {
			left = math.Min(left, point.X)
		}
	}
	scale := height / top
	for _, loop := range line {
		for i, point := range loop {
			loop[i] = artwork.Point{X: (point.X - left) * scale,
				Y: point.Y * scale}
		}
	}
	return line, nil
}

// printLoops is a line of words in a face at one em, as typography
// gives it, each ring of each letter one loop, in the face's own
// proportions and centred on the line's advance.
func printLoops(face *typography.Font,
	words string) ([][]artwork.Point, error) {
	letters, err := typography.Outlines(face,
		typography.Text{Words: words, Size: printEm})
	if err != nil {
		return nil, err
	}
	var loops [][]artwork.Point
	for _, letter := range letters {
		for _, ring := range letter.Rings {
			loop := make([]artwork.Point, len(ring))
			for i, point := range ring {
				loop[i] = artwork.Point{
					X: letter.At.X + point.X,
					Y: letter.At.Y + point.Y,
				}
			}
			loops = append(loops, loop)
		}
	}
	return loops, nil
}

// gaugeLamp is the light an instrument's lighting gives: how bright,
// as a multiple of the colour that shines, and when named is true the
// colour of the lighting's role, which every mark and needle then
// shines in instead of its own. A lamp of level nought gives none.
type gaugeLamp struct {
	level float64
	role  maths.Light
	named bool
}

// of is the light a mark or a needle of the colour given shines: the
// lamp's role colour when it has one and otherwise the colour given,
// times the level.
func (lamp gaugeLamp) of(own maths.Light) maths.Light {
	if lamp.named {
		own = lamp.role
	}
	return own.Scale(lamp.level)
}

// shone is a print as it shines, made from the print itself: every
// ground, a ball's sky included, is black, and every ink is the light
// the lamp gives its colour. What is printed, where, and how it moves
// are the print's own, so the shine lies where the ink does. A texture
// that is none of the prints, or none, gives nothing.
func (lamp gaugeLamp) shone(print texture.Texture) texture.Texture {
	switch lit := print.(type) {
	case printedFlat:
		inks := make([]printedInk, len(lit.inks))
		for i, ink := range lit.inks {
			ink.colour = lamp.of(ink.colour)
			inks[i] = ink
		}
		lit.ground, lit.inks = maths.Light{}, inks
		return lit
	case printedDrum:
		lit.ground, lit.ink = maths.Light{}, lamp.of(lit.ink)
		return lit
	case printedBall:
		lit.sky, lit.ground = maths.Light{}, maths.Light{}
		lit.ink = lamp.of(lit.ink)
		return lit
	case printedFlap:
		lit.ground, lit.ink = maths.Light{}, lamp.of(lit.ink)
		return lit
	}
	return nil
}
