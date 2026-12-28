package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The wheel's proportions, picked by eye against photographs of wheels:
// shares of its tip radius across and of its length along.
const (
	noseReach = .17  // the nut at the eye, of the radius
	hubEye    = .20  // the hub where the blades begin
	eyeTip    = .68  // the blades' tips at the eye, the inducer
	discDeep  = .09  // the back disc, of the length
	exitWide  = .20  // the blade's height at the rim, of the length
	hubStart  = .14  // the hub begins this far behind the eye
	bladeRake = .10  // the tips begin this far behind the eye
	splitFrom = .42  // a splitter begins this far along
	bladeSink = .985 // a blade's root lies just inside the hub
)

// bladedWheel is a radial wheel about z, its eye at -z and its back disc
// at +z, or the other way round when flip is -1.
type bladedWheel struct {
	radius, length float64
	blades         int
	splitters      bool
	sweep, twist   float64 // radians of curl at the rim and at the eye
	thick, disc    float64 // shares of the radius
	flip           float64
}

// newCompressorWheel is seven full blades and seven splitters, swept back
// at the rim and curled into the air at the eye.
func newCompressorWheel(radius, length float64) bladedWheel {
	return bladedWheel{radius: radius, length: length, blades: 7,
		splitters: true, sweep: .55, twist: .75, thick: .035, disc: .96,
		flip: 1}
}

// newTurbineWheel is eleven thick blades, radial at the rim, on a disc cut
// well back from the tips; its exducer faces +z. A real back disc is
// scalloped between the blades; this one is cut back all round.
func newTurbineWheel(radius, length float64) bladedWheel {
	return bladedWheel{radius: radius, length: length, blades: 11,
		sweep: 0, twist: -.70, thick: .065, disc: .66, flip: -1}
}

// normals shades a blade and the hub round, and keeps their edges.
func (bladedWheel) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

// bent marks the wheel as shaded by its curves.
func (bladedWheel) bent() {}

// hub is the radius and station of the hub a share of the way from eye to
// rim: a bell, flat along the shaft and then turning out.
func (wheel bladedWheel) hub(share float64) (reach, station float64) {
	sine, cosine := math.Sincos(math.Pi / 2 * share)
	eye := (hubStart - .5) * wheel.length
	back := (.5 - discDeep) * wheel.length
	return wheel.radius * (hubEye + (wheel.disc-hubEye)*(1-cosine)),
		eye + (back-eye)*sine
}

// shroud is the same for the blade's outer edge.
func (wheel bladedWheel) shroud(share float64) (reach, station float64) {
	sine, cosine := math.Sincos(math.Pi / 2 * share)
	eye := (bladeRake - .5) * wheel.length
	rim := (.5 - discDeep - exitWide) * wheel.length
	return wheel.radius * (eyeTip + (1-eyeTip)*(1-cosine)),
		eye + (rim-eye)*sine
}

// body is the hub, its nut and its back disc, as one turned solid.
func (wheel bladedWheel) body() surface {
	half := wheel.length / 2
	profile := [][2]float64{{0, -half},
		{wheel.radius * noseReach * .7, -half},
		{wheel.radius * noseReach, (hubStart - .5) * wheel.length}}
	for i := range bladeSteps + 1 {
		reach, station := wheel.hub(float64(i) / bladeSteps)
		profile = append(profile, [2]float64{reach, station})
	}
	profile = append(profile,
		[2]float64{wheel.radius * wheel.disc, half}, [2]float64{0, half})
	return revolved(profile, wheelSides)
}

// point is a place on one face of a blade: share from eye to rim, span
// from hub to shroud, side -1 or 1 across its thickness.
func (wheel bladedWheel) point(angle, share, span, side float64) maths.Vec {
	inner, low := wheel.hub(share)
	outer, high := wheel.shroud(share)
	reach := inner*bladeSink + (outer-inner*bladeSink)*span
	station := low + (high-low)*span
	left := 1 - share
	angle += wheel.twist*left*left*(.6+.4*span) - wheel.sweep*share*share
	angle += side * wheel.thick * wheel.radius / (2 * reach)
	// one root corner at the rim is a corner of the hub too, so that the
	// wheel is one piece and not a hub with blades beside it
	if share == 1 && span == 0 && side < 0 {
		step := fullTurn / wheelSides
		angle, reach = math.Round(angle/step)*step, inner
	}
	sine, cosine := math.Sincos(angle)
	return maths.V(reach*cosine, reach*sine, station)
}

// blade is one closed blade from a share of the way along to the rim.
func (wheel bladedWheel) blade(angle, from float64) surface {
	rings := make([][]maths.Vec, bladeSteps+1)
	for i := range rings {
		share := from + (1-from)*float64(i)/bladeSteps
		for j := range bladeSpans + 1 {
			rings[i] = append(rings[i],
				wheel.point(angle, share, float64(j)/bladeSpans, -1))
		}
		for j := bladeSpans; j >= 0; j-- {
			rings[i] = append(rings[i],
				wheel.point(angle, share, float64(j)/bladeSpans, 1))
		}
	}
	return surface(geometry.Loft[face](rings))
}

// skin is the hub and every blade.
func (wheel bladedWheel) skin(cut) surface {
	skin := wheel.body()
	step := fullTurn / float64(wheel.blades)
	for i := range wheel.blades {
		skin = append(skin, wheel.blade(step*float64(i), 0)...)
		if wheel.splitters {
			half := step * (float64(i) + .5)
			skin = append(skin, wheel.blade(half, splitFrom)...)
		}
	}
	if wheel.flip < 0 {
		for i := range skin {
			for k := range skin[i] {
				skin[i][k].Z = -skin[i][k].Z
			}
		}
		skin = outwardMechanismSkin(skin)
	}
	return skin
}

// The lobed rotor of a Roots blower, as a GMC 71-series: three lobes,
// twisted along their length.
const (
	rotorLobes  = 3
	rotorPlaces = 96   // round its outline
	rotorSlices = 32   // along its twist
	rotorWaist  = .775 // the mean radius, of the tip's
	rotorSwell  = .225 // the lobe over the mean, of the tip's
)

// lobedRotor is a three-lobed rotor about z, turned twist radians from one
// end to the other.
type lobedRotor struct{ radius, length, twist float64 }

// skin lofts the lobed outline through its twist.
func (rotor lobedRotor) skin(cut) surface {
	rings := make([][]maths.Vec, rotorSlices+1)
	for i := range rings {
		share := float64(i) / rotorSlices
		for j := range rotorPlaces {
			angle := fullTurn * float64(j) / rotorPlaces
			reach := rotor.radius *
				(rotorWaist + rotorSwell*math.Cos(rotorLobes*angle))
			sine, cosine := math.Sincos(angle + rotor.twist*share)
			rings[i] = append(rings[i], maths.V(reach*cosine,
				reach*sine, (share-.5)*rotor.length))
		}
	}
	return surface(geometry.Loft[face](rings))
}
