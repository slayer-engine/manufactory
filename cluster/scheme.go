// Package cluster is instruments for the insides of vehicles: gauges,
// clocks and the panels they sit in. Its packages are the mechanical
// side. Package signal is what a gauge reads, package scale is how it
// reads it, package joint is how its parts move, and package clock is
// a clock as signals. What lights up, such as a segment display, is
// ninjafilm's package display, which the objects made here carry.
//
// This package holds what an instrument's parts share: its colours.
package cluster

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/swatches"
)

// ErrCluster is an instrument that cannot be made: a colour role its
// scheme has not, a colour that cannot be read. The error says which.
var ErrCluster = errors.New("cluster")

// The colour roles every scheme is expected to give. A scheme may give
// any others as well; an instrument asks for roles by name.
const (
	RoleFace    = "face"    // the dial's ground
	RoleInk     = "ink"     // ticks and numerals
	RoleNeedle  = "needle"  // hands and pointers
	RoleBezel   = "bezel"   // the case's rim
	RoleNormal  = "normal"  // a band where all is well
	RoleCaution = "caution" // a band to watch
	RoleDanger  = "danger"  // a band to stay out of
	RoleLit     = "lit"     // a lit segment
	RoleUnlit   = "unlit"   // a segment that is not lit
	RoleGlow    = "glow"    // light a part gives of its own
)

// Scheme is an instrument's colours, by role. A colour is written as
// the name of a swatch in scrith's paint box, or as a hash and six
// hexadecimal digits, two each for red, green and blue as a screen
// shows them: "#ff6a00". An instrument names roles and never colours,
// so the same instrument in another scheme is the same instrument in
// other colours.
type Scheme struct {
	Name  string            `yaml:"name,omitempty"`
	Roles map[string]string `yaml:"roles,omitempty"`
}

// Validate is nil when the scheme has a name and every role's colour
// can be read.
func (scheme Scheme) Validate() error {
	if scheme.Name == "" {
		return fmt.Errorf("%w: the scheme has no name", ErrCluster)
	}
	for _, role := range slices.Sorted(maps.Keys(scheme.Roles)) {
		if _, err := scheme.Light(role); err != nil {
			return err
		}
	}
	return nil
}

// Light is a role's colour as linear light, each part from nought to
// one for a colour written in digits; a swatch may be brighter. Digits
// are a screen's colour and are made linear by the sRGB curve. It is
// an ErrCluster when the scheme has no such role, or its colour is
// neither a swatch that is there nor well written.
func (scheme Scheme) Light(role string) (maths.Light, error) {
	colour, ok := scheme.Roles[role]
	if !ok {
		return maths.Light{}, fmt.Errorf("%w: scheme %q has no role %q",
			ErrCluster, scheme.Name, role)
	}
	if strings.HasPrefix(colour, hashSign) {
		return digitsLight(role, colour)
	}
	found, ok := swatches.Named(colour)
	if !ok {
		return maths.Light{}, fmt.Errorf(
			"%w: role %q is %q, no swatch and not hex digits",
			ErrCluster, role, colour)
	}
	return swatches.Light(found), nil
}

// Has is whether the scheme gives every one of the roles asked, and
// the first it lacks when it does not.
func (scheme Scheme) Has(roles ...string) (missing string, ok bool) {
	for _, role := range roles {
		if _, found := scheme.Roles[role]; !found {
			return role, false
		}
	}
	return "", true
}

// With is the scheme with some roles changed or added, under a new
// name, leaving the scheme it came from as it was.
func (scheme Scheme) With(name string, roles map[string]string) Scheme {
	merged := make(map[string]string, len(scheme.Roles)+len(roles))
	maps.Copy(merged, scheme.Roles)
	maps.Copy(merged, roles)
	return Scheme{Name: name, Roles: merged}
}

// The numbers a colour written in digits is read by.
const (
	hashSign   = "#"     // defined: what a colour in digits begins with
	hexDigits  = 6       // defined: two digits each for red, green, blue
	hexBase    = 16      // defined: the base of hexadecimal
	byteBits   = 8       // defined: bits in a byte
	byteMask   = 0xff    // defined: the eight bits of one part
	byteTop    = 255.0   // defined: the largest value of a byte
	curveToe   = 0.04045 // defined: the sRGB curve is straight up to this
	toeSlope   = 12.92   // defined: the sRGB curve's slope in its toe
	curveShift = 0.055   // defined: the sRGB curve's offset
	curveScale = 1.055   // defined: one plus the sRGB curve's offset
	curvePower = 2.4     // defined: the sRGB curve's exponent
)

// digitsLight is the linear light of a colour written as a hash and six
// hexadecimal digits, for the role named, or an ErrCluster.
func digitsLight(role, colour string) (maths.Light, error) {
	digits := strings.TrimPrefix(colour, hashSign)
	value, err := strconv.ParseUint(digits, hexBase, 32)
	if len(digits) != hexDigits || err != nil {
		return maths.Light{}, fmt.Errorf(
			"%w: role %q is %q, not a hash and six hex digits",
			ErrCluster, role, colour)
	}
	part := func(shift uint) float64 {
		return linear(float64(value>>shift&byteMask) / byteTop)
	}
	return maths.RGB(part(2*byteBits), part(byteBits), part(0)), nil
}

// linear is a screen value from nought to one made linear by the sRGB
// curve.
func linear(screen float64) float64 {
	if screen <= curveToe {
		return screen / toeSlope
	}
	return math.Pow((screen+curveShift)/curveScale, curvePower)
}
