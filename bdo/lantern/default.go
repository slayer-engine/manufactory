package lantern

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// the plain lantern's numbers: a star of one unit in three rings of six
// panels, lightly worn, with two gentle beams. They make a lantern that
// draws and are no one's lantern in particular; a lantern that is
// someone's is made from that someone's values.
const (
	plainRadius     = 1
	plainKelvin     = 5800
	plainGreen      = 40
	plainOrbits     = 3
	plainPanels     = 6
	plainTurn       = time.Minute
	plainWide       = 0.4
	plainSpread     = 1
	plainWear       = 0.2
	plainGlass      = 1.5
	plainGlare      = 4
	plainBeamWidth  = 10
	plainBeamSoft   = 5
	plainBeamTilt   = 30
	plainBeamCone   = 10
	plainBeamSpin   = 4 * time.Second
	plainBeamPrece  = 10 * time.Second
	plainAxisUp     = 1
	plainBrightMost = 4
	plainKelvinLow  = 2000
	plainKelvinHigh = 40000
	plainBreathLow  = 0.25
	plainBreathHigh = 2
	plainPhaseMost  = 100
	plainWidthMost  = 60
	plainConeMost   = 90
	plainGlareMost  = 100
	plainBandLow    = 0.1
	plainBandHigh   = 2
)

// Default is a valid lantern that is no one's: it draws, and its numbers
// are plain. Zero values that mean the lantern's own are left zero.
func Default() Design {
	return Design{Beamed: Beamed{Radius: plainRadius, Kelvin: plainKelvin,
		Green: plainGreen, Orbits: plainOrbits, Panels: plainPanels,
		Turn: plainTurn, Wide: plainWide, Spread: plainSpread,
		Wear: plainWear, Glass: plainGlass, Glare: plainGlare,
		Axis: maths.V(0, plainAxisUp, 0),
		Beams: Beams{Width: plainBeamWidth, Soft: plainBeamSoft,
			Tilt: plainBeamTilt, Cone: plainBeamCone, Spin: plainBeamSpin,
			Precess: plainBeamPrece}},
		Channels: plainChannels()}
}

// plainChannels are the channels a played lantern cannot do without,
// each at a plain range and resting where the plain lantern is drawn.
func plainChannels() []ChannelSpec {
	const (
		times  = "times"
		degree = "degree"
		turns  = "turns"
	)
	return []ChannelSpec{
		{Name: starBrightness, Unit: times, Most: plainBrightMost,
			Rest: "1", Says: "the star's light and glow, as a share"},
		{Name: starKelvin, Unit: "K", Least: plainKelvinLow,
			Most: plainKelvinHigh, Rest: "kelvin",
			Says: "the star's temperature"},
		{Name: starBreath, Unit: times, Least: plainBreathLow,
			Most: plainBreathHigh, Rest: "1",
			Says: "the star's radius, as a share"},
		{Name: beamBrightness, Unit: times, Most: plainBrightMost,
			Rest: "1", Says: "both beams' light, as a share"},
		{Name: beamWidth, Unit: degree, Most: plainWidthMost,
			Rest: "beam-width", Says: "a beam's width off its pole"},
		{Name: beamCone, Unit: degree, Most: plainConeMost,
			Rest: "beam-cone", Says: "the spin axis's lean"},
		{Name: beamSpin, Unit: turns, Least: -plainPhaseMost,
			Most: plainPhaseMost, Rest: "0",
			Says: "turns added to the beams' spin"},
		{Name: beamPrecess, Unit: turns, Least: -plainPhaseMost,
			Most: plainPhaseMost, Rest: "0",
			Says: "turns added to the precession"},
		{Name: glare, Unit: times, Most: plainGlareMost, Rest: "glare",
			Says: "how much brighter along a beam"},
		{Name: tumble, Unit: turns, Least: -plainPhaseMost,
			Most: plainPhaseMost, Rest: "0", Shell: true,
			Says: "turns added to a shell's tumble"},
		{Name: breath, Unit: times, Least: plainBreathLow,
			Most: plainBreathHigh, Rest: "1", Shell: true,
			Says: "a shell's size, as a share"},
		{Name: band, Unit: times, Least: plainBandLow,
			Most: plainBandHigh, Rest: "1", Shell: true,
			Says: "a shell's width, as a share"},
		{Name: open, Unit: "share", Most: 1, Rest: "0.1", Shell: true,
			Says: "how much of each panel's length is open"},
	}
}
