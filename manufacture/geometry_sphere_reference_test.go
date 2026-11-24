package manufacture

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"github.com/janearc/slayer/scene/shape"
)

func TestGeometryReferenceRecordsSphereRadius(t *testing.T) {
	// Fresh shape marker -1, sphere tag 4, IEEE-754 radius 1.0, little endian.
	want := sha256.Sum256([]byte{
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		0x04, 0, 0, 0, 0, 0, 0, 0xf0, 0x3f,
	})
	record := func(radius float64) []byte {
		h := sha256.New()
		referenceGeometry(h, shape.Sphere{Radius: radius}, map[shape.Shape]int{})
		return h.Sum(nil)
	}
	if got := record(1); !bytes.Equal(got, want[:]) {
		t.Fatalf("radius 1 record %x, want %x", got, want)
	}
	if bytes.Equal(record(1), record(2)) {
		t.Fatal("different sphere radii produced the same record")
	}
}
