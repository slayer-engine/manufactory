package manufacture

import "testing"

// The splitmix constants hillside uses to mix a scene's seed and a thing's
// seed into the seed the thing is made from.
const (
	mixStep  = 0x9e3779b97f4a7c15
	mixFirst = 0xbf58476d1ce4e5b9
	mixLast  = 0x94d049bb133111eb
)

// orbitSeed is the seed of sets/scavenged-orbit.yaml's one thing, as
// hillside's placement.Seed mixes it for hillside's scene seed of 1, which
// the set does not change, and a thing seed of 55. It is written out here
// because that package imports this one.
func orbitSeed() uint64 {
	scene, object := uint64(1), uint64(55)
	mixed := scene ^ ((object + 1) * mixStep)
	mixed ^= mixed >> 30
	mixed *= mixFirst
	mixed ^= mixed >> 27
	mixed *= mixLast
	return mixed ^ mixed>>31
}

// The cluster the orbit set draws is logged: its parts, and the people it
// holds and how crowded that is, for the set's comment.
func TestTheClusterOfTheOrbitSetSaysWhoLivesInIt(t *testing.T) {
	laid, err := laidOut(sow(orbitSeed()), "hull")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(laid.report())
	have := laid.plan.Interior.Occupancy(laid.cluster.Volume)
	if len(laid.parts) != 12 || !(have.Occupants > 0) {
		t.Errorf("%d parts holding %v", len(laid.parts), have)
	}
}
