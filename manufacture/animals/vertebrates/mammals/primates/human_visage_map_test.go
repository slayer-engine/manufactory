// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
)

// mapped is the usual head's skin, its chart, and the map of the one on the
// other.
func mapped(t *testing.T) (skin visage.Skin, chart []maths.Vec, face *faceMap) {
	t.Helper()
	known, err := theVisageSkin()
	if err != nil {
		t.Fatal(err)
	}
	usual, err := visage.New(visage.Person{})
	if err != nil {
		t.Fatal(err)
	}
	if skin, err = usual.Skin(visageLevels); err != nil {
		t.Fatal(err)
	}
	if face, err = theFaceMap(); err != nil {
		t.Fatal(err)
	}
	return skin, known.chart, face
}

// stretch is how untrue lengths on the side of the nose are where some map lays
// them: the mean, over the edges there, of how many times too long or too short
// each is.
func stretch(skin visage.Skin, chart []maths.Vec, laid func(maths.Vec) (maths.Vec, bool)) float64 {
	middle, sum, count := referenceMarks().noseBridge.Add(maths.V(.008, 0, 0)), 0.0, 0.0
	for _, face := range skin.Faces {
		a, b := face[0], face[1]
		if chart[a].Z < .07 || around(chart[a], middle, .008, .012) < .5 {
			continue
		}
		from, known := laid(chart[a])
		to, also := laid(chart[b])
		long := skin.Points[a].Sub(skin.Points[b]).Len() * millimetre
		if known && also && long > 1e-5 {
			ratio := max(1e-3, from.Sub(to).Len()/long)
			sum, count = sum+max(ratio, 1/ratio), count+1
		}
	}
	return sum / count
}

// TestTheMapIsTrueToTheSkin
//
//	tests: theFaceMap, faceMap.at, faceMap.lay
//	behaviour: the map finds the places of the usual head's skin from their
//	  places on the chart, and keeps lengths on the side of the nose, so that a
//	  mark made round by it is round there
//	ft:id=manufacture.primates.visage_map.the_map_is_true_to_the_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheMapIsTrueToTheSkin(t *testing.T) {
	const near, most = .0004, .05 // metres, and the share that may be farther off
	skin, chart, face := mapped(t)
	marks, count, off := referenceMarks(), 0, 0
	for i, at := range chart {
		if marks.freckled(at, 1) < .2 || at.Y < marks.chin.Y {
			continue
		}
		on, behind, known := face.at(at)
		if !known || behind > near {
			continue // under the wing of the nose, or in it
		}
		count++
		if on.Sub(skin.Points[i].Scale(millimetre)).Len() > near {
			off++
		}
	}
	if count < 1000 || float64(off) > most*float64(count) {
		t.Errorf("%d of %d places are off", off, count)
	}
	byMap := stretch(skin, chart, func(at maths.Vec) (maths.Vec, bool) {
		on, _, known := face.at(at)
		return on, known
	})
	if byMap > 1.15 {
		t.Errorf("the map makes the side of the nose untrue by %.2f", byMap)
	}
}

// TestTheChartIsNotTrueToTheNose
//
//	tests: stretch
//	behaviour: the ruler finds that the chart itself, where marks were laid
//	  before, is not true to lengths on the side of a visage's nose
//	anti-test of: TestTheMapIsTrueToTheSkin
//	ft:id=manufacture.primates.visage_map.the_chart_is_not_true_to_the_nose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheChartIsNotTrueToTheNose(t *testing.T) {
	skin, chart, _ := mapped(t)
	byChart := stretch(skin, chart, func(at maths.Vec) (maths.Vec, bool) { return at, true })
	if byChart < 1.2 {
		t.Errorf("the chart is untrue to the side of the nose by only %.2f", byChart)
	}
}

// TestTheMapKnowsNoMoreThanTheFace
//
//	tests: faceMap.at
//	behaviour: a place off the face, or that is no number, is not known, and one
//	  behind the skin is said to be
//	anti-test of: TestTheMapIsTrueToTheSkin
//	ft:id=manufacture.primates.visage_map.the_map_knows_no_more_than_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheMapKnowsNoMoreThanTheFace(t *testing.T) {
	_, _, face := mapped(t)
	for _, away := range []maths.Vec{{X: .3, Y: 1.55}, {Y: 1.2}, {Y: 1.9}, {X: -.2, Y: 1.5},
		{X: mapSide, Y: mapHigh}} {
		if _, _, known := face.at(away); known {
			t.Errorf("%v is on the face", away)
		}
	}
	const deep = .004 // metres
	cheek := referenceMarks().cheekbone
	_, first, known := face.at(cheek)
	_, second, _ := face.at(cheek.Sub(maths.V(0, 0, deep)))
	if !known || second-first < .99*deep {
		t.Errorf("%g m farther in is %g m behind", deep, second-first)
	}
}
