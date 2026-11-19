package manufacture

import "testing"

func TestWalrusFresh2Construction(t *testing.T) {
	for _, p := range []struct{ yaw, phase float64 }{{0, 0}, {.8, 0}, {.28, 1.57079632679}} {
		if _, e := WalrusFresh2(p.yaw, p.phase); e != nil {
			t.Fatal(e)
		}
	}
}
