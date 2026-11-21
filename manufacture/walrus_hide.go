package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The colours of the hide are reflectances chosen for each region of the
// body; none is sampled from a photograph.
var (
	walrusCinnamon    = maths.RGB(.30, .165, .115)
	walrusPale        = maths.RGB(.47, .33, .25)
	walrusFlipperSkin = maths.RGB(.20, .115, .085)
	walrusFlush       = maths.RGB(.56, .34, .28)
	walrusPadSkin     = maths.RGB(.50, .36, .29)
	walrusFoldSkin    = maths.RGB(.12, .05, .04)
	walrusScarSkin    = maths.RGB(.62, .50, .44)
	walrusHairDark    = maths.RGB(.10, .06, .045)
	walrusHairPale    = maths.RGB(.62, .50, .36)
	walrusFollicleDot = maths.RGB(.07, .035, .03)
)

// walrusScar is a thin healed wound: the curve where the hide crosses a
// slab of the given width through centre, as far as length from centre.
type walrusScar struct {
	centre, normal maths.Vec
	length, width  float64
}

// walrusScars are the scars, in pairs where a tusk raked the hide. Their
// places and sizes are chosen.
var walrusScars = []walrusScar{
	{maths.V(.72, .36, .10), maths.V(.5, .2, .84), .16, .0026},
	{maths.V(.72, .36, .10), maths.V(.5, .2, .84), .16, .0026},
	{maths.V(.55, .30, -.30), maths.V(.8, .1, -.6), .20, .0030},
	{maths.V(.30, .05, .43), maths.V(.2, .9, .4), .22, .0026},
	{maths.V(-.40, .20, -.40), maths.V(.3, .5, .8), .18, .0024},
	{maths.V(.90, .30, .25), maths.V(.6, .6, -.5), .14, .0024},
	{maths.V(-.90, .10, .43), maths.V(.9, .3, .3), .12, .0028},
}

// walrusScarOffset is how far the second scar of each pair lies from the
// first, along the first's normal, in metres.
const walrusScarOffset = .012

// walrusScarShare is how much of a scar's colour shows at p, from nought
// to one.
func walrusScarShare(p maths.Vec) float64 {
	share := 0.
	for i, scar := range walrusScars {
		offset := p.Sub(scar.centre)
		if offset.Len() > scar.length {
			continue
		}
		normal := scar.normal.Unit()
		distance := offset.Dot(normal)
		if i == 1 {
			distance -= walrusScarOffset
		}
		share = math.Max(share, 1-maths.Smooth(0, scar.width, math.Abs(distance)))
	}
	return share
}

// walrusMix is the light between two, from the first at nought to the
// second at one.
func walrusMix(first, second maths.Light, share float64) maths.Light {
	return maths.RGB(first.R+(second.R-first.R)*share,
		first.G+(second.G-first.G)*share, first.B+(second.B-first.B)*share)
}

// walrusHair is the short sparse hair at p: nought where the hide is bare,
// minus one for a dark hair, one for a pale hair.
func walrusHair(p maths.Vec) float64 {
	const (
		cell      = .011
		density   = .88
		tuftWidth = .0022
	)
	ix, iy, iz := int(math.Floor(p.X/cell)), int(math.Floor(p.Y/cell)),
		int(math.Floor(p.Z/cell))
	if walrusHash(ix, iy, iz, 6) < density {
		return 0
	}
	centre := maths.V((float64(ix)+walrusHash(ix, iy, iz, 7))*cell,
		(float64(iy)+walrusHash(ix, iy, iz, 8))*cell,
		(float64(iz)+walrusHash(ix, iy, iz, 9))*cell)
	if p.Sub(centre).Len() > tuftWidth {
		return 0
	}
	if walrusHash(ix, iy, iz, 10) < .5 {
		return -1
	}
	return 1
}

// walrusBody is the colour of the body by region before any detail: the
// cinnamon back and flanks, the paler belly, neck and shoulders, and the
// darker flippers, broken by slow mottling.
func walrusBody(p maths.Vec) maths.Light {
	const (
		mottleScale, mottleShare = 2.5, .85
		patchScale, patchShare   = 9., .22
		bellyHigh, bellyLow      = -.12, -.40
		neckStart, neckEnd       = .50, 1.00
		neckFade, neckGone       = 1.30, 1.45
		neckShare, bellyShare    = .55, .65
	)
	pale := walrusMix(walrusCinnamon, walrusPale, mottleShare*walrusNoise(p.Scale(mottleScale)))
	neck := maths.Smooth(neckStart, neckEnd, p.X) * (1 - maths.Smooth(neckFade, neckGone, p.X))
	belly := 1 - maths.Smooth(bellyLow, bellyHigh, p.Y)
	colour := walrusMix(walrusCinnamon, pale, .5)
	colour = walrusMix(colour, walrusPale, math.Max(neckShare*neck, bellyShare*belly))
	colour = walrusMix(colour, walrusFlipperSkin, walrusLimbShare(p))
	tone := 1 - patchShare/2 + patchShare*walrusNoise(p.Scale(patchScale))
	return maths.RGB(colour.R*tone, colour.G*tone, colour.B*tone)
}

// walrusHideTexture is the walrus hide as a texture: a colour for every
// point in the rest pose, by region. It reads the same creases and bosses
// the surface was cut with, so the colour lies in the folds that are really
// there. It adds scars, the follicle dots on the muzzle pad, and sparse
// short hair.
type walrusHideTexture struct{}

// At is the hide's reflectance at p.
func (walrusHideTexture) At(p maths.Vec) maths.Light {
	const (
		padStart, padTop, padBottom, padWidth = 1.58, .29, .05, .19
		padEdge                               = .06
		dotWidth, padShare                    = .0030, .75
		foldShare, bossShare, scarShare       = .55, .65, .85
		hairShare                             = .22
	)
	colour := walrusBody(p)
	colour = walrusMix(colour, walrusFlush, bossShare*walrusBoss(p))
	pad := maths.Smooth(padStart, padStart+padEdge, p.X) *
		maths.Smooth(padBottom, padBottom+padEdge, p.Y) *
		(1 - maths.Smooth(padTop, padTop+padEdge, p.Y)) *
		(1 - maths.Smooth(padWidth, padWidth+padEdge, math.Abs(p.Z)))
	colour = walrusMix(colour, walrusPadSkin, padShare*pad)
	if pad > .5 && walrusFollicleDistance(p.Y, p.Z) < dotWidth {
		colour = walrusMix(colour, walrusFollicleDot, 1)
	}
	colour = walrusMix(colour, walrusFoldSkin, foldShare*walrusCrease(p))
	colour = walrusMix(colour, walrusScarSkin, scarShare*walrusScarShare(p))
	switch hair := walrusHair(p); {
	case hair < 0:
		colour = walrusMix(colour, walrusHairDark, hairShare)
	case hair > 0:
		colour = walrusMix(colour, walrusHairPale, hairShare)
	}
	return colour
}

// walrusIvoryTexture is the colour of a tusk by how far down it a point
// lies: stained and darker where it comes out of the jaw, paler at the
// worn end, with fine lines round it at the growth rings.
type walrusIvoryTexture struct{}

// At is the ivory's reflectance at p.
func (walrusIvoryTexture) At(p maths.Vec) maths.Light {
	const (
		stainTop, stainBottom = .14, -.25
		ringsPerMetre         = 90.
		ringShare             = .06
	)
	stained, worn := maths.RGB(.52, .40, .24), maths.RGB(.80, .74, .60)
	down := maths.Smooth(stainBottom, stainTop, p.Y)
	colour := walrusMix(worn, stained, down)
	ring := ringShare * math.Sin(ringsPerMetre*p.Y)
	return maths.RGB(colour.R*(1+ring), colour.G*(1+ring), colour.B*(1+ring))
}
