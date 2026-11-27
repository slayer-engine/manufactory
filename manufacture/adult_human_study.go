package manufacture

import (
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/primates"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/materials/fibre"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// adultHumanStudy places a reference adult in an authored studio pose.
// Its seed selects follicles on the rest skin.
type adultHumanStudy struct {
	male, reaching, bareScalp bool
	widerStance               bool
}

type posedHumanStudy struct {
	body *primates.Human
	pose *primates.HumanPose
}

func (row adultHumanStudy) posed() (posedHumanStudy, error) {
	spec := primates.AdultHuman()
	if row.male {
		spec = primates.AdultMaleHuman().WithSkinTone(primates.SkinTone{
			Melanin:   .57,
			Vascular:  .49,
			Undertone: primates.Chroma{Gold: .16, Olive: .10},
		})
	}
	body, err := primates.NewHuman(spec)
	if err != nil {
		return posedHumanStudy{}, err
	}
	var pose skeleton.Pose
	if row.reaching {
		pose = pose.With("thorax", skeleton.NewTurn(maths.YAxis, .14)).
			With("head", skeleton.NewTurn(maths.YAxis, -.10)).
			With("left-clavicle", skeleton.NewTurn(maths.ZAxis, .10)).
			With("left-upper-arm", skeleton.NewTurn(maths.ZAxis, .40)).
			With("left-forearm", skeleton.NewTurn(maths.XAxis, -.25))
	}
	if row.widerStance {
		const abduction = math.Pi / 36
		pose = pose.With("left-thigh", skeleton.NewTurn(maths.ZAxis, abduction)).
			With("right-thigh", skeleton.NewTurn(maths.ZAxis, -abduction))
	}
	posed, err := body.Pose(pose)
	return posedHumanStudy{body: body, pose: posed}, err
}

func (row adultHumanStudy) made(from seed) (good, error) {
	return row.withGaze(from, primates.Gaze{})
}

func (row adultHumanStudy) withGaze(from seed, gaze primates.Gaze) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	study, err := row.posed()
	if err != nil {
		return good{}, err
	}
	skin, err := study.pose.Surface(nil)
	if err != nil {
		return good{}, err
	}
	eyes, err := study.pose.Eyes(gaze)
	if err != nil {
		return good{}, err
	}
	response, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: [3]float64{.0024, .00108, .00052},
		Share:  .24,
	})
	if err != nil {
		return good{}, err
	}
	material := *skin.Material
	material.Subsurface = response
	skin.Material = &material
	parts := []thing.Thing{skin, eyes[0], eyes[1]}
	if row.bareScalp {
		return good{native: parts}, nil
	}

	hairMaterial, err := row.scalpMaterial()
	if err != nil {
		return good{}, err
	}
	groom, err := study.scalp(from, hairMaterial)
	if err != nil {
		return good{}, err
	}
	fibres, err := groom.At(study.pose.Points())
	if err != nil {
		return good{}, err
	}
	return good{native: append(parts, fibres...)}, nil
}

const longestStudyStrand = .010

func (row adultHumanStudy) extent(seed) (maths.Box, error) {
	study, err := row.posed()
	if err != nil {
		return maths.Box{}, err
	}
	points := study.pose.Points()
	bounds := geometry.GrowBox(maths.Box{Min: points[0], Max: points[0]}, points[1:])
	// Also enclose the radius beyond the ends of the curved strands.
	margin := maths.V(longestStudyStrand+.0001, longestStudyStrand+.0001, longestStudyStrand+.0001)
	return maths.Box{Min: bounds.Min.Sub(margin), Max: bounds.Max.Add(margin)}, nil
}

func (row adultHumanStudy) scalpMaterial() (*thing.Material, error) {
	if !row.male {
		return &thing.Material{
			Name: "short scalp hair", Colour: maths.RGB(.044, .025, .018),
			Gloss: .11, Index: 1.54, Satin: .57,
		}, nil
	}
	model, err := fibre.New(fibre.Optics{
		Index: 1.55, Absorption: maths.RGB(.72, 1.19, 1.77),
		Longitudinal: .30, Azimuthal: .35, Cuticle: .04,
	})
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: "short scalp fibres", Fibre: model}, nil
}

func (study posedHumanStudy) scalp(from seed, material *thing.Material) (*hair.Groom, error) {
	surface := hair.Surface{Points: study.body.RestPoints()}
	for _, face := range study.body.Faces() {
		if max(surface.Points[face[0]].Y, surface.Points[face[1]].Y, surface.Points[face[2]].Y) > 1.58 {
			surface.Faces = append(surface.Faces, face)
		}
	}
	return hair.New(surface, []hair.Layer{{
		Seed: from.number, Density: 215_000, Segments: 4, Sides: 3,
		Material: material, Profile: studyHairline,
	}})
}

// studyHairline is authored for the default adult's unscaled scalp.
func studyHairline(at hair.Site) hair.Strand {
	p := at.Point
	front := maths.Smooth(-.047, .058, p.Z)
	temple := maths.Smooth(.030, .071, math.Abs(p.X)) * front
	margin := 1.593 + .033*front + .014*temple
	grain := noise.Gradient(29, 151*p.X, 151*p.Y, 151*p.Z)
	coverage := maths.Smooth(margin-.004, margin+.004, p.Y+.004*grain)
	part := maths.Smooth(-.027, -.007, p.X)
	return hair.Strand{
		Coverage: coverage,
		Flow:     maths.V(-.64+1.28*part, -.27, -.73),
		Length:   longestStudyStrand * (.72 + .23*front + .05*grain),
		Radius:   .000045, RootLift: .63, TipLift: .18,
		Sweep: .24*(.5-part) + .12*grain, Wave: .10,
	}
}
