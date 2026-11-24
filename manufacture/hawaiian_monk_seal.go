package manufacture

import "github.com/janearc/slayer/maths"

// The Hawaiian monk seal, Neomonachus schauinslandi, as a second form
// for the lofted maker: its own stations, its own length and a plain
// coat. It is drawn over the harbor seal's skeleton, which its outline
// holds.

// monkSealScale is the monk seal's length over the rest space's: 2.13
// m, seven feet, the top of "6 to 7 feet" (NOAA Fisheries, Hawaiian
// monk seal species page), over 1.75 m.
const monkSealScale = 2.13 / sealLength

// monkSealAxillary is the monk seal's mean radius behind the fore
// flippers in the rest space, in metres. No girth of a monk seal was
// found on a page that opens, so it is worked from weight: with this
// radius the outline, scaled to 2.13 m, holds about 0.22 cubic metres,
// 226 kg of seawater, the middle of "400 to 600 pounds" (the same
// page). The volume was worked by hand as cones between the sites.
const monkSealAxillary = .189

// monkSealOutline is the monk seal's outline in the rest space. The
// eight named sites are the Weddell seal's, a seal of the monk seal's
// own subfamily, each with its mean radius, the neck and the ears a
// little over; the head is flatter and broader than the harbor seal's.
// Widths over heights, centre heights and the muzzle and tail stations
// are picked.
var monkSealOutline = defaultPinniped("hawaiian-monk-seal").sealOutline()

// monkSealPelt is the monk seal's coat, with no marks: "dark gray to
// brown fur on their back, and light gray to yellowish brown fur on
// their belly" (NOAA Fisheries, Hawaiian monk seal species page). The
// colours themselves are picked.
var monkSealPelt = sealPelt{
	back:    maths.RGB(.080, .074, .066),
	belly:   maths.RGB(.380, .340, .260),
	flipper: maths.RGB(.070, .064, .058),
	pad:     maths.RGB(.022, .020, .019),
}

// monkSealForm is the Hawaiian monk seal.
var monkSealForm = sealForm{profile: defaultPinniped("hawaiian-monk-seal"), outline: monkSealOutline,
	source: sealWeddellSource, axillary: monkSealAxillary,
	scale: monkSealScale, pelt: monkSealPelt}

// sealBasking is a monk seal asleep on a beach: nearly flat, the head
// a little raised, the fore flippers out on the sand. Angles picked.
var sealBasking = sealLoftedKind{form: monkSealForm, rests: true,
	wet: .2, lean: .05,
	pose: SealRigPose{Yaw: -.08, Pitch: -.22, HeadPitch: .22,
		Fore: [2]float64{.35, .35}, Hind: [2]float64{.6, .6}}}
