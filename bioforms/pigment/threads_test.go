// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pigment

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// everywhere is a region with no edge.
func everywhere(maths.Vec, float64) float64 { return 1 }

// strands is a small net of threads over a square centimetre.
func strands() Threads {
	return Threads{Seed: 3, Count: 40, Length: .006, Radius: .0001, Wander: .7,
		Least: maths.V(0, 0, .05), Most: maths.V(.01, .01, .1), Region: MaskFunc(everywhere)}
}

// shown is the mean coverage over the square, looked at with one footprint.
func shown(mask Mask, depth, footprint float64) float64 {
	const steps = 400
	var total float64
	for i := range steps {
		for j := range steps {
			total += mask.Coverage(maths.V(.01*(float64(i)+.5)/steps,
				.01*(float64(j)+.5)/steps, depth), footprint)
		}
	}
	return total / (steps * steps)
}

// TestThreadsAreThinAndThere
//
//	tests: NewThreads, threadNet.Coverage
//	behaviour: the threads cover a little of the square, and as much of it on
//	  the whole when the pixel is wider than they are
//	ft:id=bioforms.pigment.threads_are_thin_and_there
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestThreadsAreThinAndThere(t *testing.T) {
	mask, err := NewThreads(strands())
	if err != nil {
		t.Fatal(err)
	}
	near, far := shown(mask, .07, 0), shown(mask, .07, .0004)
	if near < .01 || near > .5 {
		t.Fatalf("the threads cover %.3f", near)
	}
	if far < near/2 || far > near*2 {
		t.Fatalf("from afar they cover %.3f, and %.3f close to", far, near)
	}
}

// TestThreadsKeepToTheirSkin
//
//	tests: NewThreads, threadNet.Coverage
//	behaviour: threads cover nothing behind their skin, and a net with no region or count is refused
//	anti-test: nothing shows behind the least depth, and a spec with no region
//	  or no count is refused
//	ft:id=bioforms.pigment.threads_keep_to_their_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestThreadsKeepToTheirSkin(t *testing.T) {
	mask, err := NewThreads(strands())
	if err != nil {
		t.Fatal(err)
	}
	if behind := shown(mask, .01, 0); behind != 0 {
		t.Errorf("behind the skin they cover %.3f", behind)
	}
	bare, none := strands(), strands()
	bare.Region, none.Count = nil, 0
	for _, wrong := range []Threads{bare, none} {
		if _, err := NewThreads(wrong); err == nil {
			t.Error("a net that cannot be grown was taken")
		}
	}
}
