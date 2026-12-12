package manufacture

import (
	"context"
	"fmt"
	"math"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/thing"
)

type warpKnotSpec struct {
	At      [3]float64 `yaml:"at"`
	Tangent [3]float64 `yaml:"tangent"`
}

type warpGrooveSpec struct {
	U0      float64 `yaml:"u0"`
	V0      float64 `yaml:"v0"`
	U1      float64 `yaml:"u1"`
	V1      float64 `yaml:"v1"`
	Width   float64 `yaml:"width"`
	Depth   float64 `yaml:"depth"`
	Bevel   float64 `yaml:"bevel"`
	Feature string  `yaml:"feature"`
}

type warpSlotArraySpec struct {
	StartU0 float64 `yaml:"start-u0"`
	StartV0 float64 `yaml:"start-v0"`
	StartU1 float64 `yaml:"start-u1"`
	StartV1 float64 `yaml:"start-v1"`
	StepU   float64 `yaml:"step-u"`
	StepV   float64 `yaml:"step-v"`
	Count   int     `yaml:"count"`
	Width   float64 `yaml:"width"`
	Depth   float64 `yaml:"depth"`
	Bevel   float64 `yaml:"bevel"`
	Feature string  `yaml:"feature"`
}

type warpCoonsSpec struct {
	South      []warpKnotSpec      `yaml:"south"`
	North      []warpKnotSpec      `yaml:"north"`
	West       []warpKnotSpec      `yaml:"west"`
	East       []warpKnotSpec      `yaml:"east"`
	Thickness  float64             `yaml:"thickness"`
	Direction  string              `yaml:"direction"`
	Grooves    []warpGrooveSpec    `yaml:"grooves"`
	SlotArrays []warpSlotArraySpec `yaml:"slot-arrays"`
}

type warpCombineSpec struct {
	Op               string         `yaml:"op"`
	Shape            string         `yaml:"shape"`
	Mirror           bool           `yaml:"mirror"`
	Start            [3]float64     `yaml:"start"`
	End              [3]float64     `yaml:"end"`
	Up               [3]float64     `yaml:"up"`
	Radius           float64        `yaml:"radius"`
	StartRadius      float64        `yaml:"start-radius"`
	EndRadius        float64        `yaml:"end-radius"`
	InnerStartRadius float64        `yaml:"inner-start-radius"`
	InnerEndRadius   float64        `yaml:"inner-end-radius"`
	OpenEnds         bool           `yaml:"open-ends"`
	Knots            []warpKnotSpec `yaml:"knots"`
	StartProfile     [3]float64     `yaml:"start-profile"`
	EndProfile       [3]float64     `yaml:"end-profile"`
	TwistDeg         float64        `yaml:"twist-deg"`
	StartRake        [3]float64     `yaml:"start-rake"`
	EndRake          [3]float64     `yaml:"end-rake"`
	Coons            *warpCoonsSpec `yaml:"coons"`
	SmoothRadius     float64        `yaml:"smooth-radius"`
	Feature          string         `yaml:"feature"`
}

type warpCutSpec struct {
	Shape            string         `yaml:"shape"`
	Mirror           bool           `yaml:"mirror"`
	Start            [3]float64     `yaml:"start"`
	End              [3]float64     `yaml:"end"`
	Up               [3]float64     `yaml:"up"`
	Radius           float64        `yaml:"radius"`
	StartRadius      float64        `yaml:"start-radius"`
	EndRadius        float64        `yaml:"end-radius"`
	InnerStartRadius float64        `yaml:"inner-start-radius"`
	InnerEndRadius   float64        `yaml:"inner-end-radius"`
	OpenEnds         bool           `yaml:"open-ends"`
	Knots            []warpKnotSpec `yaml:"knots"`
	StartProfile     [3]float64     `yaml:"start-profile"`
	EndProfile       [3]float64     `yaml:"end-profile"`
	TwistDeg         float64        `yaml:"twist-deg"`
	StartRake        [3]float64     `yaml:"start-rake"`
	EndRake          [3]float64     `yaml:"end-rake"`
	Coons            *warpCoonsSpec `yaml:"coons"`
	SmoothRadius     float64        `yaml:"smooth-radius"`
	Feature          string         `yaml:"feature"`
}

// isWarpShape reports whether shapeName uses the checked Scrith Warp pipeline.
func isWarpShape(shapeName string) bool {
	switch shapeName {
	case "warp-tube", "warp-sweep", "warp-profile", "warp-coons", "warp-wheel":
		return true
	default:
		return false
	}
}

// warpUp returns the authored up vector or a safe orthogonal fallback for axis.
func warpUp(authored [3]float64, axis maths.Vec, hand float64) maths.Vec {
	if authored != ([3]float64{}) {
		return maths.V(authored[0]*hand, authored[1], authored[2])
	}
	unit := axis.Unit()
	if math.Abs(unit.Dot(maths.Up)) > 0.9 {
		return maths.ZAxis
	}
	return maths.Up
}

// buildWarpCurve constructs a checked Hermite warp.Curve from YAML knots.
func buildWarpCurve(raw []warpKnotSpec, up [3]float64, hand float64) (*warp.Curve, error) {
	if len(raw) < 2 {
		return nil, fmt.Errorf("warp curve requires at least 2 knots")
	}
	knots := make([]warp.Knot, len(raw))
	for i, k := range raw {
		if !vehicleValues(k.At[:], 10000) || !vehicleValues(k.Tangent[:], 10000) {
			return nil, fmt.Errorf("invalid knot %d", i+1)
		}
		knots[i] = warp.Knot{
			Point:   maths.V(k.At[0]*hand, k.At[1], k.At[2]),
			Tangent: maths.V(k.Tangent[0]*hand, k.Tangent[1], k.Tangent[2]),
		}
	}
	return warp.NewCurve(knots, warpUp(up, knots[0].Tangent, hand))
}

// buildWarpSolid constructs the checked warp.Solid for a vehicle part at hand (+1/-1),
// applying any declared combine (union/smooth-union/intersect) operations before
// boolean subtract cuts.
func buildWarpSolid(spec vehiclePartSpec, hand float64) (warp.Solid, error) {
	base, err := buildWarpPrimitive(spec, hand)
	if err != nil {
		return nil, err
	}
	for i, comb := range spec.Combine {
		hands := []float64{hand}
		if comb.Mirror {
			hands = []float64{hand, -hand}
		}
		for _, h := range hands {
			partSpec := vehiclePartSpec{
				Name:             comb.Feature,
				Shape:            comb.Shape,
				Start:            comb.Start,
				End:              comb.End,
				Up:               comb.Up,
				Radius:           comb.Radius,
				StartRadius:      comb.StartRadius,
				EndRadius:        comb.EndRadius,
				InnerStartRadius: comb.InnerStartRadius,
				InnerEndRadius:   comb.InnerEndRadius,
				OpenEnds:         comb.OpenEnds,
				Knots:            comb.Knots,
				StartProfile:     comb.StartProfile,
				EndProfile:       comb.EndProfile,
				TwistDeg:         comb.TwistDeg,
				StartRake:        comb.StartRake,
				EndRake:          comb.EndRake,
				Coons:            comb.Coons,
			}
			if partSpec.Name == "" {
				partSpec.Name = spec.Name
			}
			if partSpec.Shape == "" {
				partSpec.Shape = "warp-tube"
			}
			other, oerr := buildWarpPrimitive(partSpec, h)
			if oerr != nil {
				return nil, fmt.Errorf("combine %d: %w", i+1, oerr)
			}
			op := comb.Op
			if op == "" {
				if comb.SmoothRadius > 0 {
					op = "smooth-union"
				} else {
					op = "union"
				}
			}
			switch op {
			case "union":
				base, err = warp.NewUnion(base, other)
			case "smooth-union":
				base, err = warp.NewSmoothUnion(base, other, comb.SmoothRadius)
			case "intersect":
				base, err = warp.NewIntersection(base, other)
			case "smooth-intersect":
				base, err = warp.NewSmoothIntersection(base, other, comb.SmoothRadius)
			default:
				return nil, fmt.Errorf("combine %d: unsupported op %q", i+1, op)
			}
			if err != nil {
				return nil, fmt.Errorf("combine %d: %w", i+1, err)
			}
		}
	}
	for i, cut := range spec.Subtract {
		hands := []float64{hand}
		if cut.Mirror {
			hands = []float64{hand, -hand}
		}
		for _, h := range hands {
			tool, terr := buildWarpCutter(cut, h)
			if terr != nil {
				return nil, fmt.Errorf("subtract %d: %w", i+1, terr)
			}
			feat := warp.Feature(cut.Feature)
			if cut.SmoothRadius > 0 {
				base, err = warp.NewSmoothDifference(base, tool, cut.SmoothRadius, feat)
			} else {
				base, err = warp.NewDifference(base, tool, feat)
			}
			if err != nil {
				return nil, fmt.Errorf("subtract %d: %w", i+1, err)
			}
		}
	}
	return base, nil
}

// buildWarpPrimitive builds a single base Warp primitive (tube, sweep, profile, or coons).
func buildWarpPrimitive(spec vehiclePartSpec, hand float64) (warp.Solid, error) {
	switch spec.Shape {
	case "warp-tube":
		start := maths.V(spec.Start[0]*hand, spec.Start[1], spec.Start[2])
		end := maths.V(spec.End[0]*hand, spec.End[1], spec.End[2])
		ends := warp.ClosedEnds
		if spec.OpenEnds {
			ends = warp.OpenEnds
		}
		return warp.NewTube(warp.TubeSpec{
			Start:            start,
			End:              end,
			Up:               warpUp(spec.Up, end.Sub(start), hand),
			StartRadius:      spec.StartRadius,
			EndRadius:        spec.EndRadius,
			InnerStartRadius: spec.InnerStartRadius,
			InnerEndRadius:   spec.InnerEndRadius,
			Ends:             ends,
			OuterFeature:     warp.Feature(spec.Name),
		})
	case "warp-sweep":
		curve, cerr := buildWarpCurve(spec.Knots, spec.Up, hand)
		if cerr != nil {
			return nil, cerr
		}
		ends := warp.ClosedEnds
		if spec.OpenEnds {
			ends = warp.OpenEnds
		}
		return warp.NewSweep(warp.SweepSpec{
			Curve:        curve,
			OuterRadius:  spec.Radius,
			InnerRadius:  spec.InnerStartRadius,
			Ends:         ends,
			OuterFeature: warp.Feature(spec.Name),
		})
	case "warp-profile":
		curve, cerr := buildWarpCurve(spec.Knots, spec.Up, hand)
		if cerr != nil {
			return nil, cerr
		}
		startRake := maths.V(spec.StartRake[0]*hand, spec.StartRake[1], spec.StartRake[2])
		endRake := maths.V(spec.EndRake[0]*hand, spec.EndRake[1], spec.EndRake[2])
		return warp.NewProfileSweep(warp.ProfileSweepSpec{
			Curve: curve,
			StartProfile: warp.RoundedRect{
				HalfWidth:    spec.StartProfile[0],
				HalfHeight:   spec.StartProfile[1],
				CornerRadius: spec.StartProfile[2],
			},
			EndProfile: warp.RoundedRect{
				HalfWidth:    spec.EndProfile[0],
				HalfHeight:   spec.EndProfile[1],
				CornerRadius: spec.EndProfile[2],
			},
			Twist:        spec.TwistDeg * maths.Degree * hand,
			StartRake:    startRake,
			EndRake:      endRake,
			OuterFeature: warp.Feature(spec.Name),
		})
	case "warp-coons":
		return buildWarpCoons(spec, hand)
	default:
		return nil, fmt.Errorf("unsupported warp shape %q", spec.Shape)
	}
}

// buildWarpCoons builds a checked bilinear Coons shell, reversing U on mirrored
// copies so the right-hand outward normal Su x Sv stays outward-facing.
func buildWarpCoons(spec vehiclePartSpec, hand float64) (*warp.CoonsShell, error) {
	c := spec.Coons
	if c == nil {
		return nil, fmt.Errorf("warp-coons requires a coons block")
	}
	southKnots, northKnots := c.South, c.North
	westKnots, eastKnots := c.West, c.East
	if hand < 0 {
		// Reflection across X flips handedness; swapping West/East and reversing
		// South/North restores outward Su x Sv orientation identically.
		southKnots = reverseKnots(c.South)
		northKnots = reverseKnots(c.North)
		westKnots, eastKnots = c.East, c.West
	}
	south, err := buildWarpCurve(southKnots, [3]float64{}, hand)
	if err != nil {
		return nil, fmt.Errorf("coons south: %w", err)
	}
	north, err := buildWarpCurve(northKnots, [3]float64{}, hand)
	if err != nil {
		return nil, fmt.Errorf("coons north: %w", err)
	}
	west, err := buildWarpCurve(westKnots, [3]float64{}, hand)
	if err != nil {
		return nil, fmt.Errorf("coons west: %w", err)
	}
	east, err := buildWarpCurve(eastKnots, [3]float64{}, hand)
	if err != nil {
		return nil, fmt.Errorf("coons east: %w", err)
	}

	dir := warp.ShellInward
	switch c.Direction {
	case "", "inward":
		dir = warp.ShellInward
	case "outward":
		dir = warp.ShellOutward
	case "centered":
		dir = warp.ShellCentered
	default:
		return nil, fmt.Errorf("unknown coons direction %q", c.Direction)
	}

	var grooves []warp.Groove
	for _, g := range c.Grooves {
		u0, u1 := g.U0, g.U1
		if hand < 0 {
			u0, u1 = 1-u0, 1-u1
		}
		grooves = append(grooves, warp.Groove{
			U0: u0, V0: g.V0, U1: u1, V1: g.V1,
			Width: g.Width, Depth: g.Depth, Bevel: g.Bevel,
			Feature: warp.Feature(g.Feature),
		})
	}
	for _, sa := range c.SlotArrays {
		u0, u1, stepU := sa.StartU0, sa.StartU1, sa.StepU
		if hand < 0 {
			u0, u1, stepU = 1-u0, 1-u1, -stepU
		}
		slots, serr := warp.SlotArray(warp.SlotArraySpec{
			StartU0: u0, StartV0: sa.StartV0,
			StartU1: u1, StartV1: sa.StartV1,
			StepU: stepU, StepV: sa.StepV,
			Count: sa.Count, Width: sa.Width, Depth: sa.Depth, Bevel: sa.Bevel,
			Feature: warp.Feature(sa.Feature),
		})
		if serr != nil {
			return nil, serr
		}
		grooves = append(grooves, slots...)
	}

	return warp.NewCoonsShell(warp.CoonsShellSpec{
		South:        south,
		North:        north,
		West:         west,
		East:         east,
		Thickness:    c.Thickness,
		Direction:    dir,
		Grooves:      grooves,
		OuterFeature: warp.Feature(spec.Name),
	})
}

// reverseKnots reverses curve parameterization u -> 1 - u (negating tangents).
func reverseKnots(knots []warpKnotSpec) []warpKnotSpec {
	out := make([]warpKnotSpec, len(knots))
	for i := range knots {
		src := knots[len(knots)-1-i]
		out[i] = warpKnotSpec{
			At:      src.At,
			Tangent: [3]float64{-src.Tangent[0], -src.Tangent[1], -src.Tangent[2]},
		}
	}
	return out
}

// buildWarpCutter builds one boolean subtraction tool (tube, sweep, profile, or coons).
func buildWarpCutter(cut warpCutSpec, hand float64) (warp.Solid, error) {
	shape := cut.Shape
	if shape == "" {
		shape = "warp-tube"
	}
	return buildWarpPrimitive(vehiclePartSpec{
		Name:             cut.Feature,
		Shape:            shape,
		Start:            cut.Start,
		End:              cut.End,
		Up:               cut.Up,
		Radius:           cut.Radius,
		StartRadius:      cut.StartRadius,
		EndRadius:        cut.EndRadius,
		InnerStartRadius: cut.InnerStartRadius,
		InnerEndRadius:   cut.InnerEndRadius,
		OpenEnds:         cut.OpenEnds,
		Knots:            cut.Knots,
		StartProfile:     cut.StartProfile,
		EndProfile:       cut.EndProfile,
		TwistDeg:         cut.TwistDeg,
		StartRake:        cut.StartRake,
		EndRake:          cut.EndRake,
		Coons:            cut.Coons,
	}, hand)
}

// warpWheel builds a checked, handed multi-component wheel+brake assembly
// (rubber tyre + stepped alloy barrel + inboard ventilated brake disc/hat +
// recessed hub/lug studs + concave tapered spokes), verifying with
// warp.CheckEnvelope that every wheel/spoke/hub solid stays strictly inside
// the nominal tire sidewall envelope [-width/2, +width/2].
func (b *showcaseBuild) warpWheel(role slot, radius, width, dish, rate float64,
	spokes int, outboardSign float64) {
	if dish == 0 {
		dish = width * 0.16
	}
	w, r := width/2, radius
	bore := r * 0.72
	// Local frame: +X is outboard (outboardSign = +1 on right side, -1 on left side).
	out := outboardSign
	if out == 0 {
		out = 1
	}
	// Tyre profile revolves around local Z in rotor, then maps onto X axis via Y-rotation.
	tyreFrame := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.YAxis, math.Pi/2), 1)
	b.moving(tyreFrame, rate, func(rotor *showcaseBuild) {
		rotor.axialAt(maths.Vec{}, showcaseRubber,
			[2]float64{bore, -w}, [2]float64{r * .93, -w}, [2]float64{r, -w * .66},
			[2]float64{r, w * .66}, [2]float64{r * .93, w}, [2]float64{bore, w})
	})

	// All turned alloy, brake, hub, and spoke parts live in wheel-local space
	// (axis = X, strictly bounded inside [-w, +w] x [-r, +r] x [-r, +r]).
	envelope := maths.NewBox(maths.V(-w, -r, -r), maths.V(w, r, r))
	addChecked := func(solid warp.Solid, mat slot) {
		if b.trouble != nil {
			return
		}
		if err := warp.CheckEnvelope(solid, envelope); err != nil {
			b.trouble = fmt.Errorf("warp-wheel envelope check: %w", err)
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape:    solid,
			Material: b.object.dressed[mat],
			Motion:   thing.Still(maths.Local()),
		})
	}

	// Stepped outer rim lip + inner barrel (open hollow warp.Tube, zero axial bloat).
	barrel, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(-w*0.92, 0, 0),
		End:              maths.V(w*0.92, 0, 0),
		Up:               maths.Up,
		StartRadius:      bore * 1.02,
		InnerStartRadius: bore * 0.89,
		Ends:             warp.OpenEnds,
		OuterFeature:     "rim-barrel",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(barrel, role)

	// Stepped outboard lip accent ring.
	lip, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(out*(w*0.72), 0, 0),
		End:              maths.V(out*(w*0.94), 0, 0),
		Up:               maths.Up,
		StartRadius:      bore * 1.03,
		InnerStartRadius: bore * 0.93,
		Ends:             warp.OpenEnds,
		OuterFeature:     "rim-lip",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(lip, showcaseMetal)

	// Inboard ventilated brake rotor + dark hat + caliper (handed strictly inboard).
	rotorX0 := -out * (w * 0.52)
	rotorX1 := -out * (w * 0.36)
	disc, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(rotorX0, 0, 0),
		End:              maths.V(rotorX1, 0, 0),
		Up:               maths.Up,
		StartRadius:      r * 0.56,
		InnerStartRadius: r * 0.32,
		Ends:             warp.OpenEnds,
		OuterFeature:     "brake-rotor",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(disc, showcaseMetal)

	hat, err := warp.NewTube(warp.TubeSpec{
		Start:        maths.V(-out*(w*0.58), 0, 0),
		End:          maths.V(-out*(w*0.18), 0, 0),
		Up:           maths.Up,
		StartRadius:  r * 0.33,
		Ends:         warp.ClosedEnds,
		OuterFeature: "brake-hat",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(hat, showcaseDark)

	// Recessed center hub + center cap (strictly inboard of sidewall by dish).
	hubFaceX := out * math.Max(0, w*0.86-dish)
	hub, err := warp.NewTube(warp.TubeSpec{
		Start:        maths.V(-out*(w*0.20), 0, 0),
		End:          maths.V(hubFaceX, 0, 0),
		Up:           maths.Up,
		StartRadius:  r * 0.25,
		EndRadius:    r * 0.22,
		Ends:         warp.ClosedEnds,
		OuterFeature: "wheel-hub",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(hub, role)

	capPiece, err := warp.NewTube(warp.TubeSpec{
		Start:        maths.V(hubFaceX-out*0.004, 0, 0),
		End:          maths.V(hubFaceX+out*0.008, 0, 0),
		Up:           maths.Up,
		StartRadius:  r * 0.11,
		Ends:         warp.ClosedEnds,
		OuterFeature: "center-cap",
	})
	if err != nil {
		b.trouble = err
		return
	}
	addChecked(capPiece, showcaseDark)

	// Concave tapered flat-faced forged star blades (ProfileSweep) + recessed lug studs.
	spokeOutX := out * (w * 0.72)
	spokeHubX := hubFaceX - out*0.008
	bladeHalfW0 := r * 0.165 / math.Sqrt(float64(spokes))
	bladeHalfW1 := bladeHalfW0 * 0.68
	bladeHalfD0 := math.Min(w*0.11, 0.011)
	bladeHalfD1 := math.Min(w*0.09, 0.009)
	bladeR0 := math.Min(bladeHalfD0*0.45, bladeHalfW0*0.35)
	bladeR1 := math.Min(bladeHalfD1*0.45, bladeHalfW1*0.35)
	for i := range spokes {
		angle := fullTurn * float64(i) / float64(spokes)
		sinA, cosA := math.Sincos(angle)
		radial := maths.V(0, cosA, sinA)
		p0 := radial.Scale(r * 0.19).Add(maths.V(spokeHubX, 0, 0))
		p1 := radial.Scale(bore * 0.92).Add(maths.V(spokeOutX, 0, 0))
		dir := p1.Sub(p0)
		spokeCurve, cerr := warp.NewCurve([]warp.Knot{
			{Point: p0, Tangent: dir},
			{Point: p1, Tangent: dir},
		}, maths.XAxis)
		if cerr != nil {
			b.trouble = cerr
			return
		}
		spoke, serr := warp.NewProfileSweep(warp.ProfileSweepSpec{
			Curve: spokeCurve,
			StartProfile: warp.RoundedRect{
				HalfWidth:    bladeHalfW0,
				HalfHeight:   bladeHalfD0,
				CornerRadius: bladeR0,
			},
			EndProfile: warp.RoundedRect{
				HalfWidth:    bladeHalfW1,
				HalfHeight:   bladeHalfD1,
				CornerRadius: bladeR1,
			},
			OuterFeature: "forged-spoke",
		})
		if serr != nil {
			b.trouble = serr
			return
		}
		addChecked(spoke, role)

		// Lug nut between spokes on the hub bolt circle.
		lugAngle := angle + math.Pi/float64(spokes)
		ls, lc := math.Sincos(lugAngle)
		lugPos := maths.V(0, lc, ls).Scale(r * 0.155)
		lug, lerr := warp.NewTube(warp.TubeSpec{
			Start:        lugPos.Add(maths.V(hubFaceX-out*0.010, 0, 0)),
			End:          lugPos.Add(maths.V(hubFaceX+out*0.006, 0, 0)),
			Up:           maths.Up,
			StartRadius:  r * 0.026,
			Ends:         warp.ClosedEnds,
			OuterFeature: "lug-nut",
		})
		if lerr != nil {
			b.trouble = lerr
			return
		}
		addChecked(lug, showcaseChrome)
	}
}

// VehicleWarpAssembly builds a checked scrooge.Node warp.Assembly from every
// Warp solid part declared in a vehicle profile, preserving named mount frames
// for view-dependent Scrooge LOD selection.
func VehicleWarpAssembly(row Kind) (*warp.Assembly, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, err
	}
	finishes := vehicleFinishes(profile.paint, profile.trim)
	var parts []warp.PartSpec
	for idx, item := range profile.parts {
		if !isWarpShape(item.spec.Shape) || item.spec.Shape == "warp-wheel" {
			continue
		}
		solid, serr := buildWarpSolid(item.spec, item.hand)
		if serr != nil {
			return nil, fmt.Errorf("part %q: %w", item.spec.Name, serr)
		}
		name := fmt.Sprintf("%s#%d", item.spec.Name, idx)
		mate := warp.MateFrame{
			Name:   name,
			Origin: item.frame.Origin,
			Axes:   item.frame.Orientation,
		}
		mat := finishes[item.finish]
		parts = append(parts, warp.PartSpec{
			Name:     name,
			Mate:     mate,
			Solid:    solid,
			Albedo:   mat.Colour,
			Emission: mat.Glow,
		})
	}
	return warp.NewAssembly(warp.AssemblySpec{
		Name:  profile.model,
		Parts: parts,
	})
}

// AssessVehicleWarp runs the shared VehicleCoachworkSuite against every Warp
// assembly part in row, returning an immutable scrith/assess.Report so agents
// can inspect problem areas via asm.PartsIn(f.Region.Area) and refine recursively.
func AssessVehicleWarp(ctx context.Context, row Kind, opts massess.VehicleOptions) (sassess.Report, error) {
	asm, err := VehicleWarpAssembly(row)
	if err != nil {
		return sassess.Report{}, err
	}
	suite, err := massess.VehicleCoachworkSuite(opts)
	if err != nil {
		return sassess.Report{}, err
	}
	return asm.Assess(ctx, suite)
}
