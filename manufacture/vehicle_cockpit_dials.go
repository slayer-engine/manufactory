package manufacture

import (
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/scale"
	reading "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display/artwork"
)

// The instruments of a cockpit, made with package cluster, so that each is a
// real gauge with a printed scale and a hand. All read a cruise: nothing
// here moves, though each could be given a signal that does.

// dialRow is a round gauge with one hand, in a row of the book. Angles are
// degrees from twelve o'clock, clockwise.
type dialRow struct {
	radius       float64 // of the case, millimetres
	least, most  float64
	start, sweep float64
	major        float64
	minor        int
	words        string // the line under the hub
	value        float64
	normal       [2]float64 // a green arc
	danger       [2]float64 // a red one
}

// dialBook are the round gauges. The ranges are those of a fast jet, picked
// to be round numbers, and are no one aircraft's.
var dialBook = map[string]dialRow{
	"airspeed": {40, 0, 8, 0, 320, 1, 5, "KNOTS", 4.2,
		[2]float64{}, [2]float64{7.2, 8}},
	"altitude":  {40, 0, 10, 0, 324, 1, 5, "1000 FT", 3.5, [2]float64{}, [2]float64{}},
	"mach":      {34, 0, 2.5, -140, 290, .5, 5, "MACH", .85, [2]float64{}, [2]float64{2.3, 2.5}},
	"climb":     {34, -6, 6, -260, 340, 2, 4, "CLIMB", .4, [2]float64{}, [2]float64{}},
	"clock":     {28, 0, 12, 0, 330, 3, 3, "CLOCK", 10.2, [2]float64{}, [2]float64{}},
	"load":      {28, -4, 10, -240, 300, 2, 2, "G", 1, [2]float64{}, [2]float64{8, 10}},
	"rpm":       {28, 0, 110, -135, 270, 20, 2, "RPM %", 82, [2]float64{60, 95}, [2]float64{103, 110}},
	"heat":      {28, 0, 12, -135, 270, 2, 2, "TEMP", 6.4, [2]float64{3, 8}, [2]float64{10.5, 12}},
	"flow":      {28, 0, 10, -135, 270, 2, 2, "FLOW", 3.6, [2]float64{}, [2]float64{}},
	"oil":       {28, 0, 100, -135, 270, 20, 2, "OIL", 45, [2]float64{25, 60}, [2]float64{85, 100}},
	"nozzle":    {28, 0, 5, -135, 270, 1, 2, "NOZ", 1.2, [2]float64{}, [2]float64{}},
	"fuel":      {28, 0, 14, -135, 270, 2, 2, "FUEL", 9.1, [2]float64{}, [2]float64{0, 1.5}},
	"cabin":     {28, 0, 50, -135, 270, 10, 2, "CABIN", 8, [2]float64{}, [2]float64{35, 50}},
	"oxygen":    {28, 0, 10, -135, 270, 2, 2, "OXY", 7.8, [2]float64{}, [2]float64{0, 1}},
	"hydraulic": {28, 0, 4, -135, 270, 1, 2, "HYD", 3, [2]float64{2.7, 3.3}, [2]float64{3.6, 4}},
	"volts":     {28, 0, 30, -60, 120, 10, 2, "VOLTS", 28, [2]float64{25, 30}, [2]float64{}},
	"trim":      {28, -10, 10, -90, 180, 5, 5, "TRIM", 1, [2]float64{}, [2]float64{}},
	"slip":      {28, -20, 20, -120, 240, 10, 2, "SLIP", 0, [2]float64{}, [2]float64{}},
	"incidence": {28, 0, 30, -135, 270, 5, 1, "ALPHA", 5, [2]float64{}, [2]float64{24, 30}},
	"altitude-small": {30, 0, 10, 0, 324, 1, 2, "ALT", 3.5,
		[2]float64{}, [2]float64{}},
	"airspeed-small": {30, 0, 8, 0, 320, 1, 2, "KNOTS", 4.2,
		[2]float64{}, [2]float64{7.2, 8}},
}

// screenBoxes are how wide and tall each screen's glass is, in millimetres.
var screenBoxes = map[string][2]float64{
	"attitude-screen":        {128, 128},
	"situation-screen":       {128, 128},
	"situation-screen-large": {196, 196},
	"engine-screen":          {128, 128},
	"stores-screen":          {128, 110},
	"warning-screen":         {92, 58},
	"radio-screen":           {92, 58},
	"radar":                  {112, 100},
}

// cockpitScheme is the colours of every instrument in a cockpit.
var cockpitScheme = cluster.Scheme{Name: "cockpit", Roles: map[string]string{
	cluster.RoleFace: "#0a0a0b", cluster.RoleInk: "#f4f3ea",
	cluster.RoleNeedle: "#fff6e0", cluster.RoleBezel: "#26272a",
	cluster.RoleNormal: "#2f9a45", cluster.RoleDanger: "#d8261c",
	cluster.RoleSky: "#3f86c4", cluster.RoleGround: "#5a3a20",
	cluster.RoleCaution: "#ffb020", "fixed": "#ff8a1a",
	"screen": "#050a0c", "green": "#4dff7a", "blue": "#2d7fd6",
	"earth": "#7a4a22", "cyan": "#46e0ff", "white": "#f2f6ff",
	"grid": "#123a2a",
}}

const (
	dialLight   = .30 // how brightly a gauge's marks shine of themselves
	screenLight = 1.1 // and a screen's picture
)

// instrumentDeep is how deep a case goes behind the panel, in millimetres.
const instrumentDeep = 60.0

// cockpitMade keeps each instrument once it has been made.
var cockpitMade sync.Map

// cockpitInstrument is an instrument from the book, by name.
func cockpitInstrument(name string) (Kind, error) {
	made, _ := cockpitMade.LoadOrStore(name, sync.OnceValues(
		func() (Kind, error) {
			instrument, bound, err := cockpitDrawing(name)
			if err != nil {
				return Kind{}, err
			}
			one, _, err := InstrumentKind(instrument, bound)
			return one, err
		}))
	return made.(func() (Kind, error))()
}

// cockpitDrawing is an instrument as it is to be made, and what it reads.
func cockpitDrawing(name string) (cluster.Instrument, cluster.Bound, error) {
	bound := cluster.Bound{
		Signals:   map[string]reading.Signal{"value": reading.Const(0)},
		Attitudes: map[string]reading.AttitudeSignal{},
	}
	if row, found := dialBook[name]; found {
		bound.Signals["value"] = reading.Const(row.value)
		return row.gauge(name), bound, nil
	}
	if box, found := screenBoxes[name]; found {
		return cockpitScreen(name, box), bound, nil
	}
	switch name {
	case "attitude", "attitude-small":
		radius := 48.0
		if name != "attitude" {
			radius = 32
		}
		bound.Attitudes["own"] = reading.Posed{Pitch: reading.Const(3),
			Roll: reading.Const(-8)}
		return attitudeGauge(name, radius), bound, nil
	case "compass", "bearing":
		radius := 46.0
		if name == "bearing" {
			radius = 34
		}
		bound.Signals["value"] = reading.Const(284)
		return compassGauge(name, radius), bound, nil
	}
	return cluster.Instrument{}, bound,
		fmt.Errorf("no cockpit instrument is called %q", name)
}

// base is the case and colours every round gauge shares.
func base(name string, radius float64) cluster.Instrument {
	return cluster.Instrument{Name: "cockpit-" + name, Title: name,
		Scheme:   cockpitScheme,
		Case:     cluster.Case{Radius: radius, Depth: instrumentDeep, Bezel: 2.4},
		Lighting: cluster.Lighting{Level: dialLight}}
}

// gauge is a row of the book as an instrument.
func (row dialRow) gauge(name string) cluster.Instrument {
	made := base(name, row.radius)
	dial := row.radius - 3.4
	reads := scale.Scale{Least: row.least, Most: row.most, Start: row.start,
		Travel: row.sweep, Major: row.major, Minor: row.minor, Format: "%g"}
	for _, band := range []struct {
		over [2]float64
		role string
	}{{row.normal, cluster.RoleNormal}, {row.danger, cluster.RoleDanger}} {
		if band.over[1] > band.over[0] {
			reads.Bands = append(reads.Bands, scale.Band{From: band.over[0],
				To: band.over[1], Role: band.role, Width: dial * .07})
		}
	}
	made.Faces = []cluster.Face{{Scale: reads,
		Dial: scale.Dial{Radius: dial, MajorLength: dial * .17,
			MinorLength: dial * .09, Stroke: dial * .030,
			NumeralAt: dial * .66, NumeralTall: dial * .20,
			BandAt: dial * .955, WithNumerals: true},
		Words: []cluster.Word{{Text: row.words, Tall: dial * .115,
			At: artwork.Point{Y: -dial * .39}, Anchor: artwork.Middle}}}}
	plain := reads
	plain.Bands = nil
	made.Needles = []cluster.Needle{{ID: "hand", Signal: "value", Scale: plain,
		Length: dial * .88, Tail: dial * .2, Width: dial * .075}}
	return made
}

// attitudeGauge is a ball behind a window, with a fixed bar to read it by.
func attitudeGauge(name string, radius float64) cluster.Instrument {
	made := base(name, radius)
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "own",
		Radius: radius * .68, Window: radius * .64}}
	turn := scale.Scale{Least: -60, Most: 60, Start: -60, Travel: 120,
		Major: 30, Minor: 3}
	made.Faces = []cluster.Face{{Scale: turn, Dial: scale.Dial{
		Radius: radius - 3.4, MajorLength: radius * .14,
		MinorLength: radius * .08, Stroke: radius * .026}}}
	// the bar: two arms and a point, on a hand that does not turn
	still := scale.Scale{Least: -1, Most: 1, Start: -90, Travel: 180}
	for _, arm := range []struct {
		id string
		by float64
	}{{"port-arm", -90}, {"starboard-arm", 90}} {
		one := still
		one.Start = arm.by - 90
		made.Needles = append(made.Needles, cluster.Needle{ID: arm.id,
			Signal: "value", Scale: one, Length: radius * .55,
			Width: radius * .05, Role: "fixed"})
	}
	return made
}

// compassGauge is a card that turns under a fixed mark, and a course hand.
func compassGauge(name string, radius float64) cluster.Instrument {
	made := base(name, radius)
	card := radius - 5
	// from 3 round to 36, so that north is lettered once
	ring := scale.Scale{Least: 3, Most: 36, Start: 30, Travel: 330,
		Major: 3, Minor: 3, Format: "%g"}
	made.Cards = []cluster.Card{{ID: "card", Signal: "value",
		// it turns back as the heading grows
		Turn: scale.Scale{Least: 0, Most: 360, Start: 0, Travel: -360}, Radius: card,
		Face: cluster.Face{Scale: ring, Dial: scale.Dial{Radius: card - 1.5,
			MajorLength: card * .15, MinorLength: card * .08,
			Stroke: card * .026, NumeralAt: card * .68,
			NumeralTall: card * .15, WithNumerals: true}}}}
	made.Needles = []cluster.Needle{{ID: "course", Signal: "value",
		Scale:  scale.Scale{Least: 0, Most: 360, Start: 24, Travel: 1},
		Length: card * .52, Tail: card * .46, Width: card * .07, Role: "fixed"}}
	return made
}

// cockpitScreen is a lit picture behind glass: a chart that does not run.
func cockpitScreen(name string, box [2]float64) cluster.Instrument {
	made := cluster.Instrument{Name: "cockpit-" + name, Title: name,
		Scheme: cockpitScheme,
		Case: cluster.Case{Width: box[0] + 2, Height: box[1] + 2,
			Depth: instrumentDeep}}
	draw := &screenPage{wide: box[0], tall: box[1]}
	switch name {
	case "attitude-screen":
		draw.attitude()
	case "situation-screen", "situation-screen-large":
		draw.situation()
	case "engine-screen":
		draw.engines()
	case "stores-screen":
		draw.stores()
	case "radar":
		draw.radar()
	case "warning-screen":
		draw.lines([]string{"ARM SAFE", "FUEL 9100", "NO FAULTS"},
			[]string{cluster.RoleCaution, "green", "green"})
	default:
		draw.lines([]string{"COM1 251.00", "NAV 113.40", "IFF 4512"},
			[]string{"cyan", "white", "green"})
	}
	draw.chart.ID, draw.chart.Signal = "page", "value"
	draw.chart.Wide, draw.chart.Tall = box[0], box[1]
	draw.chart.Long, draw.chart.Per = box[1], 1
	draw.chart.Ground, draw.chart.Ink = "screen", "white"
	draw.chart.Glow = screenLight
	made.Charts = []cluster.Chart{draw.chart}
	return made
}

// screenPage draws a page in shares of its own size, from the middle of its
// foot: x from minus a half to a half, y from nought to one.
type screenPage struct {
	wide, tall float64
	chart      cluster.Chart
}

// at is a place on the page.
func (page *screenPage) at(x, y float64) artwork.Point {
	return artwork.Point{X: x * page.wide, Y: y * page.tall}
}

// line rules a line, thick as a share of the width.
func (page *screenPage) line(role string, thick, x1, y1, x2, y2 float64) {
	page.chart.Lines = append(page.chart.Lines, cluster.ChartLine{
		From: page.at(x1, y1), To: page.at(x2, y2),
		Stroke: thick * page.wide, Role: role})
}

// arc is a run of short lines round a middle, by degrees from the top.
func (page *screenPage) arc(role string, thick, x, y, radius, from, to float64) {
	steps := max(6, int(math.Abs(to-from)/6))
	tall := page.wide / page.tall
	spot := func(i int) (float64, float64) {
		sine, cosine := math.Sincos((from + (to-from)*float64(i)/
			float64(steps)) * math.Pi / 180)
		return x + radius*sine, y + radius*cosine*tall
	}
	for i := range steps {
		x1, y1 := spot(i)
		x2, y2 := spot(i + 1)
		page.line(role, thick, x1, y1, x2, y2)
	}
}

// word letters some words, middled on a place, so tall a share of the page.
func (page *screenPage) word(role, text string, tall, x, y float64) {
	page.chart.Words = append(page.chart.Words, cluster.Word{Text: text,
		Tall: tall * page.tall, At: page.at(x, y-tall/2), Role: role,
		Anchor: artwork.Middle})
}

// lines is a page of words.
func (page *screenPage) lines(words, roles []string) {
	for i, text := range words {
		page.word(roles[i], text, .15, 0, .80-.29*float64(i))
	}
}

// attitude is a sky and a ground with a ladder, and a speed and a height.
func (page *screenPage) attitude() {
	page.line("blue", .56, -.5, .72, .5, .72)
	page.line("earth", .44, -.5, .22, .5, .22)
	page.line("white", .010, -.5, .44, .5, .44)
	for i, y := range []float64{.29, .59, .74} {
		page.line("white", .008, -.12, y, .12, y)
		page.word("white", []string{"10", "10", "20"}[i], .05, .19, y)
	}
	page.line("screen", .13, -.42, .30, -.42, .70)
	page.line("screen", .13, .42, .30, .42, .70)
	page.word("green", "420", .06, -.42, .50)
	page.word("green", "3500", .055, .42, .50)
	page.line(cluster.RoleCaution, .022, -.24, .44, -.09, .44)
	page.line(cluster.RoleCaution, .022, .09, .44, .24, .44)
	page.arc("white", .008, 0, .46, .40, -50, 50)
	page.word("white", "284", .06, 0, .95)
}

// situation is a compass rose, a route, and what else is flying.
func (page *screenPage) situation() {
	page.arc("cyan", .007, 0, .40, .38, 0, 360)
	page.arc("grid", .006, 0, .40, .19, 0, 360)
	for i := range 36 {
		sine, cosine := math.Sincos(float64(i) * math.Pi / 18)
		in := .36
		if i%3 == 0 {
			in = .33
		}
		tall := page.wide / page.tall
		page.line("cyan", .006, .38*sine, .40+.38*cosine*tall,
			in*sine, .40+in*cosine*tall)
	}
	for i, p := range [][3]float64{{-.10, .86, 0}, {.16, .70, 0}, {.10, .56, 0}} {
		if i > 0 {
			before := [][3]float64{{-.10, .86, 0}, {.16, .70, 0}}[i-1]
			page.line("white", .008, before[0], before[1], p[0], p[1])
		}
		page.chart.Marks = append(page.chart.Marks, cluster.ChartMark{
			At: page.at(p[0], p[1]), Radius: .016 * page.wide, Role: "white"})
	}
	page.line("white", .008, .10, .56, 0, .43)
	for _, p := range [][2]float64{{-.24, .58}, {-.17, .63}, {.27, .33}} {
		page.line(cluster.RoleDanger, .012, p[0]-.022, p[1]-.02, p[0], p[1]+.02)
		page.line(cluster.RoleDanger, .012, p[0]+.022, p[1]-.02, p[0], p[1]+.02)
	}
	page.line("green", .012, 0, .36, 0, .44)
	page.line("green", .012, -.045, .39, .045, .39)
	page.word("green", "284", .055, 0, .94)
	page.word("cyan", "40 NM", .040, -.38, .05)
	page.word("cyan", "TRK UP", .040, .36, .05)
}

// engines is two round gauges, a bar for each, and what they burn.
func (page *screenPage) engines() {
	for _, x := range []float64{-.24, .24} {
		page.arc("white", .010, x, .70, .17, -130, 90)
		page.arc("green", .022, x, .70, .145, -130, 45)
		page.arc(cluster.RoleDanger, .018, x, .70, .17, 90, 125)
		page.word("green", "82", .08, x, .68)
		page.line("grid", .10, x, .12, x, .40)
		page.line("green", .10, x, .12, x, .29)
		page.word("white", "EGT", .042, x, .06)
	}
	page.word("cyan", "RPM", .05, 0, .92)
	page.word("cyan", "FUEL", .05, 0, .33)
	page.word("green", "9100", .055, 0, .25)
}

// stores is the aircraft from above, with what hangs on it.
func (page *screenPage) stores() {
	page.line("cyan", .010, 0, .92, -.05, .70)
	page.line("cyan", .010, 0, .92, .05, .70)
	for _, hand := range []float64{-1, 1} {
		page.line("cyan", .010, .05*hand, .70, .07*hand, .56)
		page.line("cyan", .010, .07*hand, .56, .36*hand, .34)
		page.line("cyan", .010, .36*hand, .34, .36*hand, .27)
		page.line("cyan", .010, .36*hand, .27, .08*hand, .27)
		page.line("cyan", .010, .08*hand, .27, .06*hand, .13)
		page.line("cyan", .010, .06*hand, .13, 0, .13)
		for _, x := range []float64{.14, .24} {
			page.line("green", .024, x*hand, .30, x*hand, .42)
		}
	}
	page.word("green", "SAFE", .07, 0, .42)
	page.word("white", "GUN 480", .06, -.33, .90)
}

// radar is a green sweep, as a tube of the 1960s has it.
func (page *screenPage) radar() {
	for _, radius := range []float64{.24, .48, .72} {
		page.arc("green", .007, 0, .06, radius, -38, 38)
	}
	for _, by := range []float64{-38, 0, 38} {
		sine, cosine := math.Sincos(by * math.Pi / 180)
		page.line("green", .007, 0, .06, .72*sine,
			.06+.72*cosine*page.wide/page.tall)
	}
	for _, p := range [][2]float64{{-.12, .55}, {.17, .66}} {
		page.line("green", .030, p[0]-.02, p[1], p[0]+.02, p[1])
	}
}
