// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"errors"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/printcheck"
	"github.com/slayer-engine/scrith/scene/assembly"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

func openSocketTube(t *testing.T, rOuter, rInner, depth float64) warp.Solid {
	t.Helper()
	s, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(0, 0, -depth),
		End:              maths.V(0, 0, 0),
		Up:               maths.Up,
		StartRadius:      rOuter,
		EndRadius:        rOuter,
		InnerStartRadius: rInner,
		InnerEndRadius:   rInner,
		Ends:             warp.OpenEnds,
	})
	if err != nil {
		t.Fatalf("NewTube failed: %v", err)
	}
	return s
}

func makePrintReport(t *testing.T, widthMM float64) printcheck.Report {
	t.Helper()
	pts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(widthMM, 0, 0), maths.V(widthMM, 20, 0), maths.V(0, 20, 0),
		maths.V(0, 0, 20), maths.V(widthMM, 0, 20), maths.V(widthMM, 20, 20), maths.V(0, 20, 20),
	}
	tris := [][3]uint32{
		{0, 2, 1}, {0, 3, 2}, {4, 5, 6}, {4, 6, 7},
		{0, 1, 5}, {0, 5, 4}, {2, 3, 7}, {2, 7, 6},
		{1, 2, 6}, {1, 6, 5}, {3, 0, 4}, {3, 4, 7},
	}
	raw, err := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if err != nil {
		t.Fatalf("NewRawSurface failed: %v", err)
	}
	rep, err := printcheck.CheckRaw(raw, printcheck.Options{PartID: "block", Profile: printcheck.SLSPA12Std()})
	if err != nil {
		t.Fatalf("CheckRaw failed: %v", err)
	}
	return rep
}

// TestFromFitReportMapsOKAndViolationIssues
//
//	tests: FromFitReport, FitCriterion
//	behaviour: mechanical FitReport violations preserve measured comparisons while OK issues stay clean
//	added: 2026-12-12
//
//	ft:id=assess.assess.from_fit_report_maps_ok_and_violation_issues
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFromFitReportMapsOKAndViolationIssues(t *testing.T) {
	fit := assembly.FitReport{
		Issues: []assembly.FitIssue{
			{
				Name:   "frame-align",
				Status: assembly.FitOK,
				Comparisons: []assembly.FitComparison{
					{Quantity: "position", Unit: "m", Measured: 0.0001, Limit: 0.001, Minimum: false},
				},
			},
			{
				Name:   "radial-clearance",
				Status: assembly.FitViolation,
				Comparisons: []assembly.FitComparison{
					{Quantity: "position", Unit: "m", Measured: 0.0001, Limit: 0.001, Minimum: false},
					{Quantity: "clearance", Unit: "m", Measured: 0.00005, Limit: 0.00025, Minimum: true},
				},
				Message: "bore too tight for pin",
			},
		},
	}
	all := massess.FromFitReport("hub/bearing", maths.V(1, 0, 0), fit)
	if len(all) != 2 || all[0].Severity != sassess.SeverityOK || all[1].Severity != sassess.SeverityViolation {
		t.Fatalf("unexpected FromFitReport findings: %+v", all)
	}
	if all[1].Measurement.Quantity != "clearance" || !all[1].Measurement.Violated() {
		t.Fatalf("expected violated clearance measurement, got %+v", all[1].Measurement)
	}
	crit, err := massess.FitCriterion(massess.FitCheck{PartPath: "hub/bearing", Origin: maths.V(1, 0, 0), Report: fit})
	if err != nil {
		t.Fatalf("FitCriterion failed: %v", err)
	}
	subj, _ := massess.SubjectFromParts("hub", []sassess.PartRef{{Path: "hub/bearing", Bounds: maths.Box{Max: maths.V(1, 1, 1)}}})
	suite, _ := sassess.NewSuite("turbomachinery", crit)
	rep, err := suite.Assess(context.Background(), subj)
	if err != nil || len(rep.Violations()) != 1 {
		t.Fatalf("expected 1 violation from FitCriterion, got (%+v, %v)", rep.Findings(), err)
	}
}

// TestFitCriterionRefusesEmptyPartPathAndCleanFitPasses
//
//	tests: FromFitReport, FitCriterion
//	behaviour: empty PartPath is refused and an all-OK FitReport yields zero findings in FitCriterion
//	anti-test of: TestFromFitReportMapsOKAndViolationIssues
//	added: 2026-12-12
//
//	ft:id=assess.assess.fit_criterion_refuses_empty_part_path_and_clean_fit_passes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFitCriterionRefusesEmptyPartPathAndCleanFitPasses(t *testing.T) {
	if _, err := massess.FitCriterion(massess.FitCheck{}); !errors.Is(err, massess.ErrInvalidOption) {
		t.Fatalf("empty PartPath error = %v, want ErrInvalidOption", err)
	}
	clean := assembly.FitReport{Issues: []assembly.FitIssue{{Name: "mate", Status: assembly.FitOK}}}
	crit, _ := massess.FitCriterion(massess.FitCheck{PartPath: "joint", Report: clean})
	subj, _ := massess.SubjectFromParts("rig", []sassess.PartRef{{Path: "joint", Bounds: maths.Box{Max: maths.V(1, 1, 1)}}})
	suite, _ := sassess.NewSuite("rig", crit)
	rep, err := suite.Assess(context.Background(), subj)
	if err != nil || !rep.OK() || len(rep.Findings()) != 0 {
		t.Fatalf("expected zero findings for clean fit, got (%+v, %v)", rep.Findings(), err)
	}
}

// TestSubjectFromPartsQueriesSpatialRegions
//
//	tests: SubjectFromParts, PartExtentCriterion, PrintcheckCriterion
//	behaviour: generic part subjects support PartsIn, Part, extent advisories, and printcheck bridges
//	added: 2026-12-12
//
//	ft:id=assess.assess.subject_from_parts_queries_spatial_regions
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSubjectFromPartsQueriesSpatialRegions(t *testing.T) {
	subj, err := massess.SubjectFromParts("walker-rig", []sassess.PartRef{
		{Path: "torso", Bounds: maths.Box{Min: maths.V(-0.2, 0, -0.2), Max: maths.V(0.2, 0.6, 0.2)}},
		{Path: "giant-arm", Bounds: maths.Box{Min: maths.V(2, 0, 0), Max: maths.V(6, 0.2, 0.2)}},
	})
	if err != nil {
		t.Fatalf("SubjectFromParts failed: %v", err)
	}
	if subj.Name() != "walker-rig" || len(subj.Parts()) != 2 || subj.Bounds().Max.X != 6 {
		t.Fatalf("unexpected subject metadata: name=%q parts=%d bounds=%v", subj.Name(), len(subj.Parts()), subj.Bounds())
	}
	if _, ok := subj.Part("torso"); !ok {
		t.Fatal("expected Part(torso) found")
	}
	if _, ok := subj.Part("missing"); ok {
		t.Fatal("expected Part(missing) false")
	}
	hits := subj.PartsIn(maths.Box{Min: maths.V(-1, -1, -1), Max: maths.V(1, 1, 1)})
	if len(hits) != 1 || hits[0].Path != "torso" {
		t.Fatalf("PartsIn(origin) = %+v, want [torso]", hits)
	}

	extCrit, err := massess.PartExtentCriterion(2.0, sassess.SeverityAdvisory)
	if err != nil {
		t.Fatalf("PartExtentCriterion failed: %v", err)
	}
	printRep := makePrintReport(t, 400) // exceeds 300mm SLS bed -> violation
	suite, _ := sassess.NewSuite("rig", extCrit, massess.PrintcheckCriterion(printRep))
	rep, err := suite.Assess(context.Background(), subj)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if !rep.HasAdvisories() || !rep.HasViolations() {
		t.Fatalf("expected oversized advisory and printcheck violation, got %+v", rep.Findings())
	}
}

// TestSubjectFromPartsAndPartExtentRefuseInvalidInputs
//
//	tests: SubjectFromParts, PartExtentCriterion
//	behaviour: empty names, empty part lists, empty paths, and non-positive extents are refused
//	anti-test of: TestSubjectFromPartsQueriesSpatialRegions
//	added: 2026-12-12
//
//	ft:id=assess.assess.subject_from_parts_and_part_extent_refuse_invalid_inputs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSubjectFromPartsAndPartExtentRefuseInvalidInputs(t *testing.T) {
	if _, err := massess.SubjectFromParts("", []sassess.PartRef{{Path: "a"}}); !errors.Is(err, massess.ErrInvalidSubject) {
		t.Fatalf("empty name error = %v, want ErrInvalidSubject", err)
	}
	if _, err := massess.SubjectFromParts("rig", nil); !errors.Is(err, massess.ErrInvalidSubject) {
		t.Fatalf("empty parts error = %v, want ErrInvalidSubject", err)
	}
	if _, err := massess.SubjectFromParts("rig", []sassess.PartRef{{Path: ""}}); !errors.Is(err, massess.ErrInvalidSubject) {
		t.Fatalf("empty path error = %v, want ErrInvalidSubject", err)
	}
	if _, err := massess.PartExtentCriterion(0, sassess.SeverityAdvisory); !errors.Is(err, massess.ErrInvalidOption) {
		t.Fatalf("zero extent error = %v, want ErrInvalidOption", err)
	}
}

// TestFamilySuitesAssessAndTrackRecursiveImprovement
//
//	tests: VehicleCoachworkSuite, TurbomachinerySuite, RigSuite, MechanicalSuite
//	behaviour: vehicle, turbomachinery, and rig suites run uniformly and Delta confirms refinement progress
//	added: 2026-12-12
//
//	ft:id=assess.assess.family_suites_assess_and_track_recursive_improvement
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFamilySuitesAssessAndTrackRecursiveImprovement(t *testing.T) {
	mate, _ := warp.IdentityMate("root")
	// Pass 1: oversized spoke protrudes beyond tire envelope -> violation.
	tire := openSocketTube(t, 0.30, 0.20, 0.22)
	proudSpoke := openSocketTube(t, 0.35, 0.10, 0.22)
	pass1Asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "r32-wheel",
		Parts: []warp.PartSpec{
			{Name: "tire", Mate: mate, Solid: tire},
			{Name: "spoke", Mate: mate, Solid: proudSpoke},
		},
	})
	if err != nil {
		t.Fatalf("NewAssembly pass1 failed: %v", err)
	}
	cleanPrint := makePrintReport(t, 20)
	vehSuite, err := massess.VehicleCoachworkSuite(massess.VehicleOptions{
		StrictEdges: true,
		Envelopes:   []massess.EnvelopeCheck{{ContainerPath: "tire", TargetPath: "spoke", MarginM: 0.001}},
		SeatProbes: []warp.SeatProbeSpec{{
			Name: "hub-bore", PartPath: "tire", Frame: mate, WallRadius: 0.25, Depth: 0.20,
		}},
		FitChecks: []massess.FitCheck{{
			PartPath: "spoke", Origin: maths.Vec{},
			Report: assembly.FitReport{Issues: []assembly.FitIssue{{Name: "bolt-circle", Status: assembly.FitOK}}},
		}},
		PrintReport: &cleanPrint,
	})
	if err != nil {
		t.Fatalf("VehicleCoachworkSuite failed: %v", err)
	}
	rep1, err := vehSuite.AssessPass(context.Background(), 1, pass1Asm.Subject())
	if err != nil {
		t.Fatalf("AssessPass 1 failed: %v", err)
	}
	if !rep1.HasViolations() {
		t.Fatal("expected pass 1 to flag proud spoke envelope violation")
	}

	// Inspect implicated part via Region.Area, then refine spoke inside tire envelope (Pass 2).
	var envFinding sassess.Finding
	for _, f := range rep1.Violations() {
		if f.Code == "warp.envelope-exceeded" {
			envFinding = f
			break
		}
	}
	if len(pass1Asm.PartsIn(envFinding.Region.Area)) == 0 {
		t.Fatal("expected PartsIn(finding.Region.Area) to locate protruding spoke")
	}

	recessedSpoke := openSocketTube(t, 0.24, 0.10, 0.20)
	pass2Asm, _ := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "r32-wheel",
		Parts: []warp.PartSpec{
			{Name: "tire", Mate: mate, Solid: tire},
			{Name: "spoke", Mate: mate, Solid: recessedSpoke},
		},
	})
	rep2, err := vehSuite.AssessPass(context.Background(), 2, pass2Asm.Subject())
	if err != nil {
		t.Fatalf("AssessPass 2 failed: %v", err)
	}
	delta := rep2.Delta(rep1)
	if !delta.Improved() {
		t.Fatalf("expected refinement pass 2 to improve over pass 1, got delta %+v", delta)
	}

	// Verify TurbomachinerySuite and RigSuite build and evaluate cleanly on the same framework.
	turboSuite, err := massess.TurbomachinerySuite(massess.TurboOptions{
		Envelopes: []massess.EnvelopeCheck{{ContainerPath: "tire", TargetPath: "spoke", MarginM: 0.001}},
	})
	if err != nil || turboSuite.Family() != "turbomachinery" {
		t.Fatalf("TurbomachinerySuite = (%q, %v)", turboSuite.Family(), err)
	}
	rigSuite, err := massess.RigSuite(massess.RigOptions{
		JointFits: []massess.FitCheck{{PartPath: "hip", Report: assembly.FitReport{}}},
	})
	if err != nil || rigSuite.Family() != "rig" {
		t.Fatalf("RigSuite = (%q, %v)", rigSuite.Family(), err)
	}
	if _, err := rigSuite.Assess(context.Background(), pass2Asm.Subject()); err != nil {
		t.Fatalf("RigSuite.Assess failed: %v", err)
	}
	// Default edge/overlap severity fallback on MechanicalSuite directly.
	mechSuite, err := massess.MechanicalSuite("aircraft", massess.MechanicalOptions{
		MinBendRadiusM:  0.005,
		MaxSeamOverlapM: 0.002,
	})
	if err != nil || mechSuite.Family() != "aircraft" {
		t.Fatalf("MechanicalSuite = (%q, %v)", mechSuite.Family(), err)
	}
}

// TestFamilySuitesRefuseInvalidOptions
//
//	tests: VehicleCoachworkSuite, TurbomachinerySuite, RigSuite, MechanicalSuite
//	behaviour: invalid bend radii, overlap limits, extents, envelopes, seat probes, and fits fail suite creation
//	anti-test of: TestFamilySuitesAssessAndTrackRecursiveImprovement
//	added: 2026-12-12
//
//	ft:id=assess.assess.family_suites_refuse_invalid_options
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFamilySuitesRefuseInvalidOptions(t *testing.T) {
	if _, err := massess.VehicleCoachworkSuite(massess.VehicleOptions{MinBendRadiusM: -1}); err == nil {
		t.Fatal("expected error for negative MinBendRadiusM")
	}
	if _, err := massess.TurbomachinerySuite(massess.TurboOptions{MaxSeamOverlapM: -1}); err == nil {
		t.Fatal("expected error for negative MaxSeamOverlapM")
	}
	if _, err := massess.MechanicalSuite("nuclear", massess.MechanicalOptions{MaxPartExtentM: -1}); err == nil {
		t.Fatal("expected error for negative MaxPartExtentM")
	}
	if _, err := massess.RigSuite(massess.RigOptions{
		Envelopes: []massess.EnvelopeCheck{{ContainerPath: "", TargetPath: "arm"}},
	}); err == nil {
		t.Fatal("expected error for empty envelope container")
	}
	if _, err := massess.MechanicalSuite("propulsion", massess.MechanicalOptions{
		SeatProbes: []warp.SeatProbeSpec{{Name: "bad"}},
	}); err == nil {
		t.Fatal("expected error for invalid seat probe")
	}
	if _, err := massess.RigSuite(massess.RigOptions{
		JointFits: []massess.FitCheck{{PartPath: ""}},
	}); err == nil {
		t.Fatal("expected error for empty fit check path")
	}
}
