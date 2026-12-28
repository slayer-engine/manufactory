package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/assembly"
)

const (
	mainBoreRadius   = .121
	mainBearingHalf  = .078
	pistonRingRadius = .477
	boreLinerBottom  = .91
)

// fit checks the sampled pins, rods, pistons and installed engine joints.
func (row VEngineAssembly) fit(frame vEngineSample) assembly.FitReport {
	e, b := row.layout, row.layout.bore
	tol := engineFitTolerance()
	crank := &assembly.Assembly{Name: "crankshaft", Frame: frame.crank, Mounts: map[string]assembly.Mount{}}
	rotating := &assembly.Assembly{Name: rotatingAssembly, Children: []*assembly.Assembly{crank}}
	block := &assembly.Assembly{Name: "crankcase", Mounts: map[string]assembly.Mount{"mount": {}}}
	short := &assembly.Assembly{Name: shortBlock, Children: []*assembly.Assembly{rotating, block},
		Exported: []assembly.ExportedMount{engineExport("mount", block, "mount", assembly.Mount{})}}
	for i := range e.spec.Cylinders / 2 {
		prefix := fmt.Sprintf("throw-%d-", i+1)
		units := row.throw.addLinkage(rotating, crank, frame.throws[i], row.pinFrames(i), prefix)
		if !row.hasBlock() {
			continue
		}
		for bankIndex, side := range []float64{-1, 1} {
			piston := units[bankIndex].piston
			name := piston.Name + "-guide"
			ring := assembly.Mount{
				Frame:    maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, -math.Pi/2), 1),
				Cylinder: &assembly.Cylinder{Role: assembly.Pin, RadiusM: pistonRingRadius * b, SpanM: [2]float64{.238 * b, throwWristDepth * b}},
			}
			piston.Mounts = map[string]assembly.Mount{"ring-envelope": ring}
			ring.Frame = ring.Frame.Within(piston.Frame)
			rotating.Exported = append(rotating.Exported, engineExport(name, piston, "ring-envelope", ring))

			base := e.bank(side)
			base.Origin = base.Out(maths.V(0, -assembledBankDatum*b, e.station(i)))
			guide := assembly.Mount{
				Frame:    maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, -math.Pi/2), 1).Within(base),
				Cylinder: &assembly.Cylinder{Role: assembly.Bore, RadiusM: .5 * b, SpanM: [2]float64{boreLinerBottom * b, e.stroke + (assembledBankDatum+engineHeadDeck)*b}},
			}
			block.Mounts[name] = guide
			short.Mates = append(short.Mates, assembly.Mate{Name: name,
				A:         assembly.MountRef{Child: rotating.Name, Name: name},
				B:         assembly.MountRef{Child: block.Name, Name: name},
				Tolerance: tol, EngagementM: .141 * b})
		}
	}
	if !row.hasBlock() {
		return assembly.CheckReference(rotating)
	}
	for j := range e.spec.Cylinders/2 + 1 {
		z := row.mainZ(j)
		name := fmt.Sprintf("main-%d", j+1)
		local := cylinderMount(maths.V(0, 0, z), assembly.Pin, throwMainRadius*b, mainBearingHalf*b)
		crank.Mounts[name] = local
		local.Frame = local.Frame.Within(frame.crank)
		rotating.Exported = append(rotating.Exported, engineExport(name, crank, name, local))
		block.Mounts[name] = cylinderMount(maths.V(0, e.crankAxisY(), z), assembly.Bore, mainBoreRadius*b, mainBearingHalf*b)
		short.Mates = append(short.Mates, assembly.Mate{Name: name,
			A:         assembly.MountRef{Child: rotating.Name, Name: name},
			B:         assembly.MountRef{Child: block.Name, Name: name},
			Tolerance: tol, EngagementM: 2*mainBearingHalf*b - engineFitPos/10})
	}
	for bank, side := range []float64{-1, 1} {
		name := []string{"left-deck", "right-deck"}[bank]
		built := assembly.Mount{Frame: e.headFrame(side)}
		block.Mounts[name] = built
		short.Exported = append(short.Exported, engineExport(name, block, name, built))
	}
	if !row.hasHeads() {
		return assembly.CheckReference(short)
	}
	long := &assembly.Assembly{Name: longBlock, Children: []*assembly.Assembly{short},
		Exported: []assembly.ExportedMount{engineExport("mount", short, "mount", assembly.Mount{})}}
	for bank, side := range []float64{-1, 1} {
		name := []string{"left-deck", "right-deck"}[bank]
		long.Exported = append(long.Exported, engineExport(name, short, name, block.Mounts[name]))
		head := &assembly.Assembly{Name: name + "-head", Frame: e.component("cylinder-head", side, 0).ref.Installed,
			Mounts: map[string]assembly.Mount{"deck": {}}}
		long.Children = append(long.Children, head)
		long.Mates = append(long.Mates, assembly.Mate{Name: name,
			A: assembly.MountRef{Child: short.Name, Name: name},
			B: assembly.MountRef{Child: head.Name, Name: "deck"}, Tolerance: tol})
	}
	if row.view == longBlock {
		return assembly.CheckReference(long)
	}
	engine := &assembly.Assembly{Name: assembledEngine, Children: []*assembly.Assembly{long},
		Exported: []assembly.ExportedMount{engineExport("mount", long, "mount", assembly.Mount{})}}
	for _, name := range []string{"left-deck", "right-deck"} {
		engine.Exported = append(engine.Exported, engineExport(name, long, name, block.Mounts[name]))
	}
	return assembly.CheckReference(engine)
}

// engineExport exports a child attachment for the engine’s assembly fit report.
func engineExport(name string, node *assembly.Assembly, childName string, expected assembly.Mount) assembly.ExportedMount {
	return assembly.ExportedMount{Name: name, Child: assembly.MountRef{Child: node.Name, Name: childName}, Expected: expected,
		Tolerance: assembly.Tolerance{FrameTolerance: engineFitTolerance(), RadiusTolM: engineFitPos, SpanTolM: engineFitPos}}
}
