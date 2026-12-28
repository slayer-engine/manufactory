package manufacture

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// How closely a clip is stepped through to see what it sweeps.
const (
	sweptBeat  = 24  // moments in the fastest beat: 15 degrees of it each
	sweptLeast = 48  // moments in any clip
	sweptMost  = 480 // and at the most, or a long one would take all day
)

// sweptFindings steps through the clip a vehicle plays, and says which parts
// it carries through which. A vehicle that does not move costs nothing.
func sweptFindings(ctx context.Context, row Kind,
	kept drawings) ([]sassess.Finding, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil || !slices.ContainsFunc(profile.parts,
		func(item vehiclePart) bool { return item.moves != nil }) {
		return nil, err
	}
	moments := profile.clip.moments()
	var refs []sassess.PartRef
	for index, item := range profile.parts {
		value, err := profile.solidPart(item, kept[index])
		if err != nil {
			return nil, fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		path := fmt.Sprintf("%s#%d", item.spec.Name, index)
		for _, ref := range appendSolid(nil, path, value) {
			ref.Value = item.moves.sweptPart(value, moments)
			refs = append(refs, ref)
		}
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return nil, err
	}
	criterion, err := massess.SweptCriterion(moments)
	if err != nil {
		return nil, err
	}
	return criterion.Assess(ctx, subject)
}

// ends is when a clip has done all it will do but beat, in seconds: its last
// key, or its last beat grown.
func (clip *vehicleClip) ends() float64 {
	last := 0.0
	for _, key := range clip.Keys {
		last = max(last, key.At.after())
	}
	for _, beat := range clip.Beats {
		begins, grows := clip.starts(beat, false)
		last = max(last, begins+grows)
	}
	return last
}

// moments are the times to look at a clip, in seconds: as far as its keys
// go, and one whole beat of its slowest after that. A reading moves no part,
// so its beat does not count.
func (clip *vehicleClip) moments() []float64 {
	last, fastest, slowest := clip.ends(), 0.0, math.Inf(1)
	for _, beat := range clip.Beats {
		if beat.reading() {
			continue
		}
		rate := beat.Rate
		if beat.Follows != "" {
			rate = clip.Beats[beat.Follows].Rate
		}
		fastest, slowest = max(fastest, rate), min(slowest, rate)
	}
	last += 1 / slowest
	steps := math.Ceil(last * fastest * sweptBeat)
	steps = min(max(steps, sweptLeast), sweptMost)
	made := make([]float64, 0, int(steps)+1)
	for i := range int(steps) + 1 {
		made = append(made, last*float64(i)/steps)
	}
	return made
}

// sweptPart is a solid with where the mount carries it at each moment, or as it
// stands on a mount that stays.
func (swing *vehicleSwing) sweptPart(value massess.SolidPart,
	moments []float64) massess.SweptPart {
	made := massess.SweptPart{SolidPart: value}
	if swing == nil {
		return made
	}
	for _, at := range moments {
		made.Spaces = append(made.Spaces,
			swing.At(time.Duration(at*float64(time.Second))))
	}
	for i, link := range slices.Backward(swing.links) {
		if link.still() {
			continue
		}
		way := link.way()
		joint := massess.SweptJoint{Name: link.name, Unit: way.unit()}
		for _, at := range moments {
			joint.Values = append(joint.Values, link.paths[way].at(at))
		}
		made.Joints = append(made.Joints, joint)
		made.Hinge = nil // the last one kept is the nearest to the part
		if way == jointTurns {
			frame := (&vehicleSwing{links: swing.links[i:]}).frame(0)
			made.Hinge = &massess.HingeLine{At: frame.Origin,
				Along: frame.Orientation.Out(link.axes[way])}
		}
	}
	return made
}

// way is how a link that moves does: a slide only if it does not turn.
func (link swingLink) way() jointWay {
	if least, most := link.paths[jointTurns].span(); least == most {
		return jointSlides
	}
	return jointTurns
}
