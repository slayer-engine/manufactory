package manufacture

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestGadgetMechanismCensus(t *testing.T) {
	webb, err := KindNamed("webb")
	if err != nil {
		t.Fatal(err)
	}
	reference, err := MakeWithComplexity(webb, sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	var measured Maturity
	measured.measure(reference)
	t.Logf("Webb quick: %d parts, %d connected pieces", measured.Parts, measured.Pieces)
	for name, row := range propulsionBook() {
		t.Run(name, func(t *testing.T) {
			view, err := row.load()
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(kind{name: name, how: row}, sow(1), "quick")
			if err != nil {
				t.Fatal(err)
			}
			var receipt Maturity
			receipt.measure(made)
			if receipt.Parts < measured.Parts || receipt.Pieces != receipt.Parts {
				t.Fatalf("below Webb floor: %d parts %d pieces", receipt.Parts, receipt.Pieces)
			}
			var moving int
			poses := []time.Duration{0, 113 * time.Millisecond, -440 * time.Millisecond, time.Second / 3, 2 * time.Second / 3, time.Second, 4 * time.Second / 3, 5 * time.Second / 3, 0}
			for i, part := range made.native {
				base := part.Motion.At(0)
				piece := view.parts[i]
				move := false
				for _, at := range poses {
					pose := part.Motion.At(at)
					move = move || pose != base
					for _, corner := range mechanismBoxCorners(part.Shape.Bounds()) {
						point := pose.Out(corner)
						if !insideMechanismBound(view.bounds, point) {
							t.Fatalf("%s escaped at %v: %v %v", piece.path, at, point, view.bounds)
						}
					}
				}
				if part.Motion.At(0) != base || move != piece.animated {
					t.Fatalf("%s replay or motion mismatch", piece.path)
				}
				if move {
					moving++
				}
			}
			if moving == 0 || moving == receipt.Parts {
				t.Fatal("expected stationary housings and driven parts")
			}
			spec, err := readEmbeddedMechanism(row.file)
			if err != nil {
				t.Fatal(err)
			}
			for _, component := range []string{"cutaway", "exploded", spec.Parts[0].ID} {
				chosen, err := mechanismSelection(spec, component)
				if err != nil {
					t.Fatal(err)
				}
				built, err := chosen.madeAt(sow(1), "quick")
				if err != nil {
					t.Fatal(err)
				}
				if len(built.native) == 0 {
					t.Fatal("empty selected assembly")
				}
			}
			t.Logf("%d parts, %d pieces, %d motion-driven", receipt.Parts, receipt.Pieces, moving)
		})
	}
}

func insideMechanismBound(box maths.Box, p maths.Vec) bool {
	const slack = 1e-8
	return p.X >= box.Min.X-slack && p.X <= box.Max.X+slack &&
		p.Y >= box.Min.Y-slack && p.Y <= box.Max.Y+slack &&
		p.Z >= box.Min.Z-slack && p.Z <= box.Max.Z+slack
}

func TestGadgetMechanismCrankpinAndWristPinShareTheirSeats(t *testing.T) {
	for _, name := range []string{"toyota-2jz-gte", "nissan-l28et", "nissan-vr38dett-nismo", "nhra-top-fuel-500"} {
		t.Run(name, func(t *testing.T) {
			view, err := propulsionBook()[name].load()
			if err != nil {
				t.Fatal(err)
			}
			parts := map[string]mechanismPart{}
			for _, part := range view.parts {
				parts[part.path] = part
			}
			for path, big := range parts {
				root, ok := strings.CutSuffix(path, "/connecting-rod/big-end")
				if !ok {
					continue
				}
				label := strings.TrimPrefix(root, "cranktrain/")
				bank, station, _ := strings.Cut(label, "-cylinder-")
				journal, ok := parts["cranktrain/crankshaft/"+bank+"-pin-"+station]
				if !ok {
					t.Fatal("missing crankpin", path)
				}
				little := parts[root+"/connecting-rod/little-end"]
				wrist := parts[root+"/piston/wrist-pin"]
				length := little.frames[len(little.frames)-1].trans.Origin.Z
				for _, at := range []time.Duration{-370 * time.Millisecond, 0, 198 * time.Millisecond, 831 * time.Millisecond} {
					b, p, s, w := big.motion.At(at), journal.motion.At(at), little.motion.At(at), wrist.motion.At(at)
					if b.Origin.Sub(p.Origin).Len() > 1e-8 || s.Origin.Sub(w.Origin).Len() > 1e-8 ||
						math.Abs(b.Origin.Sub(s.Origin).Len()-length) > 1e-8 ||
						math.Abs(math.Abs(b.Orientation.Z.Dot(p.Orientation.Z))-1) > 1e-8 ||
						math.Abs(math.Abs(s.Orientation.Z.Dot(w.Orientation.Z))-1) > 1e-8 ||
						big.solid.Bore <= journal.solid.Radius || little.solid.Bore <= wrist.solid.Radius {
						t.Fatal("opened joint at", at, "for", path, b, p, s, w)
					}
				}
			}
		})
	}
}

func TestGadgetMechanismRejectsBrokenDeclarations(t *testing.T) {
	raw, err := propulsionProfiles.ReadFile("propulsion/toyota-2jz-gte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []struct{ old, new, reason string }{
		{"crank: {hz: 1}", "crank: {hz: 0}", "invalid drive"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: missing, ratio: 1", "unknown drive"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: crank, ratio: 0", "invalid spin"},
		{"kind: spin, drive: crank, ratio: 1", "kind: spin, drive: crank, rate: 1", "field rate not found"},
		{"id: crankshaft", "id: Crank/Shaft", "valid id"},
	} {
		changed := strings.Replace(string(raw), no.old, no.new, 1)
		if changed == string(raw) {
			t.Fatal("invalid test case", no.old)
		}
		if _, err := ReadGadgetAssembly("test.yaml", []byte(changed), "cutaway"); err == nil || !strings.Contains(err.Error(), no.reason) {
			t.Fatalf("expected %q, got %v", no.reason, err)
		}
	}
	if _, err := ReadGadgetAssembly("test.yaml", raw, "cranktrain/no-such-shaft"); err == nil {
		t.Fatal("accepted absent component")
	}
}

func TestGadgetMechanismMountsAndProvisionedPoses(t *testing.T) {
	raw, err := propulsionProfiles.ReadFile("propulsion/nissan-l28et.yaml")
	if err != nil {
		t.Fatal(err)
	}
	mounted := []byte(strings.Replace(string(raw), "\nparts:\n", "\nmounts:\n  bench: {at: [1, 2, 3], rotate-deg: [90, 0, 0]}\nparts:\n", 1))
	row, err := ReadGadgetAssembly("checked.yaml", mounted, "cranktrain")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := GadgetAssemblyProvider(row)
	if err != nil {
		t.Fatal(err)
	}
	first, err := provider.MountsAndBounds(-time.Second, time.Second)
	if err != nil || !first.BoundKnown || first.Mounts["bench"].Origin != maths.V(1, 2, 3) {
		t.Fatalf("missing mount: %+v %v", first, err)
	}
	delete(first.Mounts, "bench")
	second, err := provider.MountsAndBounds(0, 0)
	if err != nil || second.Mounts["bench"].Origin != maths.V(1, 2, 3) {
		t.Fatal("mounts leaked mutable state")
	}
	pose, err := provider.PoseAt(-time.Second / 8)
	if err != nil || len(pose.Parts) < 35 || !strings.HasPrefix(pose.Parts[0].MeshID, "cranktrain/") {
		t.Fatalf("unavailable leaf poses, %v", err)
	}
}

func TestGadgetMechanismCrankWebsMeetJournals(t *testing.T) {
	const crank = "cranktrain/crankshaft/"
	for _, row := range propulsionBook() {
		view, err := row.load()
		if err != nil {
			t.Fatal(err)
		}
		parts := map[string]mechanismPart{}
		var mains []mechanismPart
		for _, part := range view.parts {
			parts[part.path] = part
			if strings.HasPrefix(part.path, crank+"main-journal-") {
				mains = append(mains, part)
			}
		}
		for _, pin := range view.parts {
			suffix, ok := strings.CutPrefix(pin.path, crank)
			bank, station, isPin := strings.Cut(suffix, "-pin-")
			if !ok || !isPin || bank == "shared" {
				continue
			}
			web, ok := parts[crank+bank+"-web-"+station]
			if !ok {
				t.Fatal("no outer web for", row.name, pin.path)
			}
			at := pin.motion.At(0)
			side := math.Copysign(1, web.motion.At(0).Origin.Z-at.Origin.Z)
			w := web.motion.At(0)
			contact := at.Out(maths.V(0, 0, side*pin.solid.Length*.49))
			local := w.In(contact)
			half := mechanismVec(web.solid.Size).Scale(.5)
			if !insideMechanismBound(maths.NewBox(half.Scale(-1), half), local) {
				t.Fatal(row.name, pin.path, "crankpin has no web overlap", local, half)
			}
			connected := false
			for _, main := range mains {
				placed := main.motion.At(0)
				lo := max(placed.Origin.Z-main.solid.Length/2, w.Origin.Z-half.Z)
				hi := min(placed.Origin.Z+main.solid.Length/2, w.Origin.Z+half.Z)
				if hi <= lo {
					continue
				}
				c := placed.Origin
				c.Z = (lo + hi) / 2
				connected = connected || insideMechanismBound(maths.NewBox(half.Scale(-1), half), w.In(c))
			}
			if !connected {
				t.Fatal(row.name, web.path, "does not reach a main journal")
			}
		}
	}
}

func TestGadgetMechanismNestedSpoolsHaveRadialClearance(t *testing.T) {
	var multiSpool int
	for _, row := range propulsionBook() {
		view, err := row.load()
		if err != nil {
			t.Fatal(err)
		}
		var shafts []mechanismPart
		for _, part := range view.parts {
			if strings.Count(part.path, "/") == 1 && strings.HasSuffix(part.path, "/drive-shaft") {
				shafts = append(shafts, part)
			}
		}
		if len(shafts) < 2 {
			continue
		}
		multiSpool++
		for _, outer := range shafts {
			op := outer.motion.At(0)
			for _, inner := range shafts {
				if outer.solid.Radius <= inner.solid.Radius {
					continue
				}
				ip := inner.motion.At(0)
				if math.Hypot(op.Origin.X-ip.Origin.X, op.Origin.Y-ip.Origin.Y) > 1e-9 ||
					outer.solid.Kind != "ring" || outer.solid.Bore <= inner.solid.Radius {
					t.Fatalf("%s: %s does not clear coaxial %s", row.name, outer.path, inner.path)
				}
				branch, _ := strings.CutSuffix(outer.path, "drive-shaft")
				for _, part := range view.parts {
					if !strings.HasPrefix(part.path, branch) || !strings.HasSuffix(part.path, "/disc") {
						continue
					}
					if part.solid.Kind != "ring" || part.solid.Bore <= inner.solid.Radius || part.solid.Bore >= outer.solid.Radius {
						t.Fatalf("%s: %s does not mount to its own spool around %s", row.name, part.path, inner.path)
					}
				}
			}
		}
	}
	if multiSpool == 0 {
		t.Fatal("no multi-spool assembly was checked")
	}
}
