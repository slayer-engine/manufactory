package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// SOHO's 4.3 m sun-axis length and 9.5 m array span are from ESA:
// https://www.esa.int/Enabling_Support/Operations/SOHO_operations
// Component placements, array subdivisions, colours and remaining dimensions
// are visual estimates from spacecraft images, not engineering dimensions.
const (
	sohoAperture slot = spaceSecondary + 1
	sohoGold          = sohoAperture + 1
)

type soho struct{}

func (s soho) madeAt(from seed, detail string) (good, error) {
	return s.made(from)
}

func (soho) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	a := &instrumentAssembly{fine: cut{around: 16}, object: good{dressed: looks{
		body:           thing.Polished("black thermal blanket", maths.RGB(.035, .03, .028), .15, 1.7),
		leaf:           thing.Diffuse("solar cells", maths.RGB(.09, .075, .08)),
		spaceStructure: thing.Polished("structural rails", maths.Grey(.56), .3, 2),
		spaceFoil:      thing.Diffuse("dark payload blanket", maths.RGB(.055, .045, .04)),
		sohoAperture:   thing.Diffuse("instrument apertures", maths.Grey(.035)),
		sohoGold:       thing.Polished("gold housings", maths.RGB(.72, .49, .13), .4, 2),
	}}}
	// Service module and payload module, both closed bodies.
	a.box(2.05, 1.0, 1.9, maths.V(-1.025, -.65, -.95), body)
	a.box(1.75, 2.0, 1.6, maths.V(-.875, .35, -.8), spaceFoil)
	// A rail-framed pair of solar arrays; the outboard edges are 9.5 m apart.
	for _, side := range []float64{-1, 1} {
		start := 1.15
		a.rod(maths.V(side*1.0, 0, 0), maths.V(side*1.2, 0, 0), .045, spaceStructure)
		for section := 0; section < 3; section++ {
			x := start + float64(section)*1.2
			left := x
			if side < 0 {
				left = -x - 1.18
			}
			a.box(1.18, .07, 1.65, maths.V(left, -.035, -.825), spaceStructure)
			for col := 0; col < 6; col++ {
				for row := 0; row < 9; row++ {
					a.box(.185, .012, .171, maths.V(left+.014+float64(col)*.195, .036, -.795+float64(row)*.175), leaf)
				}
			}
		}
	}
	// ESA's front view shows a flat sunward deck, a large gold side barrel,
	// smaller cylindrical housings and a largely dark insulated payload.
	// The placements and proportions are chosen by eye from that image.
	a.box(1.9, .08, 1.8, maths.V(-.95, 2.35, -.9), spaceStructure)
	a.rod(maths.V(-.98, .35, .18), maths.V(-.98, 2.27, .18), .30, sohoGold)
	a.rod(maths.V(-.98, 2.27, .18), maths.V(-.98, 2.38, .18), .33, spaceStructure)
	for _, z := range []float64{-.43, .67} {
		a.rod(maths.V(-.64, 1.05, z), maths.V(-.64, 2.15, z), .12, sohoGold)
	}
	for _, x := range []float64{-.15, .45} {
		a.box(.40, .65, .12, maths.V(x, 1.13, .81), body)
		a.box(.33, .23, .035, maths.V(x+.03, 1.34, .935), spaceStructure)
	}
	for _, y := range []float64{.6, .85} {
		a.rod(maths.V(.72, y, .78), maths.V(.72, y, 1.16), .08, body)
		a.rod(maths.V(.72, y, 1.16), maths.V(.72, y, 1.19), .06, sohoAperture)
	}
	// Layered blankets, seams, hardware boxes and braces on the payload face.
	for _, y := range []float64{.48, .86, 1.24, 1.62, 2.0} {
		a.box(1.7, .018, .035, maths.V(-.85, y, .805), spaceStructure)
	}
	for _, x := range []float64{-.78, -.52, -.26, 0, .26, .52, .78} {
		a.box(.014, 1.85, .025, maths.V(x, .42, .81), body)
	}
	for i := 0; i < 10; i++ {
		x := -.72 + float64(i)*.16
		a.box(.04, .035, .035, maths.V(x, 2.39, .65), sohoGold)
	}
	for _, side := range []float64{-1, 1} {
		a.rod(maths.V(side*.92, .36, -.75), maths.V(side*.92, 2.30, -.75), .025, spaceStructure)
		a.rod(maths.V(side*.92, .36, .75), maths.V(side*.92, 2.30, .75), .025, spaceStructure)
		a.rod(maths.V(side*.92, .36, -.75), maths.V(side*.92, 2.30, .75), .018, spaceStructure)
	}
	// Paired equipment bay covers, radiators and rows of visible fasteners.
	for _, side := range []float64{-1, 1} {
		x := side * 1.025
		if side < 0 {
			x -= .035
		}
		a.box(.035, .9, 1.45, maths.V(x, -.45, -.725), body)
		for i := 0; i < 12; i++ {
			for j := 0; j < 4; j++ {
				y := -.4 + float64(j)*.24
				z := -.66 + float64(i)*.12
				a.box(.02, .035, .035, maths.V(x+side*.04, y, z), spaceStructure)
			}
		}
	}
	// Communications dish and support. Its pointing is a visual choice.
	a.rod(maths.V(0, -.65, 0), maths.V(0, -1.17, 0), .05, spaceStructure)
	a.add(mirrorDish{radius: .44, depth: .12}, maths.NewSubspace(maths.V(0, -1.18, 0), maths.About(maths.XAxis, math.Pi), 1), spaceFoil)
	bounds := maths.SegmentBox(maths.V(-4.75, -1.8, -2.15), maths.V(4.75, 2.9, 2.15), 0)
	object, err := a.finish(bounds)
	if err != nil {
		return good{}, err
	}
	return *object, nil
}
