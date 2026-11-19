package manufacture

import "testing"

func TestWalrusFresh1Constructs(t *testing.T) {
	for _, yaw := range []float64{0, .8} {
		p, e := WalrusFresh1(yaw, 0)
		if e != nil {
			t.Fatal(e)
		}
		if len(p) != 59 {
			t.Fatalf("got %d parts", len(p))
		}
	}
}
