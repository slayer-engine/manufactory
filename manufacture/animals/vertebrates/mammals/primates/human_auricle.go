package primates

import (
	"fmt"
	"math"
	"sort"

	"github.com/janearc/slayer/maths"
)

// AuricleForm shapes the external ears of the reference before stature scaling.
// Height, Width and Projection are in metres. Projection sets the peak lift of
// the rear wall above the skull. BackTilt is in radians. Positive Asymmetry
// makes the left ear larger and the right ear smaller. Zero uses reference
// values, except for Asymmetry, where zero is symmetric.
type AuricleForm struct {
	Height, Width, Projection, BackTilt, Asymmetry float64
}

// WithAuricles replaces the lateral head relief with connected external ears.
func (spec HumanSpec) WithAuricles(form AuricleForm) HumanSpec {
	spec.auricles = &form
	return spec
}

func (form AuricleForm) resolved() (AuricleForm, error) {
	for _, control := range [...]struct {
		set                     *float64
		reference, lower, upper float64
	}{
		{&form.Height, .062, .058, .071},
		{&form.Width, .033, .030, .039},
		{&form.Projection, .018, .013, .024},
		{&form.BackTilt, .235, .14, .32},
		{&form.Asymmetry, 0, -.035, .035},
	} {
		if *control.set == 0 {
			*control.set = control.reference
		}
		if !between(*control.set, control.lower, control.upper) {
			return AuricleForm{}, fmt.Errorf("adult human: auricle dimensions or asymmetry outside range")
		}
	}
	return form, nil
}

func auricleSockets(stations []float64) [2]socket {
	bottom := sort.SearchFloat64s(stations, 1.539)
	top := sort.SearchFloat64s(stations, 1.558)
	return [2]socket{
		{70, 76, bottom, top, humanAround, 1},
		{humanAround - 76, humanAround - 70, bottom, top, humanAround, -1},
	}
}

const (
	auricleY = 1.547
	auricleZ = -.010
)

type auricle struct {
	side                              humanSide
	halfHeight, halfWidth, tilt, lift float64
}

func (side humanSide) auricle(form AuricleForm) auricle {
	scale := 1 + side.sign*form.Asymmetry
	return auricle{side: side, halfHeight: .5 * form.Height * scale,
		halfWidth: .5 * form.Width * scale, tilt: math.Tan(form.BackTilt),
		lift: form.Projection * scale}
}

type auricleRay struct {
	sine, cosine            float64
	root, lip, round, reach float64
}

// The head opening supplies the angles and inner radii. The same rays
// address both sides of the ear and the arc that rolls around the margin.
func (ear auricle) ray(root maths.Vec) auricleRay {
	y := root.Y - auricleY
	sine := y / ear.halfHeight
	cosine := (root.Z - auricleZ + ear.tilt*y) / ear.halfWidth
	radius := math.Hypot(sine, cosine)
	sine, cosine = sine/radius, cosine/radius
	outline := 1 + .11*sine - .11*bell((sine+.51)/.27) +
		.10*maths.Smooth(0, .91, -cosine)*bell((sine-.39)/.56)
	dy := ear.halfHeight * sine
	dz := ear.halfWidth*cosine - ear.tilt*dy
	round := .00145 / math.Hypot(dy, dz)
	reach := ear.lift * (.47 + .53*maths.Smooth(-.87, .47, sine)) *
		(.20 + .80*maths.Smooth(-.64, .73, -cosine))
	return auricleRay{sine: sine, cosine: cosine, root: radius,
		lip: outline - round, round: round, reach: reach}
}

// The rear annulus starts on the head rim and acquires its clearance
// gradually. Its shared outer ring turns onto the front of the pinna.
func (ear auricle) grow(model *humanMesh, boundary []int) {
	rays := make([]auricleRay, len(boundary))
	for i, index := range boundary {
		rays[i] = ear.ray(model.vertices[index].chart)
	}
	weight := fixedWeight("head")
	rim := boundary
	ring := func(profile func(auricleRay) (radius, depth float64)) {
		next := make([]int, len(rays))
		for i, ray := range rays {
			radius, depth := profile(ray)
			next[i] = model.headVertex(ear.point(ray, radius, depth), weight)
		}
		model.connect(rim, next)
		rim = next
	}
	const rearRows, rollRows, frontRows = 12, 10, 42
	for row := 1; row <= rearRows; row++ {
		share := float64(row) / rearRows
		ring(func(ray auricleRay) (float64, float64) {
			return mix(ray.root, ray.lip, share), 0
		})
	}
	for row := 1; row <= rollRows; row++ {
		sine, cosine := math.Sincos(math.Pi * float64(row) / rollRows)
		ring(func(ray auricleRay) (float64, float64) {
			return ray.lip + ray.round*sine, .5 * (1 - cosine) * ray.thickness(ray.lip)
		})
	}
	for row := 1; row < frontRows; row++ {
		share := 1 - float64(row)/frontRows
		ring(func(ray auricleRay) (float64, float64) {
			radius := ray.lip * share
			return radius, ray.thickness(radius)
		})
	}
	centre := auricleRay{lip: 1}
	model.cap(rim, model.headVertex(ear.point(centre, 0, centre.thickness(0)), weight))
}

func (ear auricle) point(ray auricleRay, radius, depth float64) maths.Vec {
	y := radius * ray.sine * ear.halfHeight
	z := radius*ray.cosine*ear.halfWidth - ear.tilt*y
	y, z = auricleY+y, auricleZ+z
	// On these lateral stations the skull profile has elliptical depth.
	// The lower lobule uses the same baseline as the rest of the pinna.
	skull := headSection(y)
	cosine := (2*z - skull.front + skull.back) / (skull.front + skull.back)
	wall := skull.w * math.Sqrt(1-cosine*cosine)
	gap := ray.reach * maths.Smooth(ray.root, ray.lip, radius)
	return ear.side.at(wall+gap+depth, y, z)
}

func (ray auricleRay) thickness(radius float64) float64 {
	u, v := radius*ray.cosine, radius*ray.sine
	helix := .00165 * bell((radius/ray.lip-.93)/.10) * maths.Smooth(-.89, -.45, v)
	concha := .00175 * bell((u-.06)/.32) * bell((v+.13)/.40)
	antihelix := .0019 * bell((u+.36-.24*v*v)/.14) * bell((v-.05)/.58)
	crus := .0016 * bell((u+.32-.53*v)/.13) * bell((v-.39)/.22)
	tragus := .0028 * bell((u-.44)/.15) * bell((v+.16)/.17)
	antitragus := .00145 * bell((u+.10)/.17) * bell((v+.44)/.14)
	lobule := .0019 * bell((u-.04)/.55) * bell((v+.75)/.21)
	meatus := .0011 * bell((u-.22)/.12) * bell((v+.24)/.12)
	return .00375 + helix - concha + antihelix + crus + tragus + antitragus + lobule - meatus
}
