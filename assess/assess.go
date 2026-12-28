// Package assess builds domain acceptance suites on top of the shared
// scrith/assess primitives for vehicles, turbomachinery, rigs, and mechanical
// assemblies across Manufactory and assets/rigs.
package assess

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/printcheck"
	"github.com/slayer-engine/scrith/scene/assembly"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// Refusal errors returned by family suite constructors.
var (
	ErrInvalidSubject = errors.New("manufactory/assess: invalid subject")
	ErrInvalidOption  = errors.New("manufactory/assess: invalid option")
)

// EnvelopeCheck declares one host-contains-child envelope rule in a family suite.
type EnvelopeCheck struct {
	ContainerPath string
	TargetPath    string
	MarginM       float64
}

// FitCheck pairs a mechanical FitReport with its part path and world origin so
// gadgets/assembly checks compose directly into a scrith/assess.Suite.
type FitCheck struct {
	PartPath string
	Origin   maths.Vec
	Report   assembly.FitReport
}

// FromFitReport converts a gadgets/assembly.FitReport into shared
// scrith/assess.Finding values, preserving every measured comparison and unit.
func FromFitReport(partPath string, origin maths.Vec, report assembly.FitReport) []sassess.Finding {
	var out []sassess.Finding
	for _, issue := range report.Issues {
		sev := sassess.SeverityOK
		hint := ""
		if issue.Status == assembly.FitViolation {
			sev = sassess.SeverityViolation
			hint = "adjust MateFrame origin/axes or pin/bore clearance so the mated pair sits within tolerance"
		}
		var meas sassess.Measurement
		for _, c := range issue.Comparisons {
			candidate := sassess.Measurement{
				Quantity: c.Quantity,
				Unit:     c.Unit,
				Measured: c.Measured,
				Limit:    c.Limit,
				Minimum:  c.Minimum,
			}
			if meas.Quantity == "" || candidate.Violated() {
				meas = candidate
				if candidate.Violated() {
					break
				}
			}
		}
		msg := issue.Message
		if msg == "" {
			msg = fmt.Sprintf("fit check %q: %s", issue.Name, issue.Status)
		}
		out = append(out, sassess.Finding{
			Code:        "fit." + issue.Name,
			Severity:    sev,
			PartPath:    partPath,
			Region:      sassess.PointRegion(origin, 0.02),
			Measurement: meas,
			Message:     msg,
			Hint:        hint,
		})
	}
	return out
}

// FitCriterion wraps a gadgets/assembly.FitReport as a composable
// scrith/assess.Criterion.
func FitCriterion(check FitCheck) (sassess.Criterion, error) {
	if check.PartPath == "" {
		return nil, fmt.Errorf("%w: fit check requires a non-empty PartPath", ErrInvalidOption)
	}
	return sassess.NewCriterion("fit:"+check.PartPath, func(context.Context, sassess.Subject) ([]sassess.Finding, error) {
		var findings []sassess.Finding
		for _, f := range FromFitReport(check.PartPath, check.Origin, check.Report) {
			if f.Severity != sassess.SeverityOK {
				findings = append(findings, f)
			}
		}
		return findings, nil
	})
}

// PrintcheckCriterion wraps a scrith/printcheck.Report into a composable
// scrith/assess.Criterion so manufacturing verification shares one report pipeline.
func PrintcheckCriterion(report printcheck.Report) sassess.Criterion {
	c, _ := sassess.NewCriterion("printcheck", func(context.Context, sassess.Subject) ([]sassess.Finding, error) {
		return report.AssessFindings(), nil
	})
	return c
}

// PartExtentCriterion emits a self-describing finding whenever a single part's
// diagonal extent exceeds maxExtentM, signalling that oversized geometry should
// be split into mated sub-assemblies so Scrooge LOD budgets each part cleanly.
func PartExtentCriterion(maxExtentM float64, severity sassess.Severity) (sassess.Criterion, error) {
	if math.IsNaN(maxExtentM) || math.IsInf(maxExtentM, 0) || !(maxExtentM > 0) {
		return nil, fmt.Errorf("%w: maxExtentM %g must be finite and positive", ErrInvalidOption, maxExtentM)
	}
	return sassess.NewCriterion("manufactory.part-extent", func(_ context.Context, subj sassess.Subject) ([]sassess.Finding, error) {
		var findings []sassess.Finding
		for _, p := range subj.Parts() {
			extent := p.Bounds.Max.Sub(p.Bounds.Min).Len()
			if extent <= maxExtentM {
				continue
			}
			center := p.Bounds.Min.Add(p.Bounds.Max).Scale(0.5)
			findings = append(findings, sassess.Finding{
				Code:     "manufactory.part-oversized",
				Severity: severity,
				PartPath: p.Path,
				Region:   sassess.Region{Area: p.Bounds, Focus: center},
				Measurement: sassess.Measurement{
					Quantity: "part-diagonal",
					Unit:     "m",
					Measured: extent,
					Limit:    maxExtentM,
					Minimum:  false,
				},
				Message: fmt.Sprintf("part %q diagonal %.3f m exceeds %.3f m single-part budget", p.Path, extent, maxExtentM),
				Hint:    "decompose into smaller mated sub-groups via warp.SolidGroup and MateFrame so Scrooge LOD and voxel contouring budget each detail area independently",
			})
		}
		return findings, nil
	})
}

type partSubject struct {
	name   string
	bounds maths.Box
	parts  []sassess.PartRef
}

// Name returns the subject's identifier.
func (s partSubject) Name() string { return s.name }

// Bounds returns the union bounding box across all parts.
func (s partSubject) Bounds() maths.Box { return s.bounds }

// Parts returns a defensive copy of all registered part references.
func (s partSubject) Parts() []sassess.PartRef { return slices.Clone(s.parts) }

// PartsIn returns every part whose bounds overlap area.
func (s partSubject) PartsIn(area maths.Box) []sassess.PartRef {
	var hit []sassess.PartRef
	for _, p := range s.parts {
		if sassess.BoxOverlaps(p.Bounds, area) {
			hit = append(hit, p)
		}
	}
	return hit
}

// Part looks up one part reference by exact path.
func (s partSubject) Part(path string) (sassess.PartRef, bool) {
	for _, p := range s.parts {
		if p.Path == path {
			return p, true
		}
	}
	return sassess.PartRef{}, false
}

// SubjectFromParts constructs a generic scrith/assess.Subject from explicit
// part references so rigs, bioforms, and non-warp assemblies participate in
// the same Assess -> PartsIn refinement loop.
func SubjectFromParts(name string, parts []sassess.PartRef) (sassess.Subject, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: subject name is required", ErrInvalidSubject)
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("%w %q: at least one part is required", ErrInvalidSubject, name)
	}
	copied := slices.Clone(parts)
	bounds := copied[0].Bounds
	for i, p := range copied {
		if p.Path == "" {
			return nil, fmt.Errorf("%w %q: part %d has empty path", ErrInvalidSubject, name, i)
		}
		bounds = maths.Box{
			Min: maths.V(math.Min(bounds.Min.X, p.Bounds.Min.X), math.Min(bounds.Min.Y, p.Bounds.Min.Y), math.Min(bounds.Min.Z, p.Bounds.Min.Z)),
			Max: maths.V(math.Max(bounds.Max.X, p.Bounds.Max.X), math.Max(bounds.Max.Y, p.Bounds.Max.Y), math.Max(bounds.Max.Z, p.Bounds.Max.Z)),
		}
	}
	return partSubject{name: name, bounds: bounds, parts: copied}, nil
}

// VehicleOptions configures the built-in vehicle coachwork acceptance suite.
type VehicleOptions struct {
	// MinBendRadiusM is the minimum acceptable exterior fillet/bend radius in
	// metres. Zero defaults to 0.005 m (5 mm); real automotive sheet metal and
	// bumpers rarely exhibit razor-sharp 0 mm creases.
	MinBendRadiusM float64
	// MaxSeamOverlapM is the maximum tolerated interpenetration between adjacent
	// sibling parts in metres. Zero defaults to 0.002 m (2 mm).
	MaxSeamOverlapM float64
	// MaxPartExtentM emits an advisory hint to decompose monolithic parts into
	// mated sub-assemblies when a single part's diagonal exceeds this value.
	// Zero defaults to 2.5 m.
	MaxPartExtentM float64
	// StrictEdges escalates sharp exterior edges from Warning to Violation.
	StrictEdges bool
	Envelopes   []EnvelopeCheck
	SeatProbes  []warp.SeatProbeSpec
	FitChecks   []FitCheck
	PrintReport *printcheck.Report
	// WarpOnly says the subject is only the Warp solids of a larger
	// vehicle, whose whole is looked at for what floats elsewhere.
	WarpOnly bool
}

// VehicleCoachworkSuite returns the standard vehicle coachwork acceptance suite.
func VehicleCoachworkSuite(opts VehicleOptions) (sassess.Suite, error) {
	minR := opts.MinBendRadiusM
	if minR == 0 {
		minR = 0.005
	}
	maxOverlap := opts.MaxSeamOverlapM
	if maxOverlap == 0 {
		maxOverlap = 0.002
	}
	maxExtent := opts.MaxPartExtentM
	if maxExtent == 0 {
		maxExtent = 2.5
	}
	edgeSev := sassess.SeverityWarning
	if opts.StrictEdges {
		edgeSev = sassess.SeverityViolation
	}
	var seen []sassess.Criterion
	builds := []func() (sassess.Criterion, error){RoundnessCriterion}
	if !opts.WarpOnly {
		builds = append(builds, ShowingCriterion)
	}
	for _, build := range builds {
		one, err := build()
		if err != nil {
			return sassess.Suite{}, err
		}
		seen = append(seen, one)
	}
	return MechanicalSuite("vehicle-coachwork", MechanicalOptions{
		Extra:           seen,
		MinBendRadiusM:  minR,
		EdgeSeverity:    edgeSev,
		MaxSeamOverlapM: maxOverlap,
		OverlapSeverity: sassess.SeverityWarning,
		MaxPartExtentM:  maxExtent,
		Fitted:          true,
		Envelopes:       opts.Envelopes,
		SeatProbes:      opts.SeatProbes,
		FitChecks:       opts.FitChecks,
		PrintReport:     opts.PrintReport,
	})
}

// TurboOptions configures the built-in turbomachinery acceptance suite for
// axial turbines, turbochargers, impellers, and hydro runners.
type TurboOptions struct {
	MaxSeamOverlapM float64 // zero defaults to 0.0005 m (0.5 mm)
	Envelopes       []EnvelopeCheck
	PassageProbes   []warp.SeatProbeSpec
	FitChecks       []FitCheck
	PrintReport     *printcheck.Report
}

// TurbomachinerySuite returns the standard rotating-machinery acceptance suite.
func TurbomachinerySuite(opts TurboOptions) (sassess.Suite, error) {
	maxOverlap := opts.MaxSeamOverlapM
	if maxOverlap == 0 {
		maxOverlap = 0.0005
	}
	return MechanicalSuite("turbomachinery", MechanicalOptions{
		MaxSeamOverlapM: maxOverlap,
		OverlapSeverity: sassess.SeverityViolation,
		Envelopes:       opts.Envelopes,
		SeatProbes:      opts.PassageProbes,
		FitChecks:       opts.FitChecks,
		PrintReport:     opts.PrintReport,
	})
}

// RigOptions configures the built-in character and mechanism rig acceptance
// suite consumed by assets/rigs.
type RigOptions struct {
	MaxRestOverlapM float64 // zero defaults to 0.002 m (2 mm)
	JointFits       []FitCheck
	Envelopes       []EnvelopeCheck
}

// RigSuite returns the standard rig acceptance suite for joint mate alignment,
// rest-pose clearance, envelope containment, and Scrooge LOD verification.
func RigSuite(opts RigOptions) (sassess.Suite, error) {
	maxOverlap := opts.MaxRestOverlapM
	if maxOverlap == 0 {
		maxOverlap = 0.002
	}
	return MechanicalSuite("rig", MechanicalOptions{
		MaxSeamOverlapM: maxOverlap,
		OverlapSeverity: sassess.SeverityWarning,
		Envelopes:       opts.Envelopes,
		FitChecks:       opts.JointFits,
	})
}

// MechanicalOptions configures a general family acceptance suite (propulsion,
// nuclear power, aircraft, bioforms, or custom families) from the same shared
// scrith/assess criteria.
type MechanicalOptions struct {
	MinBendRadiusM  float64
	EdgeSeverity    sassess.Severity
	MaxSeamOverlapM float64
	OverlapSeverity sassess.Severity
	MaxPartExtentM  float64
	// Fitted says the family fixes small things to sheet metal: its fittings
	// are not asked for a bend, nor why they are let into one another.
	Fitted      bool
	Envelopes   []EnvelopeCheck
	SeatProbes  []warp.SeatProbeSpec
	FitChecks   []FitCheck
	PrintReport *printcheck.Report
	// Extra are a family's own criteria, run after the rest.
	Extra []sassess.Criterion
}

// MechanicalSuite builds a checked scrith/assess.Suite for any named object family.
func MechanicalSuite(family string, opts MechanicalOptions) (sassess.Suite, error) {
	var criteria []sassess.Criterion
	criteria = append(criteria, warp.FrugalLODCriterion())

	if opts.MinBendRadiusM != 0 {
		sev := opts.EdgeSeverity
		if sev == sassess.SeverityOK {
			sev = sassess.SeverityWarning
		}
		c, err := warp.SharpExteriorEdgeCriterion(opts.MinBendRadiusM, sev)
		if err != nil {
			return sassess.Suite{}, err
		}
		if opts.Fitted {
			if c, err = only(c, sheetEdge); err != nil {
				return sassess.Suite{}, err
			}
		}
		criteria = append(criteria, c)
	}
	if opts.MaxSeamOverlapM != 0 {
		sev := opts.OverlapSeverity
		if sev == sassess.SeverityOK {
			sev = sassess.SeverityWarning
		}
		c, err := warp.SeamOverlapCriterion(opts.MaxSeamOverlapM, sev)
		if err != nil {
			return sassess.Suite{}, err
		}
		if opts.Fitted {
			if c, err = only(c, sheetOverlap); err != nil {
				return sassess.Suite{}, err
			}
		}
		criteria = append(criteria, c)
	}
	if opts.MaxPartExtentM != 0 {
		c, err := PartExtentCriterion(opts.MaxPartExtentM, sassess.SeverityAdvisory)
		if err != nil {
			return sassess.Suite{}, err
		}
		criteria = append(criteria, c)
	}
	for _, env := range opts.Envelopes {
		c, err := warp.EnvelopeCriterion(env.ContainerPath, env.TargetPath, env.MarginM)
		if err != nil {
			return sassess.Suite{}, err
		}
		criteria = append(criteria, c)
	}
	if len(opts.SeatProbes) > 0 {
		c, err := warp.SeatOpennessCriterion(opts.SeatProbes)
		if err != nil {
			return sassess.Suite{}, err
		}
		criteria = append(criteria, c)
	}
	for _, fc := range opts.FitChecks {
		c, err := FitCriterion(fc)
		if err != nil {
			return sassess.Suite{}, err
		}
		criteria = append(criteria, c)
	}
	if opts.PrintReport != nil {
		criteria = append(criteria, PrintcheckCriterion(*opts.PrintReport))
	}
	criteria = append(criteria, opts.Extra...)
	return sassess.NewSuite(family, criteria...)
}
