package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
)

// MosasaurMotionProxy poses a reduced silhouette with the production rig.
// A dorsal stripe exposes the direction and timing of the axial bend.
func MosasaurMotionProxy(pose MosasaurSkinPose, at maths.Subspace) ([]thing.Thing, error) {
	if err := pose.check(); err != nil {
		return nil, err
	}
	maker, err := newSkinMaker(pose, MosasaurSkinOptions{Skeleton: true})
	if err != nil {
		return nil, err
	}
	body := skinBodyLoft(skinBodyFront, skinBodyBack, .28, 0, [2]float64{.05, .08})
	body.sides = 18
	head, jaw := skinSkullLoft(), skinJawLoft()
	for _, profile := range []*skinLoft{&head, &jaw} {
		profile.sides = 16
		profile.stops = skinStops(profile.ends[0], profile.ends[1], .15)
		profile.displace = nil
	}
	fluke := skinFlukePlan()
	fluke.perControl, fluke.layers = 2, 3
	flukeShape := fluke.build().place(skinFrame{ex: maths.XAxis, ey: maths.Up, ez: maths.ZAxis})
	coat := &thing.Material{Name: "mosasaur motion silhouette", Colour: maths.RGB(.20, .67, .83),
		Glow: maths.RGB(.04, .13, .17)}
	stripeColour := &thing.Material{Name: "dorsal motion stripe", Colour: maths.RGB(.46, .91, .98),
		Glow: maths.RGB(.13, .38, .46)}
	stripe := body
	stripe.sides, stripe.patch, stripe.inset = 3, true, -.012
	stripe.turns = [2]float64{math.Pi/2 - .17, math.Pi/2 + .17}
	stripe.stops = skinStopsBetween(2.8, -5.5, .20)
	pieces := []skinPiece{
		{solid: body.build(), bind: maker.rig, closed: true, material: coat},
		{solid: head.build(), bind: maker.head, closed: true, material: coat},
		{solid: jaw.build(), bind: maker.jaw, closed: true, material: coat},
		{solid: flukeShape, bind: maker.rig, closed: true, material: coat},
		{solid: stripe.build(), bind: maker.rig, material: stripeColour},
	}
	for pair, limb := range skinLimbs {
		for sideIndex, side := range []float64{-1, 1} {
			plan := skinPaddlePlan(limb)
			plan.perControl, plan.layers = 2, 3
			frame := skinLimbFrame(limb, side, 0)
			blade := plan.build().place(skinFrame{origin: frame.origin, ex: frame.ey,
				ey: frame.ex, ez: frame.ey.Cross(frame.ex)})
			pieces = append(pieces, skinPiece{solid: blade, bind: maker.paddle[pair][sideIndex],
				closed: true, material: coat})
		}
	}
	model := make([]thing.Thing, 0, len(pieces))
	for _, piece := range pieces {
		surface, err := piece.solid.mesh(piece.bind, piece.closed, true)
		if err != nil {
			return nil, err
		}
		model = append(model, thing.Thing{Shape: surface, Material: piece.material, Motion: thing.Still(at)})
	}
	return model, nil
}
