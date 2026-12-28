package primates

import (
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The cuts of a living skin are chosen once for an adult, and every pose of it is cut
// so: its skin has the same faces in the same order whatever it does, and so a moved
// skin is known for the same skin. They are chosen on the face at rest and on what
// stretches it furthest, for a lid or a lip to be as fine there as it is at rest.

// skinCuts are the corners a skin is given beside its own, and its faces then, with
// all that is known of each corner in any pose. The body's own corners come first.
type skinCuts struct {
	once sync.Once
	err  error
	// between are the two corners that each new corner is halfway between.
	between [][2]int
	faces   [][3]int
	chart   []maths.Vec
	// moved is how far the weather takes each corner, in the rest head.
	moved []maths.Vec
	set   []bool
	drawn []bool // placed by faceAt, and so needing no help with its normal
	film  filmCuts
}

// stretchedFaces are what a visage does to be looked at for its cuts, beside being at
// rest: its eyes wide and its brows up over a smile, its eyes shut, and its mouth
// open.
var stretchedFaces = []visage.Expression{
	{Actions: map[string]float64{"lids-up": 1, "brow-inner-up": 1, "brow-outer-up": 1, "smile": 1}},
	{Actions: map[string]float64{"eyes-shut": 1, "brow-down": 1, "pucker": 1}},
	{Actions: map[string]float64{"jaw-open": 1}},
}

// cut is this adult's cuts, chosen the first time they are asked for.
func (human *Human) cut() (*skinCuts, error) {
	cuts := human.cuts
	cuts.once.Do(func() { cuts.err = cuts.choose(human) })
	return cuts, cuts.err
}

// judged are the poses an adult's cuts are chosen on.
func (human *Human) judged() ([]*HumanPose, error) {
	faces := []visage.Expression{{}}
	if human.worn != nil {
		faces = append(faces, stretchedFaces...)
	}
	var poses []*HumanPose
	for _, face := range faces {
		turned, err := WithFace(skeleton.Pose{}, face)
		if err != nil {
			return nil, err
		}
		pose, err := human.Pose(turned)
		if err != nil {
			return nil, err
		}
		poses = append(poses, pose)
	}
	return poses, nil
}

// choose halves the skin's edges for as long as any is too long in any judged pose.
func (cuts *skinCuts) choose(human *Human) error {
	poses, err := human.judged()
	if err != nil {
		return err
	}
	count := len(human.points)
	cuts.faces = human.faces
	cuts.chart = append([]maths.Vec(nil), human.chart...)
	cuts.set = append([]bool(nil), human.set...)
	cuts.moved, cuts.drawn = make([]maths.Vec, count), make([]bool, count)
	for i, chart := range cuts.chart {
		if !cuts.set[i] && chart.Y > headBase {
			cuts.moved[i] = human.face.weathered(chart)
			cuts.drawn[i] = human.worn == nil && upperFace(chart)
		}
	}
	var skins []*fineSkin
	for _, pose := range poses {
		skins = append(skins, pose.uncut(cuts))
	}
	long := func(a, b int) bool {
		for _, skin := range skins {
			if skin.long(a, b) {
				return true
			}
		}
		return false
	}
	add := func(a, b int) int {
		cuts.add(human, a, b)
		for _, skin := range skins {
			skin.add(a, b)
		}
		return len(cuts.chart) - 1
	}
	for range skinRounds {
		cuts.faces = geometry.Halve(cuts.faces, long, add)
	}
	if human.spec.weather != nil {
		cuts.film = cuts.filmed(human)
	}
	return nil
}

// add keeps what is known in every pose of the corner in the middle of an edge.
func (cuts *skinCuts) add(human *Human, a, b int) {
	chart := mixPoint(cuts.chart[a], cuts.chart[b], .5)
	set, moved := cuts.set[a] || cuts.set[b], mixPoint(cuts.moved[a], cuts.moved[b], .5)
	if !set {
		moved = human.face.weathered(chart)
	}
	cuts.between = append(cuts.between, [2]int{a, b})
	cuts.chart = append(cuts.chart, chart)
	cuts.moved = append(cuts.moved, moved)
	cuts.set = append(cuts.set, set)
	cuts.drawn = append(cuts.drawn, !set && human.worn == nil && upperFace(chart))
}

// fineSkin is a posed skin being cut finer. Flat is where the skin runs
// without its weather, points where it is with it. The new corners are guessed on the
// flat skin, or the lines of a face would be guessed at too, and come out ribbed.
type fineSkin struct {
	*skinCuts
	human   *Human
	points  []maths.Vec
	flat    []maths.Vec
	normals []maths.Vec
	out     func(maths.Vec) maths.Vec
	place   func(chart maths.Vec) maths.Vec
}

// uncut is this pose's skin with only the body's own corners in it.
func (pose *HumanPose) uncut(cuts *skinCuts) *fineSkin {
	human := pose.human
	head, _ := pose.Frame("head")
	scale := human.spec.Stature / humanHeight
	room := max(len(cuts.chart), len(pose.points))
	skin := &fineSkin{skinCuts: cuts, human: human,
		points: append(make([]maths.Vec, 0, room), pose.points...),
		flat:   append(make([]maths.Vec, 0, room), pose.points...),
		out:    func(way maths.Vec) maths.Vec { return head.Direction(way).Scale(scale) },
		place:  pose.faceAt()}
	for i := range pose.points {
		if cuts.moved[i] != (maths.Vec{}) {
			skin.flat[i] = skin.points[i].Sub(skin.out(cuts.moved[i]))
		}
	}
	skin.normals = append(make([]maths.Vec, 0, room), geometry.UnitNormals(skin.flat, human.faces)...)
	return skin
}

// fine is this pose's skin, cut finer.
func (pose *HumanPose) fine() (*fineSkin, error) {
	cuts, err := pose.human.cut()
	if err != nil {
		return nil, err
	}
	skin := pose.uncut(cuts)
	for _, pair := range cuts.between {
		skin.add(pair[0], pair[1])
	}
	return skin, nil
}

// long is whether an edge is longer than its place on the face wants.
func (skin *fineSkin) long(a, b int) bool {
	wanted := edgeWanted(mixPoint(skin.chart[a], skin.chart[b], .5))
	return !math.IsInf(wanted, 1) && skin.points[a].Sub(skin.points[b]).Len() >
		wanted*skin.human.spec.weather.coarser(wanted)
}

// add places the next corner, in the middle of an edge.
func (skin *fineSkin) add(a, b int) {
	number := len(skin.points)
	flat := geometry.Between(skin.flat[a], skin.flat[b], skin.normals[a], skin.normals[b])
	point := flat.Add(skin.out(skin.moved[number]))
	if skin.drawn[number] {
		point = skin.place(skin.chart[number])
	}
	skin.points = append(skin.points, point)
	skin.flat = append(skin.flat, flat)
	skin.normals = append(skin.normals, skin.normals[a].Add(skin.normals[b]).Unit())
}

// shaded is each corner's normal: the smooth skin's own, turned by what its
// relief adds. The smooth skin's facets are taken out, so they never show.
func (skin *fineSkin) shaded() []maths.Vec {
	var carved, plain []maths.Vec
	var both sync.WaitGroup
	both.Go(func() { carved = geometry.UnitNormals(skin.points, skin.faces) })
	both.Go(func() { plain = geometry.UnitNormals(skin.flat, skin.faces) })
	both.Wait()
	normals := make([]maths.Vec, len(skin.normals))
	for i, smooth := range skin.normals {
		normals[i] = smooth.Add(carved[i]).Sub(plain[i])
		if skin.drawn[i] || normals[i].Len() < 1e-6 {
			normals[i] = carved[i]
		}
	}
	return normals
}
