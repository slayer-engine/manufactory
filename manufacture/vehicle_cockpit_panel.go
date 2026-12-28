package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A panel is laid out once at full size, in millimetres from the middle of
// its top edge, and shrunk whole to fit a small cockpit. What goes where is
// from the panels of the 1950s to the 1970s for dials, a fighter of the 1970s
// for mixed, and one of the 1990s for screens: the attitude in the middle,
// speed left, height right, the engines beyond them to starboard.
const (
	panelFullWide = 820.0
	panelFullTall = 480.0
	panelMainTall = 330.0 // the part over the knees
	pedestalWide  = 250.0
	panelThick    = .012
	panelReads    = .80 // the least an instrument is shrunk while it can be read
)

// panelSlot is one instrument on a panel: its name in the book, and its
// middle.
type panelSlot struct {
	what string
	x, y float64
}

// panelSlots are the instruments of each sort of panel.
var panelSlots = map[string][]panelSlot{
	panelDials: {
		{"attitude", 0, -82}, {"compass", 0, -198},
		{"airspeed", -108, -80}, {"altitude", 108, -80},
		{"mach", -104, -174}, {"climb", 104, -174},
		{"clock", -98, -258}, {"load", 98, -258}, {"bearing", 0, -300},
		{"rpm", 194, -76}, {"heat", 194, -142}, {"flow", 194, -208},
		{"oil", 194, -274}, {"rpm", 260, -76}, {"heat", 260, -142},
		{"flow", 260, -208}, {"oil", 260, -274}, {"nozzle", 326, -76},
		{"nozzle", 326, -142}, {"volts", 326, -208}, {"trim", 326, -274},
		{"fuel", -194, -76}, {"fuel", -194, -142}, {"cabin", -194, -208},
		{"oxygen", -194, -274}, {"incidence", -260, -76},
		{"slip", -260, -142}, {"hydraulic", -260, -208},
		{"hydraulic", -260, -274}, {"trim", -326, -76}, {"clock", -326, -142},
		{"oxygen", -326, -208}, {"volts", -326, -274},
		{"radar", 0, -412},
	},
	panelMixed: {
		{"attitude-screen", 0, -88}, {"situation-screen", 0, -244},
		{"airspeed", -128, -72}, {"altitude", 128, -72},
		{"mach", -124, -166}, {"climb", 124, -166},
		{"load", -118, -250}, {"clock", 118, -250},
		{"rpm", 208, -76}, {"heat", 208, -142}, {"flow", 208, -208},
		{"oil", 208, -274}, {"rpm", 274, -76}, {"heat", 274, -142},
		{"flow", 274, -208}, {"oil", 274, -274}, {"nozzle", 340, -76},
		{"nozzle", 340, -142}, {"fuel", 340, -208}, {"hydraulic", 340, -274},
		{"attitude-small", -212, -86}, {"incidence", -212, -160},
		{"cabin", -212, -226}, {"oxygen", -212, -292},
		{"warning-screen", -308, -120}, {"fuel", -278, -226},
		{"volts", -344, -226}, {"slip", -278, -292}, {"trim", -344, -292},
		{"compass", 0, -404},
	},
	panelScreens: {
		{"situation-screen-large", 0, -226}, {"attitude-screen", -200, -190},
		{"engine-screen", 200, -190}, {"stores-screen", 0, -410},
		{"warning-screen", -62, -60}, {"radio-screen", 62, -60},
		{"attitude-small", -336, -96}, {"altitude-small", -336, -170},
		{"airspeed-small", -336, -240}, {"clock", 336, -96},
		{"load", 336, -166}, {"fuel", 336, -236},
	},
}

// panelWidths are how far out a panel's columns go, in millimetres from its
// middle: all of them, and with the outer ones left off. A narrow cockpit has
// fewer instruments and not smaller ones.
var panelWidths = map[string][]float64{
	panelDials:   {410, 300, 233},
	panelMixed:   {410, 314, 247},
	panelScreens: {410, 285},
}

// fits is how wide a panel is, at full size, and what it is shrunk by.
func (one cockpitCrew) fits(sort string) (half, size float64) {
	tall := min(1, one.tall/(panelFullTall/1000))
	for _, half = range panelWidths[sort] {
		if size = min(tall, one.wide*1000/half); size >= panelReads {
			break
		}
	}
	return half, size
}

// panel makes one place's instrument panel: the plate, the pedestal between
// the knees, a row of warning lamps, a row of switches, and the instruments.
func (room cockpitRoom) panel(work *cockpitWork, one cockpitCrew) error {
	half, size := one.fits(room.says.Panel)
	face := reclined(one.panel, panelLean)
	top := one.tall / 2
	// a place on the panel, from millimetres at full size
	place := func(x, y, proud float64) maths.Vec {
		return maths.V(x*size/1000, top+y*size/1000, proud)
	}
	plate := enamel(*room.says.Colour)
	if room.says.Panel == panelScreens {
		plate = matt(cockpitColour{.022, .022, .024})
	}
	mm := size / 1000
	work.block("panel", plate, face, place(0, -panelMainTall/2, -panelThick/2),
		maths.V(2*half*mm, panelMainTall*mm, panelThick), .004)
	work.block("panel", plate, face,
		place(0, -(panelMainTall+panelFullTall)/2+20, -panelThick/2),
		maths.V(pedestalWide*mm, (panelFullTall-panelMainTall+40)*mm,
			panelThick), .004)
	// what is behind it: the back of the instruments, shut in
	work.block("panel", matt(cockpitBlack), face,
		place(0, -panelMainTall/2, -panelThick-.030),
		maths.V(1.7*half*mm, .85*panelMainTall*mm, .06), .01)
	work.block("panel", matt(cockpitBlack), face,
		place(0, -panelFullTall/2-20, -panelThick-.030),
		maths.V(.9*pedestalWide*mm, (panelFullTall-90)*mm, .06), .01)
	for i, slot := range panelSlots[room.says.Panel] {
		if math.Abs(slot.x)+20 > half {
			continue
		}
		if slot.what == "radar" && room.says.Sight == sightNone {
			slot.what = "bearing" // nothing to aim, and so no radar
		}
		made, err := cockpitInstrument(slot.what)
		if err != nil {
			return fmt.Errorf("instrument %s: %w", slot.what, err)
		}
		// smaller than the panel shrank would leave the figures unread, so
		// all shrink alike
		seat := maths.NewSubspace(place(slot.x, slot.y, .0015),
			maths.Identity, size)
		work.stock = append(work.stock, cockpitStock{
			name: fmt.Sprintf("instrument-%d-%d-%d", one.row+1, one.abreast+1, i+1),
			kind: made, frame: seat.Within(face)})
		if box := screenBoxes[slot.what]; box[0] > 0 {
			room.screenEdge(work, face, place(slot.x, slot.y, 0), box, mm)
		}
	}
	room.lamps(work, face, place, mm, half)
	// a screw at each corner and along the edges
	for _, x := range []float64{12 - half, -140, 140, half - 12} {
		for _, y := range []float64{-10, -panelMainTall + 10} {
			work.turned("screws", cockpitMatter{finish: "metal"},
				maths.NewSubspace(place(x, y, 0), maths.Identity, 1).Within(face),
				[2]float64{.0042 * size, -.001}, [2]float64{.0042 * size, .0012},
				[2]float64{.0028 * size, .0020})
		}
	}
	return nil
}

// lamps are the warning lights along a panel's top and the switches along
// the foot of its main part.
func (room cockpitRoom) lamps(work *cockpitWork, face maths.Subspace,
	place func(x, y, proud float64) maths.Vec, mm, half float64) {
	if room.says.Panel != panelScreens {
		colours := []string{"amber", "amber", "ruby", "amber"}
		for i := range min(8, int((half-150)/30)) {
			for _, hand := range []float64{-1, 1} {
				work.block("warning-lamps-"+colours[i%4],
					cockpitMatter{finish: colours[i%4]}, face,
					place(hand*(168+30*float64(i)), -22, .002),
					maths.V(24*mm, 12*mm, .006), .0015)
			}
		}
	}
	metal := cockpitMatter{finish: "metal"}
	for i := range min(9, int((half-155)/26)) {
		for _, hand := range []float64{-1, 1} {
			at := maths.NewSubspace(place(hand*(166+26*float64(i)), -315, 0),
				maths.Identity, 1).Within(face)
			lean := maths.NewSubspace(maths.V(0, 0, 0),
				maths.Rotation(maths.XAxis, -.35), 1).Within(at)
			work.turned("switches", metal, at, [2]float64{6 * mm, -.001},
				[2]float64{6 * mm, .003})
			work.turned("switches", metal, lean, [2]float64{2.2 * mm, 0},
				[2]float64{3 * mm, .014}, [2]float64{1.8 * mm, .016})
		}
	}
}

// screenEdge is the raised rim of a screen, with a row of buttons down each
// side and along its top and foot.
func (room cockpitRoom) screenEdge(work *cockpitWork, face maths.Subspace,
	middle maths.Vec, box [2]float64, mm float64) {
	grey := matt(cockpitColour{.045, .045, .048})
	const rim = 11.0
	wide, tall := box[0], box[1]
	for _, hand := range []float64{-1, 1} {
		work.block("screen-rims", grey, face, middle.Add(maths.V(
			hand*(wide+rim)/2*mm, 0, .005)),
			maths.V(rim*mm, (tall+2*rim)*mm, .016), .003)
		work.block("screen-rims", grey, face, middle.Add(maths.V(
			0, hand*(tall+rim)/2*mm, .005)),
			maths.V((wide+2)*mm, (rim-1)*mm, .0155), .003)
		for i := range 5 {
			by := (float64(i) - 2) * .19
			work.block("screen-buttons", matt(cockpitColour{.16, .16, .165}), face,
				middle.Add(maths.V(hand*(wide+rim)/2*mm, by*tall*mm, .0145)),
				maths.V(7*mm, 9*mm, .005), .001)
			work.block("screen-buttons", matt(cockpitColour{.16, .16, .165}), face,
				middle.Add(maths.V(by*wide*mm, hand*(tall+rim)/2*mm, .0145)),
				maths.V(9*mm, 7*mm, .005), .001)
		}
	}
}
