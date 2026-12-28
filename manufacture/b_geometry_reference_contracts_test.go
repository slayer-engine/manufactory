// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// This is an authored CPU catalogue compatibility record for Darwin/ARM64.
// It holds geometry, normals, prototype sharing, poses, physical bounds and
// materials across the assembly refactor. It is not a physical validation
// of plants or an exact-pixel GPU comparison. The original 144 entries and
// their provenance are unchanged; additions have separate files and producer
// records, captured after their independent geometry checks.
//
// The digest here is built on every machine, since a test may set two
// digests made on one machine against each other. The records are
// Darwin/ARM64's, and the tests that read them are built only there.

func referenceWrite(h hash.Hash, values any) {
	if err := binary.Write(h, binary.LittleEndian, values); err != nil {
		panic(err)
	}
}
func referenceVector(h hash.Hash, point maths.Vec) {
	var buf [24]byte
	h.Write(appendVector(buf[:0], point))
}

// appendVector preserves the record's little-endian float bits without
// reflecting over an array and allocating a buffer for every mesh corner.
func appendVector(buf []byte, point maths.Vec) []byte {
	buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(point.X))
	buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(point.Y))
	return binary.LittleEndian.AppendUint64(buf, math.Float64bits(point.Z))
}

func referenceSpace(h hash.Hash, pose maths.Subspace) {
	referenceVector(h, pose.Origin)
	referenceWrite(h, pose.Scale)
	for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		referenceVector(h, pose.Orientation.Out(axis))
	}
}
func referenceGeometry(h hash.Hash, solid shape.Shape, seen map[shape.Shape]int) {
	if index, exists := seen[solid]; exists {
		referenceWrite(h, int64(index))
		return
	}
	index := len(seen)
	seen[solid] = index
	referenceWrite(h, int64(-1-index))
	switch made := solid.(type) {
	case *mesh.Mesh:
		referenceWrite(h, byte(1))
		referenceCount(h, made.FaceCount())
		var face [3*24 + 1 + 3*24]byte // corners, smooth flag, optional normals
		for i := range made.FaceCount() {
			a, b, c := made.Corners(i)
			buf := appendVector(face[:0], a)
			buf = appendVector(buf, b)
			buf = appendVector(buf, c)
			normals, smooth := made.CornerNormals(i)
			if smooth {
				buf = append(buf, 1)
				for _, normal := range normals {
					buf = appendVector(buf, normal)
				}
			} else {
				buf = append(buf, 0)
			}
			h.Write(buf)
		}
	case *shape.Mesh:
		referenceWrite(h, byte(2))
		referenceCount(h, len(made.Faces))
		var triangle [3 * 24]byte
		for _, face := range made.Faces {
			buf := triangle[:0]
			for _, corner := range face {
				buf = appendVector(buf, made.Vertices[corner])
			}
			h.Write(buf)
		}
		referenceWrite(h, made.Smooth)
		referenceCount(h, len(made.Normals))
		for _, normal := range made.Normals {
			h.Write(appendVector(triangle[:0], normal))
		}
	case shape.Tube:
		referenceWrite(h, byte(5))
		referenceWrite(h, [3]float64{made.Radius, made.Thick, made.Height})
	case shape.Sphere:
		referenceWrite(h, byte(4))
		referenceWrite(h, made.Radius)
	case *shape.MeshGroup:
		members := made.Members()
		referenceWrite(h, byte(3))
		referenceCount(h, len(members))
		for _, member := range members {
			referenceSpace(h, member.Space)
			referenceGeometry(h, member.Mesh, seen)
		}
	default:
		panic(fmt.Sprintf("unrecorded manufactured shape %T", solid))
	}
}

// referenceCount writes a count as the 64-bit integer the record keeps.
func referenceCount(into hash.Hash, count int) {
	referenceWrite(into, int64(count))
}

// referenceEpoch is defined as the stationary specimen's zero time.
const referenceEpoch = 0

// referenceAbsent and referencePresent are defined material record tags.
const referenceAbsent, referencePresent = 0, 1

// referenceMaterialFields is defined by RGB, glow RGB, gloss and index.
const referenceMaterialFields = 8

// referenceDigest is the record's hash of a specimen, for checking a
// row and for writing a new addition's rows.
func referenceDigest(t *testing.T, made good) string {
	t.Helper()
	// Preserve the original record's valid zero-value placement exactly.
	var placement maths.Subspace
	things, err := made.Things(placement)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.New()
	bounds := made.Bounds()
	referenceVector(fingerprint, bounds.Min)
	referenceVector(fingerprint, bounds.Max)
	count := int64(len(things))
	referenceWrite(fingerprint, count)
	shared := map[shape.Shape]int{}
	for _, thing := range things {
		referenceSpace(fingerprint, thing.At(referenceEpoch))
		referenceGeometry(fingerprint, thing.Shape, shared)
		material := thing.Material
		if material == nil {
			referenceWrite(fingerprint, byte(referenceAbsent))
			continue
		}
		referenceWrite(fingerprint, byte(referencePresent))
		nameLength := int64(len(material.Name))
		referenceWrite(fingerprint, nameLength)
		if _, err := fingerprint.Write([]byte(material.Name)); err != nil {
			t.Fatal(err)
		}
		values := [referenceMaterialFields]float64{
			material.Colour.R, material.Colour.G, material.Colour.B,
			material.Glow.R, material.Glow.G, material.Glow.B,
			material.Gloss, material.Index}
		referenceWrite(fingerprint, values)
	}
	return fmt.Sprintf("%x", fingerprint.Sum(nil))
}
