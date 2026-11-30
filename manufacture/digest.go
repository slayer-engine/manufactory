package manufacture

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// digestWord is the width of one number or integer written into a digest.
const digestWord = 8

// digestNoMaterial is what a digest holds for a thing with no material.
const digestNoMaterial = -1

// Boxed counts the shapes a digest could not read inside, by type name.
type Boxed map[string]int

// Line is what a kind made from a seed comes to, in one line: how many
// things it made and their digest, or the refusal and why. A refusal that
// changes shows as a changed line, as a changed object does.
func Line(row Kind, from uint64, boxed Boxed) string {
	grown, err := makeOf(row, sow(from))
	if err != nil {
		return "refused " + err.Error()
	}
	made, err := grown.Things(maths.Subspace{})
	if err != nil {
		return "refused " + err.Error()
	}
	return fmt.Sprintf("%d %s", len(made), Digest(made, boxed))
}

// Digest is the SHA-256, in hex, of everything that was made: how many
// things, and for each its material's name and look, its placement, and
// every corner and face of its meshes. Two runs that give the same digest
// made the same object, byte for byte.
//
// A shape that is not a mesh is named and boxed, and counted in boxed, so
// that a digest which cannot see inside one says so rather than hashing an
// address.
func Digest(made []thing.Thing, boxed Boxed) string {
	sum := sha256.New()
	out := digestWriter{sum, boxed}
	out.whole(len(made))
	for _, one := range made {
		out.material(one.Material)
		out.space(one.At(0))
		if group, ok := one.Shape.(*shape.MeshGroup); ok {
			for _, member := range group.Members() {
				out.space(member.Space)
				out.prototype(member.Mesh)
			}
			continue
		}
		out.prototype(one.Shape)
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// digestWriter is a hash that takes numbers by their bits, and counts the
// shapes that were named and boxed, not read.
type digestWriter struct {
	io.Writer
	boxed Boxed
}

// number writes one float by its bits.
func (out digestWriter) number(value float64) {
	var bits [digestWord]byte
	binary.LittleEndian.PutUint64(bits[:], math.Float64bits(value))
	out.Write(bits[:])
}

// whole writes one integer.
func (out digestWriter) whole(value int) {
	var bits [digestWord]byte
	binary.LittleEndian.PutUint64(bits[:], uint64(value))
	out.Write(bits[:])
}

// vector writes a point.
func (out digestWriter) vector(point maths.Vec) {
	out.number(point.X)
	out.number(point.Y)
	out.number(point.Z)
}

// space writes a placement.
func (out digestWriter) space(place maths.Subspace) {
	out.vector(place.Origin)
	out.vector(place.Orientation.Out(maths.XAxis))
	out.vector(place.Orientation.Out(maths.YAxis))
	out.vector(place.Orientation.Out(maths.ZAxis))
	out.number(place.Scale)
}

// points writes corners and the faces over them.
func (out digestWriter) points(corners []maths.Vec, faces [][3]int) {
	out.whole(len(corners))
	for _, corner := range corners {
		out.vector(corner)
	}
	out.whole(len(faces))
	for _, face := range faces {
		for _, corner := range face {
			out.whole(corner)
		}
	}
}

// prototype writes one mesh of either kind. A shape that is no mesh is
// named and boxed, and counted.
func (out digestWriter) prototype(held shape.Shape) {
	switch held := held.(type) {
	case *mesh.Mesh:
		out.points(held.Points(), held.Faces())
	case *shape.Mesh:
		out.points(held.Vertices, held.Faces)
	default:
		out.boxed[fmt.Sprintf("%T", held)]++
		box := held.Bounds()
		fmt.Fprint(out, typeName(held))
		out.vector(box.Min)
		out.vector(box.Max)
	}
}

// material writes what names a material.
func (out digestWriter) material(held *thing.Material) {
	if held == nil {
		out.whole(digestNoMaterial)
		return
	}
	fmt.Fprintf(out, "%s|%v|%v|%s", held.Name, held.Colour, held.Glow,
		typeName(held.Texture))
	if held.Texture == nil {
		return
	}
	for _, point := range textureProbes {
		fmt.Fprintf(out, "%v", held.Texture.At(point))
	}
}

// textureProbes are the places a texture is asked its colour, so that two
// textures that differ in what they paint differ in the digest.
var textureProbes = []maths.Vec{
	maths.V(0, 0, 0), maths.V(.3, .1, -.2), maths.V(-1.1, .5, .9),
	maths.V(2.2, -.7, 1.3), maths.V(.91, .17, .4), maths.V(.05, 3.1, -2.4),
}

// typeName is the name of a value's type without the package that holds
// it, so that moving a type to another package does not change a digest.
func typeName(value any) string {
	name := fmt.Sprintf("%T", value)
	return name[strings.LastIndex(name, ".")+1:]
}
