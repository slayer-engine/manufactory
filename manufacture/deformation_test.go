package manufacture

import (
	"strings"
	"testing"
	"time"
)

type timedTestMaker struct{ calls *[]time.Duration }

func (maker timedTestMaker) made(seed) (good, error) { return good{}, nil }
func (maker timedTestMaker) madeAtTime(_ seed, _ string, at time.Duration) (good, error) {
	*maker.calls = append(*maker.calls, at)
	return good{}, nil
}

func TestDeformingKindIsOptInAndReceivesAbsoluteTime(t *testing.T) {
	var calls []time.Duration
	row := kind{name: "timed test", how: timedTestMaker{calls: &calls}}
	if !Deforms(row) {
		t.Fatal("timed kind was not recognized")
	}
	for _, at := range []time.Duration{time.Second, 2 * time.Second, time.Second} {
		if _, err := MakeAtTime(row, Sow(9), "quick", at); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 3 || calls[0] != time.Second || calls[1] != 2*time.Second || calls[2] != time.Second {
		t.Fatalf("wrong requested times: %v", calls)
	}
	static, err := KindNamed("can")
	if err != nil {
		t.Fatal(err)
	}
	if Deforms(static) {
		t.Fatal("static can was marked deforming")
	}
	if _, err := MakeAtTime(static, Sow(9), "quick", 0); err == nil || !strings.Contains(err.Error(), "no deforming skin") {
		t.Fatalf("static kind was silently animated: %v", err)
	}
	if _, err := MakeAtTime(row, Sow(9), "unknown", 0); err == nil {
		t.Fatal("invalid complexity was accepted")
	}
}
