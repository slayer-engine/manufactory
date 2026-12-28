package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/pinnipeds"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/assembly"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	showcaseBody slot = iota
	showcaseAccent
	showcaseRubber
	showcaseMetal
	showcaseDark
	showcaseGlass
	showcaseHot
	showcaseBrass
	showcasePanelSeam
	showcaseTrimSeam
	showcaseRuby
	showcaseAmber
	showcaseChrome
	showcaseGunmetal
	showcaseLacquer
	showcaseClearGlass
	showcaseCoatedGlass
	showcaseWindowGlass
	showcasePlate
	showcaseNickel
	showcasePolishedBrass
	showcaseAgedBrass
	showcaseVarnish
	showcaseSole
	showcasePainted
	showcaseLeather
	showcasePaper
	showcaseLamp
	showcaseAlcantara
	showcaseCopper
	showcaseWater
	showcaseLive
	showcaseThread
	showcaseCarbon
	showcaseBurr
	showcaseScreenGlass
	showcaseWatchGlass
	showcaseWornBrass
	showcaseHide
)

// vehicleFinishes maps material slots to finishes shared by the vehicle’s components.
func vehicleFinishes(paint, trim maths.Light) looks {
	made := looks{
		showcaseBody:       {Name: "vehicle body", Colour: paint, Gloss: .38, Satin: .34},
		showcaseAccent:     {Name: "vehicle trim", Colour: trim, Gloss: .37, Satin: .29},
		showcaseRubber:     {Name: "tyre rubber", Colour: maths.RGB(.033, .037, .045), Gloss: .12, Satin: .78},
		showcaseMetal:      {Name: "wheel and alloy fittings", Colour: maths.RGB(.63, .67, .73), Gloss: .51, Satin: .32},
		showcaseDark:       {Name: "structure and grilles", Colour: maths.RGB(.062, .070, .082), Gloss: .2, Satin: .59},
		showcaseGlass:      {Name: "smoked glazing", Colour: maths.RGB(.78, .90, .96), Gloss: .95, Index: 1.49, Through: .92},
		showcaseHot:        {Name: "exhaust metal", Colour: maths.RGB(.27, .16, .092), Gloss: .33, Satin: .53},
		showcasePanelSeam:  {Name: "vehicle panel seams", Colour: paint.Scale(.82), Gloss: .31, Satin: .51},
		showcaseTrimSeam:   {Name: "vehicle trim seams", Colour: trim.Scale(.82), Gloss: .30, Satin: .46},
		showcaseBrass:      {Name: "brass fittings", Colour: maths.RGB(.70, .45, .12), Gloss: .47, Satin: .28},
		showcaseRuby:       {Name: "ruby optical lens", Colour: maths.RGB(.38, .010, .012), Gloss: .74, Satin: .17},
		showcaseAmber:      {Name: "amber optical lens", Colour: maths.RGB(.62, .20, .015), Gloss: .68, Satin: .17},
		showcaseChrome:     {Name: "chrome reflector", Colour: maths.Grey(.76), Gloss: .88, Satin: .13},
		showcaseGunmetal:   {Name: "forged gunmetal alloy", Colour: maths.RGB(.24, .25, .27), Gloss: .56, Satin: .39},
		showcaseLacquer:    {Name: "automotive clearcoat lacquer", Colour: paint, Gloss: .78, Satin: .21},
		showcaseClearGlass: {Name: "crystal pressure dome glass", Colour: maths.RGB(.88, .95, .98), Gloss: .92, Index: 1.03, Through: .97},
		// The film of metal on a low-observable aircraft's canopy, gold to
		// the eye and still seen through. Colour and share picked by eye
		// from photographs of the F-22 and F-35.
		showcaseCoatedGlass: {Name: "coated canopy", Colour: maths.RGB(.98, .74, .36), Gloss: .98, Index: 1.12, Through: .90},
		// A window with no room built behind it. By day a real one is darker
		// than the wall it is in, since little light comes back out.
		showcaseWindowGlass: {Name: "window with no room behind", Colour: maths.RGB(.030, .038, .046), Gloss: .95, Satin: .15},
	}
	plateFinishes(made)
	joineryFinishes(made)
	made[showcaseCarbon] = carbonFinish()
	return made
}

type showcaseBuild struct {
	gadgetAssembly
	seed uint64
	// round shades what is drawn as the round thing it is.
	round bool
	// kept is what the vehicle's larder has had made so far, so that a shelf
	// of jars alike is one jar in many places.
	kept *larderStore
	// bindings are what the vehicle's books have had cut so far.
	bindings *bookBindings
}

type bodyStation struct{ z, halfWidth, lower, upper float64 }

// body lofts circular samples scaled to the authored width and height of each body station.
func (b *showcaseBuild) body(role slot, around int, panels *vehiclePanels, profile ...bodyStation) {
	var rings [][]maths.Vec
	if around == 0 {
		around = 32
	}
	for _, s := range profile {
		ring := make([]maths.Vec, around)
		for i := range ring {
			sine, cosine := math.Sincos(fullTurn * float64(i) / float64(around))
			ring[i] = maths.V(s.halfWidth*cosine, (s.lower+s.upper)/2+sine*(s.upper-s.lower)/2, s.z)
		}
		rings = append(rings, ring)
	}
	b.panelLoft(role, rings, panels)
}

// cuboid places a box using its geometric centre instead of its base.
func (b *showcaseBuild) cuboid(role slot, centre, size maths.Vec) {
	b.add(boxShape(size.X, size.Y, size.Z),
		engineFrameAt(centre.Sub(maths.V(0, size.Y/2, 0))), role)
}

// cylindrical chooses a solid cylinder or open ring according to the requested bore.
func (b *showcaseBuild) cylindrical(role slot, pose maths.Subspace, radius, bore, length, sweep float64) {
	kind := "ring"
	if bore == 0 {
		kind = "cylinder"
	}
	b.add(mechanismSolid{Kind: kind, Radius: radius, Bore: bore, Length: length, SweepDeg: sweep}, pose, role)
}

// moving places a component under a local spin sampled at absolute scene time.
func (b *showcaseBuild) moving(at maths.Subspace, rate float64, draw func(*showcaseBuild)) {
	parts := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{
		fine: b.fine, object: good{dressed: b.object.dressed},
	}}, round: b.round}
	draw(parts)
	if parts.trouble != nil {
		b.trouble = parts.trouble
		return
	}
	if parts.round {
		parts.roundOff()
	}
	// Stage the moving geometry through the same absolute-time motion used
	// by the engine assemblies, keeping the host's placement outside it.
	parent := thing.PlaceMotion(assembly.Spin{Drive: assembly.Drive{Hertz: rate}, Ratio: 1}, at)
	for _, piece := range parts.object.parts {
		mesh, err := piece.ownMesh()
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape: mesh, Material: parts.object.dressed[piece.of],
			Motion: thing.WithinMotion(thing.Still(piece.space), parent),
		})
	}
}

type foilStation struct{ span, height, nose, chord, thickness float64 }

// foil uses the shared rounded foil section for wings and tailplanes.
func (b *showcaseBuild) foil(role slot, hand float64, panels *vehiclePanels, rows ...foilStation) {
	var rings [][]maths.Vec
	for _, row := range rows {
		var ring []maths.Vec
		for _, point := range alfaFoil(row.chord, row.thickness, .08) {
			ring = append(ring, maths.V(hand*row.span, row.height+point[1], row.nose+point[0]))
		}
		rings = append(rings, ring)
	}
	b.panelLoft(role, rings, panels)
}

// wheel builds the tyre, rim, spokes and hub as one rotating assembly.
func (b *showcaseBuild) wheel(at maths.Vec, radius, width, rate float64, spokes int, period bool) {
	frame := maths.NewSubspace(at, maths.Rotation(maths.YAxis, math.Pi/2), 1)
	b.moving(frame, rate, func(rotor *showcaseBuild) {
		w, r := width/2, radius
		bore := r * .73
		rotor.axialAt(maths.Vec{}, showcaseRubber,
			tyreProfile(bore, r, w, rotor.round)...)
		metal := showcaseMetal
		if period {
			metal = showcaseBody
		}
		rotor.cylindrical(metal, maths.Local(), bore*1.03, bore*.87, width*.91, 0)
		rotor.cylindrical(showcaseMetal, maths.Local(), r*.28, 0, width*1.02, 0)
		rotor.cylindrical(showcaseDark, maths.Local(), r*.52, 0, width*.29, 0)
		if !period {
			// A hub-mounted disc, hat and individual drive bobbins rotate
			// with the wheel. Period wheels use the enclosed drum above.
			face := engineFrameAt(maths.V(0, 0, -.56*w))
			rotor.cylindrical(showcaseMetal, face, r*.60, r*.39, width*.07, 0)
			rotor.cylindrical(showcaseDark, face, r*.40, r*.22, width*.11, 0)
			for i := range 8 {
				s, c := math.Sincos(fullTurn * float64(i) / 8)
				bobbin := engineFrameAt(maths.V(r*.395*c, r*.395*s, -.56*w))
				rotor.cylindrical(showcaseBrass, bobbin, r*.033, 0, width*.10, 0)
			}
		}
		for i := range spokes {
			s, c := math.Sincos(fullTurn * float64(i) / float64(spokes))
			rotor.rod(maths.V(c*r*.23, s*r*.23, -.22*w), maths.V(c*bore, s*bore, .48*w), r*.12/math.Sqrt(float64(spokes)), metal)
		}
		for side := -1; side <= 1; side += 2 {
			rotor.cylindrical(showcaseBrass, engineFrameAt(maths.V(0, 0, float64(side)*w*.93)), r*.17, 0, width*.15, 0)
		}
	})
}

// A tyre's shoulder, as shares of its radius and half width: how far the
// sidewall stops short of the tread, and how far in the tread stops.
const (
	tyreFall  = .06 // picked, with the chamfered tyre's own
	tyreTread = .66 // picked, with the chamfered tyre's own
	tyreSteps = 30  // places round a shoulder: three degrees each
)

// tyreProfile is a tyre turned about its axle, radius and place along it:
// its shoulders a quarter ellipse when round, and a chamfer otherwise.
func tyreProfile(bore, radius, half float64, round bool) [][2]float64 {
	wall, tread := radius*(1-tyreFall), half*tyreTread
	shoulder := [][2]float64{{wall, -half}, {radius, -tread}}
	if round {
		shoulder = shoulder[:0]
		fall, run := radius-wall, half-tread
		for step := range tyreSteps + 1 {
			sine, cosine := math.Sincos(math.Pi / 2 * float64(step) / tyreSteps)
			reach := math.Hypot(run*cosine, fall*sine)
			shoulder = append(shoulder, [2]float64{
				wall + fall*fall*sine/reach, -tread - run*run*cosine/reach})
		}
	}
	profile := append([][2]float64{{bore, -half}}, shoulder...)
	for i := len(shoulder) - 1; i >= 0; i-- {
		profile = append(profile, [2]float64{shoulder[i][0], -shoulder[i][1]})
	}
	return append(profile, [2]float64{bore, half})
}

// beam joins successive authored points with rods of the same radius.
func (b *showcaseBuild) beam(role slot, radius float64, points ...maths.Vec) {
	for i := 1; i < len(points); i++ {
		b.rod(points[i-1], points[i], radius, role)
	}
}

// roundShapes are the shapes made of turned and rod-like solids, which
// are shaded round unless the author wants their flats.
var roundShapes = map[string]bool{
	"duct": true, "wheel": true, "rotor": true, "screw": true, "beam": true,
}

// drawLoft draws a part lofted through sections: as a curve through them,
// or as straight lines between them when the part is to be as authored.
func (item vehiclePart) drawLoft(b *showcaseBuild) {
	spec := item.spec
	switch {
	case spec.Shape == "body" && item.straight:
		rows := make([]bodyStation, 0, len(spec.Sections))
		for _, s := range spec.Sections {
			rows = append(rows, bodyStation{s[0], s[1], s[2], s[3]})
		}
		b.body(item.finish, spec.Count, spec.Panels, rows...)
	case spec.Shape == "body" && item.glazed():
		b.add(bodySheet(spec).pane(), maths.Local(), item.finish)
	case spec.Shape == "body" && len(spec.Coats) > 0:
		item.coated(b, spec.opening(bodySheet(spec).closed()))
	case spec.Shape == "body" && len(spec.Openings) > 0:
		b.add(spec.opening(bodySheet(spec).closed()), maths.Local(), item.finish)
	case spec.Shape == "body":
		b.plates(item.finish, bodySheet(spec), spec.Panels, len(spec.Sections))
	case spec.lifting():
		skin := item.liftingSheet(item.hand).foilSkin()
		if item.straight {
			b.add(vehicleSkin{skin.surface}, maths.Local(), item.finish)
		} else {
			b.add(skin, maths.Local(), item.finish)
		}
	case spec.Shape == "foil" && item.straight:
		rows := make([]foilStation, 0, len(spec.Sections))
		for _, s := range spec.Sections {
			rows = append(rows, foilStation{s[0], s[1], s[2], s[3], s[4]})
		}
		b.foil(item.finish, item.hand, spec.Panels, rows...)
	case spec.Shape == "foil":
		b.plates(item.finish, foilSheet(spec, item.hand), spec.Panels,
			len(spec.Sections))
	case spec.Shape == "tub" && item.straight:
		b.add(vehicleTub{sections: spec.Sections}, maths.Local(), item.finish)
	case spec.Shape == "tub":
		b.add(smoothTub(spec), maths.Local(), item.finish)
	default:
		loft := item.duct
		if item.hand < 0 {
			loft = loft.mirrored()
		}
		if item.straight {
			b.add(loft, maths.Local(), item.finish)
			return
		}
		b.add(smoothDuct(loft, spec.Crease), maths.Local(), item.finish)
	}
}

// draw adds the selected shape using the part’s resolved geometry and finish.
func (item vehiclePart) draw(b *showcaseBuild) {
	b.round = !item.straight && roundShapes[item.spec.Shape]
	item.drawShape(b)
	item.cutOpen(b)
	if b.round {
		b.roundOff()
	}
}

// drawShape draws the part by its shape's name.
func (item vehiclePart) drawShape(b *showcaseBuild) {
	spec := item.spec
	x, y, z := spec.Size[0], spec.Size[1], spec.Size[2]
	switch spec.Shape {
	case "body", "tub", "foil", "duct-loft":
		item.drawLoft(b)
	case "patch", "cockpit", "trace":
		b.add(item.patch, maths.Local(), item.finish)
	case "turned":
		b.add(spec.turned(), maths.Local(), item.finish)
	case "stud":
		b.add(dome(spec.Radius), maths.Local(), item.finish)
	case "harbor-seal-pelt":
		laid, err := pinnipeds.HarborSealPelt(spec.Seed)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, laid...)
	case "leaded-shade":
		if err := spec.leaded(b); err != nil {
			b.trouble = err
		}
	case "cut-glass":
		if err := spec.cutGlass(b); err != nil {
			b.trouble = err
		}
	case "throw":
		spec.throw(b, item.finish)
	case "ice":
		if err := spec.iced(b); err != nil {
			b.trouble = err
		}
	case "dial":
		if err := spec.dial(b, item.level); err != nil {
			b.trouble = err
		}
	case "leaded-wing":
		if err := spec.leadedWing(b, item.finish, item.hand); err != nil {
			b.trouble = err
		}
	case "carapace":
		if err := spec.carapace(b, item.finish, item.hand); err != nil {
			b.trouble = err
		}
	case "quilt":
		if err := spec.quilt(b); err != nil {
			b.trouble = err
		}
	case "pillow":
		if err := spec.pillow(b); err != nil {
			b.trouble = err
		}
	case "rug":
		if err := spec.rug(b); err != nil {
			b.trouble = err
		}
	case "hung-cloth":
		if err := spec.hungCloth(b); err != nil {
			b.trouble = err
		}
	case "vessel":
		if err := spec.vessel(b); err != nil {
			b.trouble = err
		}
	case "ware", "rope", "cradle", "stay-bar":
		if err := spec.stowage(b); err != nil {
			b.trouble = err
		}
	case "bookcase":
		if err := spec.bookcase(b); err != nil {
			b.trouble = err
		}
	case "laid-deck":
		item.deck.draw(b, spec.Seed)
	case "sail":
		if err := spec.sail(b); err != nil {
			b.trouble = err
		}
	case "wing":
		if err := spec.wing(b); err != nil {
			b.trouble = err
		}
	case "bent-ply":
		if err := spec.ply(b); err != nil {
			b.trouble = err
		}
	case "gas-tube":
		if err := spec.gasTube(b); err != nil {
			b.trouble = err
		}
	case "bulkhead":
		b.add(spec.bulkhead(), maths.Local(), item.finish)
	case "sail-lining":
		b.add(spec.lining(), maths.Local(), item.finish)
	case "deckhouse":
		b.add(spec.house(), maths.Local(), item.finish)
	case "spiral-stair":
		if err := spec.spiral(b); err != nil {
			b.trouble = err
		}
	case "dog-bed":
		if err := spec.dogBed(b); err != nil {
			b.trouble = err
		}
	case "soil":
		if err := spec.soil(b); err != nil {
			b.trouble = err
		}
	case "canvas":
		if err := spec.canvas(b); err != nil {
			b.trouble = err
		}
	case "ore":
		b.add(ore{size: spec.Size, seed: spec.Seed}.skin().form(), maths.Local(), item.finish)
	case "limb":
		b.add(item.limb(), maths.Local(), item.finish)
	case "cushion":
		spec.cushion().draw(b, item.finish)
	case "raised-panel":
		b.add(raisedPanel(spec.Size), maths.Local(), item.finish)
	case "box":
		b.cuboid(item.finish, maths.Vec{}, vehicleVec(spec.Size))
	case "beam":
		points := make([]maths.Vec, 0, len(spec.Points))
		for _, point := range spec.Points {
			points = append(points, maths.V(point[0]*item.hand, point[1], point[2]))
		}
		b.beam(item.finish, spec.Radius, points...)
	case "wheel":
		b.wheel(maths.Vec{}, x, y, item.rate(.22/x), spec.Count, item.finish == showcaseBody)
	case "duct":
		b.duct(item.finish, x, y, z, spec.Count, item.rate(.63))
	case "rotor":
		b.rotor(item.finish, maths.Local(), x, y, z, spec.Count, item.rate(.37))
	case "plated-hull":
		b.platedHull(item.finish, spec)
	case "screw":
		b.screw(item.finish, spec, item.rate(.37))
	case "warp-tube", "warp-sweep", "warp-profile", "warp-coons":
		solid, err := buildWarpSolid(spec, item.hand)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape:    solid,
			Material: b.object.dressed[item.finish],
			Motion:   thing.Still(maths.Local()),
		})
	case "porcupine-array":
		spec, err := checkPorcupineArray(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.porcupineArray(spec)
	case "porcupine-cell-exploded":
		rig, err := checkPorcupineCell(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.porcupineCellExploded(rig)
	case "porcupine-cell":
		rig, err := checkPorcupineCell(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.porcupineCell(rig)
	case "porcupine-shell":
		spec, err := checkPorcupine(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.porcupineShell(spec)
	case "porcupine-quills":
		spec, err := checkPorcupine(spec)
		if err == nil {
			err = b.porcupineQuills(spec)
		}
		if err != nil {
			b.trouble = err
		}
	case "trellis-cage":
		spec, err := checkTrellis(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.trellisCage(spec)
	case "gauge-wall":
		spec, err := checkGaugeWall(item.spec)
		if err != nil {
			b.trouble = err
			return
		}
		b.gaugeWall(item.finish, spec)
	case "warp-wheel":
		outSign := item.hand
		if item.frame.Origin.X < -1e-6 {
			outSign = -1
		} else if item.frame.Origin.X > 1e-6 {
			outSign = 1
		}
		b.warpWheel(item.finish, x, y, z, item.rate(.22/x), spec.Count, outSign)
	}
}

// rate returns the authored spin rate when present, including explicit zero.
func (item vehiclePart) rate(defaultRate float64) float64 {
	if item.spec.Rate != nil {
		return *item.spec.Rate
	}
	return defaultRate
}

// rotor constructs a hub and tapered blades around its local +Z shaft.
func (b *showcaseBuild) rotor(role slot, at maths.Subspace,
	radius, chord, thickness float64, blades int, rate float64,
) {
	b.moving(at, rate, func(wheel *showcaseBuild) {
		root := math.Min(chord*.62, radius*.25)
		wheel.cylindrical(showcaseMetal, maths.Local(), root*1.12, 0, thickness*2.4, 0)
		for index := range blades {
			angle := fullTurn * float64(index) / float64(blades)
			clock := maths.Rotation(maths.ZAxis, angle)
			blade := mechanismSolid{Kind: "blade", Size: [3]float64{
				thickness, radius - root, chord,
			}, Taper: .71}
			orient := clock.Then(maths.Rotation(maths.YAxis, math.Pi/2))
			wheel.add(blade, maths.NewSubspace(clock.Out(maths.V(0, root, 0)), orient, 1), role)
		}
	})
}

// duct leaves a real inlet, with an optional independently driven visible face.
func (b *showcaseBuild) duct(role slot, radius, bore, length float64, blades int, rate float64) {
	lead, tail := -length/2, length/2
	lip := math.Min(length*.09, (radius-bore)*1.3)
	b.axialAt(maths.Vec{}, role,
		[2]float64{bore, lead}, [2]float64{radius * .96, lead},
		[2]float64{radius, lead + lip}, [2]float64{radius * .98, tail - lip},
		[2]float64{bore * .88, tail}, [2]float64{bore * .83, tail},
		[2]float64{bore * .83, tail - lip}, [2]float64{bore, lead})
	b.cylindrical(showcaseMetal, engineFrameAt(maths.V(0, 0, lead+lip*.35)), radius*.967, bore, lip*.76, 0)
	if blades > 0 {
		b.rotor(showcaseMetal, engineFrameAt(maths.V(0, 0, lead+lip*1.7)),
			bore*.94, bore*.18, math.Min(lip*.25, bore*.055), blades, rate)
	}
	b.cylindrical(showcaseDark, engineFrameAt(maths.V(0, 0, tail-lip*2)), bore*.83, 0, lip*.39, 0)
}

// vehicleTub lofts an open cockpit through U-shaped sections. The three
// quadrilateral cap panels close the wall thickness without sealing the cockpit.
type vehicleTub struct{ sections [][]float64 }

// skin lofts the cockpit walls and closes their ends while keeping the top open.
func (tub vehicleTub) skin(cut) surface {
	ring := func(s []float64) [8]maths.Vec {
		z, outer, low, top, inner, floor := s[0], s[1], s[2], s[3], s[4], s[5]
		return [8]maths.Vec{
			maths.V(-outer, low, z), maths.V(outer, low, z),
			maths.V(outer, top, z), maths.V(inner, top, z),
			maths.V(inner, floor, z), maths.V(-inner, floor, z),
			maths.V(-inner, top, z), maths.V(-outer, top, z),
		}
	}
	first := ring(tub.sections[0])
	prior := first
	var shell surface
	for _, section := range tub.sections[1:] {
		next := ring(section)
		for i := range prior {
			j := (i + 1) % len(prior)
			shell = geometry.Quad(shell, prior[i], prior[j], next[j], next[i])
		}
		prior = next
	}
	for _, panel := range [][4]int{{0, 1, 4, 5}, {1, 2, 3, 4}, {5, 6, 7, 0}} {
		a, b, c, d := panel[0], panel[1], panel[2], panel[3]
		shell = geometry.Quad(shell, first[d], first[c], first[b], first[a])
		shell = geometry.Quad(shell, prior[a], prior[b], prior[c], prior[d])
	}
	return outwardMechanismSkin(shell)
}
