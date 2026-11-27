package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type skinAbsorption struct{ melanin, blood float64 }

// adultSkinRegions follows the native chart in canonical metres. The broad
// patches overlap smoothly across the same skin used by every pose.
func adultSkinRegions(rest maths.Vec, complexion float64) (skinAbsorption, float64) {
	x, y, z := math.Abs(rest.X), rest.Y, rest.Z
	face := maths.Smooth(.034, .075, z)
	cheek := face * bell((x-.046)/.028) * bell((y-1.537)/.022)
	nose := face * bell(x/.028) * bell((y-1.548)/.026)
	forehead := face * bell(x/.058) * bell((y-1.607)/.031)
	ear := bell((x-.077)/.019) * bell((y-1.548)/.037) * bell((z+.017)/.025)

	side := humanSides[0]
	elbow, wrist, knee := side.elbow(), side.wrist(), side.knee()
	arms := maths.Smooth(.162, .198, x) * maths.Smooth(.760, .913, y) *
		(1 - maths.Smooth(1.275, 1.375, y))
	axis := limbAxisAt(y, side.shoulder(), elbow, wrist)
	outer := arms * maths.Smooth(-.005, .029, x-axis.X)
	inner := arms * (1 - maths.Smooth(-.024, .001, x-axis.X))
	elbowTip := arms * bell((y-elbow.Y)/.034) * (1 - maths.Smooth(-.054, -.030, z))
	kneecap := bell((y-knee.Y)/.058) * bell((x-knee.X)/.060) * maths.Smooth(.012, .041, z)

	hand := maths.Smooth(.197, .228, x) * (1 - maths.Smooth(.789, .831, y))
	palm := hand * (1 - maths.Smooth(.247, .260, x)) * maths.Smooth(.615, .664, y)
	knuckles := hand * maths.Smooth(.256, .276, x) * bell((y-.749)/.026)
	arch := .006 * bell((z-.055)/.040)
	sole := (1 - maths.Smooth(.010+arch, .028+arch, y)) *
		maths.Smooth(.023, .057, x) * (1 - maths.Smooth(.141, .164, x))
	glabrous := max(palm, sole)

	// Picked regional shifts in optical density. Reduced palmar and plantar
	// absorption depends on the overall complexion.
	lightening := .026 + .34*complexion + .20*complexion*complexion
	return skinAbsorption{
		melanin: (.050+.042*complexion)*(forehead+outer) - .040*inner +
			.063*elbowTip + .054*kneecap + .044*knuckles - lightening*glabrous,
		blood: .18*cheek + .12*nose + .20*ear + .05*knuckles + .08*glabrous,
	}, glabrous
}
