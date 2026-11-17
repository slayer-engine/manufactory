package manufacture

import (
	"embed"
	"encoding/binary"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// NASA VTAD model, with transforms baked, eight non-manifold faces removed,
// texture materials approximated as flat colours. See SOURCES.md.
//
//go:embed new-horizons-vtad/*.stl
var newHorizonsVTADData embed.FS

type newHorizonsVTAD struct{}
type newHorizonsVTADPart struct{ data []byte }

func (p newHorizonsVTADPart) skin(_ cut) surface {
	n := int(binary.LittleEndian.Uint32(p.data[80:84]))
	out := make(surface, n)
	const scale = 2.1 / (.9442630410194397 + .9435498714447021)
	for i := 0; i < n; i++ {
		for v := 0; v < 3; v++ {
			k := 84 + i*50 + 12 + v*12
			x := float64(math.Float32frombits(binary.LittleEndian.Uint32(p.data[k : k+4])))
			y := float64(math.Float32frombits(binary.LittleEndian.Uint32(p.data[k+4 : k+8])))
			z := float64(math.Float32frombits(binary.LittleEndian.Uint32(p.data[k+8 : k+12])))
			out[i][v] = maths.V(x*scale, y*scale, z*scale)
		}
	}
	return out
}
func (row newHorizonsVTAD) madeAt(from seed, _ string) (good, error) { return row.made(from) }
func (newHorizonsVTAD) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	a := &instrumentAssembly{object: good{dressed: looks{
		body:           thing.Polished("gold blanket", maths.RGB(.5, .3, .07), .2, 1.7),
		spaceStructure: thing.Diffuse("dish", maths.Grey(.68)),
		spaceFoil:      thing.Diffuse("instruments and generator", maths.Grey(.09)),
	}}}
	entries, err := newHorizonsVTADData.ReadDir("new-horizons-vtad")
	if err != nil {
		return good{}, err
	}
	for _, entry := range entries {
		data, e := newHorizonsVTADData.ReadFile("new-horizons-vtad/" + entry.Name())
		if e != nil {
			return good{}, e
		}
		m := spaceFoil
		if entry.Name() == "foil_gold-0.stl" {
			m = body
		}
		if entry.Name() == "AO_dish-0.stl" {
			m = spaceStructure
		}
		a.add(newHorizonsVTADPart{data}, maths.Local(), m)
	}
	bounds := maths.SegmentBox(maths.V(-2, -1, -2), maths.V(2, 2, 3), 0)
	out, err := a.finish(bounds)
	if err != nil {
		return good{}, err
	}
	return *out, nil
}
