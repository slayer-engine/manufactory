package manufacture

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/slayer-engine/scrith/maths"
)

// gaugeWallHabit names the layout doctrine a procedural wall of gauges follows.
// Like cities.Habit, it is a rule of arrangement rather than random noise:
//
//   - "bay": modular naval nuclear control room racks with vertical dividers,
//     header trim rails, analog dials above, and switch/lamp banks below.
//   - "cluster": subsystem clusters of one large primary gauge surrounded by
//     smaller satellite gauges and indicator lamps.
//   - "strip": horizontal instrument strips, edgewise bar gauges, and
//     annunciator matrix tiles.
//   - "accreted": organic refit panels (Captain Nemo / Architeuthis style) with
//     mixed brass bezels, dials, and warm amber Nixie-style readout tubes.
const (
	gaugeWallBay      = "bay"
	gaugeWallCluster  = "cluster"
	gaugeWallStrip    = "strip"
	gaugeWallAccreted = "accreted"

	// gaugeWallCrushLimit is the maximum crowding factor before bezels would
	// overlap their neighbours (mirroring cities/density.go's crush limit).
	gaugeWallCrushLimit = 1.25

	// gaugeWallMinCrowding keeps a wall visibly populated when set explicitly.
	gaugeWallMinCrowding = 0.2

	// gaugeWallMaxSites caps emitted instrument sites so very large bulkheads
	// stay fast to build and render on Metal.
	gaugeWallMaxSites = 256
)

// gaugeWallSpec mirrors vehiclePartSpec fields needed by the procedural layout.
type gaugeWallSpec struct {
	Width    float64
	Height   float64
	Depth    float64
	Habit    string
	Crowding float64
	Seed     uint64
	Finish   slot
}

// gaugeSite is one placed instrument slot on the bulkhead face (X, Y in metres,
// Z = 0 is the front face of the backing panel, +Z protrudes toward the viewer).
type gaugeSite struct {
	kind   string // "dial", "lamp", "switch", "strip", "nixie"
	x, y   float64
	w, h   float64
	seed   uint64
	accent slot
}

// checkGaugeWall validates a gauge-wall part and fills its defaults. Size is
// [width, height, depth] in metres and must be positive. An empty habit means
// bay, a zero crowding means 0.90, and a zero seed means 1; an unknown habit
// or a crowding outside the allowed range is an error.
func checkGaugeWall(spec vehiclePartSpec) (gaugeWallSpec, error) {
	w, h, d := spec.Size[0], spec.Size[1], spec.Size[2]
	if !vehicleDims(w, h, d) {
		return gaugeWallSpec{}, fmt.Errorf("gauge-wall requires positive size [width, height, depth]")
	}
	habit := spec.Habit
	if habit == "" {
		habit = gaugeWallBay
	}
	switch habit {
	case gaugeWallBay, gaugeWallCluster, gaugeWallStrip, gaugeWallAccreted:
	default:
		return gaugeWallSpec{}, fmt.Errorf("unknown gauge-wall habit %q (want bay, cluster, strip, or accreted)", habit)
	}
	crowding := spec.Crowding
	if crowding == 0 {
		crowding = 0.90
	}
	if crowding < gaugeWallMinCrowding || crowding > gaugeWallCrushLimit {
		return gaugeWallSpec{}, fmt.Errorf("gauge-wall crowding %v outside [%v, %v]",
			crowding, gaugeWallMinCrowding, gaugeWallCrushLimit)
	}
	seed := spec.Seed
	if seed == 0 {
		seed = 1
	}
	return gaugeWallSpec{
		Width: w, Height: h, Depth: d,
		Habit: habit, Crowding: crowding, Seed: seed,
	}, nil
}

// layoutGaugeWall lays out collision-free instrument sites across a bulkhead
// of Width × Height according to its habit, crowding, and deterministic seed.
func layoutGaugeWall(g gaugeWallSpec) []gaugeSite {
	margin := math.Min(math.Min(g.Width, g.Height)*0.06, 0.08)
	usableW := g.Width - 2*margin
	usableH := g.Height - 2*margin
	if usableW <= 0.05 || usableH <= 0.05 {
		return nil
	}

	var sites []gaugeSite
	switch g.Habit {
	case gaugeWallBay:
		sites = layoutGaugeBay(usableW, usableH, g.Crowding, g.Seed)
	case gaugeWallCluster:
		sites = layoutGaugeCluster(usableW, usableH, g.Crowding, g.Seed)
	case gaugeWallStrip:
		sites = layoutGaugeStrip(usableW, usableH, g.Crowding, g.Seed)
	case gaugeWallAccreted:
		sites = layoutGaugeAccreted(usableW, usableH, g.Crowding, g.Seed)
	}
	if len(sites) > gaugeWallMaxSites {
		sites = sites[:gaugeWallMaxSites]
	}
	return sites
}

// gaugeMemberStream returns the random stream for one instrument. The same
// seed and index always give the same sequence, so a site's look does not
// depend on how many other sites were laid out before it.
func gaugeMemberStream(seed uint64, index int) *rand.Rand {
	return rand.New(rand.NewPCG(seed, uint64(index)+1))
}

// layoutGaugeBay produces modular naval rack bays: upper analog dial rows,
// middle status lamps, and lower switch/control rows.
func layoutGaugeBay(w, h, crowding float64, seed uint64) []gaugeSite {
	cellW := 0.24 / math.Sqrt(crowding)
	cellH := 0.24 / math.Sqrt(crowding)
	cols := max(1, int(math.Floor(w/cellW)))
	rows := max(1, int(math.Floor(h/cellH)))
	dx := w / float64(cols)
	dy := h / float64(rows)

	var sites []gaugeSite
	idx := 0
	for r := range rows {
		// Row 0 is bottom; top ~70% are dials, middle-low are lamps, bottom is switches.
		fracY := (float64(r) + 0.5) / float64(rows)
		y := -h/2 + (float64(r)+0.5)*dy
		for c := range cols {
			x := -w/2 + (float64(c)+0.5)*dx
			rng := gaugeMemberStream(seed, idx)
			idx++
			kind := "dial"
			accent := showcaseMetal
			sw := math.Min(dx, dy) * 0.78
			sh := sw
			if rows >= 4 && fracY < 0.22 {
				kind = "switch"
				sw = dx * 0.42
				sh = dy * 0.55
			} else if rows >= 3 && fracY >= 0.22 && fracY < 0.38 {
				if rng.Float64() < 0.68 {
					kind = "lamp"
					sw = math.Min(dx, dy) * 0.42
					sh = sw
					if rng.Float64() < 0.35 {
						accent = showcaseRuby
					} else if rng.Float64() < 0.70 {
						accent = showcaseAmber
					} else {
						accent = showcaseGlass
					}
				}
			} else if rng.Float64() < 0.14 {
				// Occasional annunciator strip inside a dial row.
				kind = "strip"
				sw = dx * 0.80
				sh = dy * 0.42
				accent = showcaseAmber
			}
			sites = append(sites, gaugeSite{
				kind: kind, x: x, y: y, w: sw, h: sh,
				seed: seed ^ uint64(idx)*0x9e3779b97f4a7c15, accent: accent,
			})
		}
	}
	return sites
}

// layoutGaugeCluster groups each cell around one large primary dial with up to
// four corner satellite lamps/mini-dials.
func layoutGaugeCluster(w, h, crowding float64, seed uint64) []gaugeSite {
	clusterPitch := 0.54 / math.Sqrt(crowding)
	cols := max(1, int(math.Floor(w/clusterPitch)))
	rows := max(1, int(math.Floor(h/clusterPitch)))
	dx := w / float64(cols)
	dy := h / float64(rows)
	base := math.Min(dx, dy)

	var sites []gaugeSite
	idx := 0
	for r := range rows {
		cy := -h/2 + (float64(r)+0.5)*dy
		for c := range cols {
			cx := -w/2 + (float64(c)+0.5)*dx
			rng := gaugeMemberStream(seed, idx)
			idx++
			sites = append(sites, gaugeSite{
				kind: "dial", x: cx, y: cy,
				w: base * 0.52, h: base * 0.52,
				seed: seed ^ uint64(idx)*0xbf58476d1ce4e5b9, accent: showcaseBrass,
			})
			offset := base * 0.34
			for _, corner := range [][2]float64{{-1, 1}, {1, 1}, {-1, -1}, {1, -1}} {
				if rng.Float64() < 0.18 {
					continue
				}
				kind := "lamp"
				sz := base * 0.16
				accent := showcaseAmber
				if rng.Float64() < 0.35 {
					accent = showcaseRuby
				} else if rng.Float64() < 0.55 {
					kind = "dial"
					sz = base * 0.22
					accent = showcaseMetal
				}
				sites = append(sites, gaugeSite{
					kind: kind, x: cx + corner[0]*offset, y: cy + corner[1]*offset,
					w: sz, h: sz,
					seed: seed ^ uint64(idx+len(sites))*0x94d049bb133111eb, accent: accent,
				})
			}
		}
	}
	return sites
}

// layoutGaugeStrip creates horizontal rows of edgewise bar gauges and
// annunciator tiles alternating with compact indicator dials.
func layoutGaugeStrip(w, h, crowding float64, seed uint64) []gaugeSite {
	rowPitch := 0.18 / math.Sqrt(crowding)
	stripW := 0.44 / math.Sqrt(crowding)
	rows := max(1, int(math.Floor(h/rowPitch)))
	cols := max(1, int(math.Floor(w/stripW)))
	dx := w / float64(cols)
	dy := h / float64(rows)

	var sites []gaugeSite
	idx := 0
	for r := range rows {
		y := -h/2 + (float64(r)+0.5)*dy
		for c := range cols {
			x := -w/2 + (float64(c)+0.5)*dx
			rng := gaugeMemberStream(seed, idx)
			idx++
			kind := "strip"
			sw, sh := dx*0.84, dy*0.62
			accent := showcaseAmber
			if r%3 == 1 && rng.Float64() < 0.65 {
				kind = "lamp"
				sw = math.Min(dx*0.30, dy*0.56)
				sh = sw
				if rng.Float64() < 0.4 {
					accent = showcaseRuby
				} else {
					accent = showcaseGlass
				}
			} else if rng.Float64() < 0.25 {
				kind = "dial"
				d := math.Min(dx*0.48, dy*0.78)
				sw, sh = d, d
				accent = showcaseMetal
			}
			sites = append(sites, gaugeSite{
				kind: kind, x: x, y: y, w: sw, h: sh,
				seed: seed ^ uint64(idx)*0x9e3779b97f4a7c15, accent: accent,
			})
		}
	}
	return sites
}

// layoutGaugeAccreted packs mixed brass dials, Nixie numeric readout banks,
// and warning lamps organically without overlap (Nemo / Architeuthis refit).
func layoutGaugeAccreted(w, h, crowding float64, seed uint64) []gaugeSite {
	pitch := 0.25 / math.Sqrt(crowding)
	cols := max(1, int(math.Floor(w/pitch)))
	rows := max(1, int(math.Floor(h/pitch)))
	dx := w / float64(cols)
	dy := h / float64(rows)

	var sites []gaugeSite
	idx := 0
	for r := range rows {
		yBase := -h/2 + (float64(r)+0.5)*dy
		for c := range cols {
			xBase := -w/2 + (float64(c)+0.5)*dx
			rng := gaugeMemberStream(seed, idx)
			idx++
			// Slight deterministic jitter within cell clearance so bezels never collide.
			jx := (rng.Float64() - 0.5) * dx * 0.14
			jy := (rng.Float64() - 0.5) * dy * 0.14
			roll := rng.Float64()
			kind := "dial"
			sw, sh := math.Min(dx, dy)*(0.66+rng.Float64()*0.16), 0.0
			sh = sw
			accent := showcaseBrass
			switch {
			case roll < 0.28:
				kind = "nixie"
				sw = dx * 0.80
				sh = dy * 0.44
				accent = showcaseAmber
			case roll < 0.44:
				kind = "lamp"
				sw = math.Min(dx, dy) * 0.36
				sh = sw
				if rng.Float64() < 0.5 {
					accent = showcaseRuby
				} else {
					accent = showcaseAmber
				}
			case roll < 0.56:
				kind = "switch"
				sw = dx * 0.36
				sh = dy * 0.52
				accent = showcaseBrass
			}
			sites = append(sites, gaugeSite{
				kind: kind, x: xBase + jx, y: yBase + jy, w: sw, h: sh,
				seed: seed ^ uint64(idx)*0xd6e8feb86659fd93, accent: accent,
			})
		}
	}
	return sites
}

// gaugeWall emits the backing panel, perimeter frame rails, modular bay
// dividers (where appropriate), and every procedural instrument onto b.
func (b *showcaseBuild) gaugeWall(role slot, g gaugeWallSpec) {
	w, h, d := g.Width, g.Height, g.Depth
	// Backing panel sits from z = -d*0.55 to z = 0.
	backT := math.Max(d*0.55, 0.02)
	b.cuboid(role, maths.V(0, 0, -backT/2), maths.V(w, h, backT))

	// Perimeter bezel frame rails in brushed metal (or brass for accreted).
	railSlot := showcaseMetal
	if g.Habit == gaugeWallAccreted {
		railSlot = showcaseBrass
	}
	railT := min(max(math.Min(w, h)*0.035, 0.015), 0.06)
	railD := backT + math.Max(d*0.32, 0.015)
	b.cuboid(railSlot, maths.V(0, h/2-railT/2, railD/2-backT), maths.V(w, railT, railD))
	b.cuboid(railSlot, maths.V(0, -h/2+railT/2, railD/2-backT), maths.V(w, railT, railD))
	b.cuboid(railSlot, maths.V(-w/2+railT/2, 0, railD/2-backT), maths.V(railT, h, railD))
	b.cuboid(railSlot, maths.V(w/2-railT/2, 0, railD/2-backT), maths.V(railT, h, railD))

	// Vertical rack dividers for naval control room bays.
	if g.Habit == gaugeWallBay && w >= 1.2 {
		bays := max(2, int(math.Round(w/1.1)))
		for i := 1; i < bays; i++ {
			x := -w/2 + float64(i)*w/float64(bays)
			b.cuboid(showcaseGunmetal, maths.V(x, 0, d*0.14), maths.V(railT*0.7, h-2*railT, d*0.28))
		}
	}

	sites := layoutGaugeWall(g)
	bezelD := math.Max(d*0.45, 0.018)
	for _, s := range sites {
		rng := rand.New(rand.NewPCG(s.seed, 7))
		switch s.kind {
		case "dial":
			r := math.Min(s.w, s.h) / 2
			// Outer ring bezel
			b.cylindrical(s.accent, engineFrameAt(maths.V(s.x, s.y, bezelD*0.5)), r, r*0.78, bezelD, 0)
			// Bright dial face recessed slightly inside bezel
			faceD := bezelD * 0.45
			b.cylindrical(showcaseChrome, engineFrameAt(maths.V(s.x, s.y, faceD*0.5)), r*0.79, 0, faceD, 0)
			// Needle angled randomly between -130° and +130°
			angle := (rng.Float64()*260 - 130) * math.Pi / 180
			needleLen := r * 0.64
			needleT := math.Max(r*0.08, 0.004)
			pose := engineFrameAt(maths.V(
				s.x+math.Sin(angle)*needleLen*0.38,
				s.y+math.Cos(angle)*needleLen*0.38,
				faceD+needleT*0.5,
			))
			pose = maths.NewSubspace(pose.Origin, maths.Rotation(maths.ZAxis, -angle), 1)
			b.add(boxShape(needleT, needleLen, needleT), pose, showcaseDark)
			// Center pivot cap
			b.cylindrical(showcaseDark, engineFrameAt(maths.V(s.x, s.y, faceD+needleT*0.6)), r*0.11, 0, needleT*1.4, 0)
		case "lamp":
			r := math.Min(s.w, s.h) / 2
			b.cylindrical(showcaseMetal, engineFrameAt(maths.V(s.x, s.y, bezelD*0.35)), r, r*0.68, bezelD*0.7, 0)
			b.cylindrical(s.accent, engineFrameAt(maths.V(s.x, s.y, bezelD*0.55)), r*0.70, 0, bezelD*0.55, 0)
		case "switch":
			plateW, plateH := s.w, s.h
			b.cuboid(showcaseGunmetal, maths.V(s.x, s.y, bezelD*0.22), maths.V(plateW, plateH, bezelD*0.44))
			tilt := -0.45
			if rng.Float64() < 0.5 {
				tilt = 0.45
			}
			leverH := math.Min(plateH*0.55, bezelD*1.1)
			leverT := math.Max(plateW*0.16, 0.006)
			pose := maths.NewSubspace(
				maths.V(s.x, s.y, bezelD*0.45+leverH*0.32),
				maths.Rotation(maths.XAxis, tilt),
				1,
			)
			b.add(boxShape(leverT, leverT, leverH), pose, showcaseBrass)
		case "strip":
			b.cuboid(showcaseGunmetal, maths.V(s.x, s.y, bezelD*0.35), maths.V(s.w, s.h, bezelD*0.7))
			tiles := 3 + rng.IntN(3)
			tileW := (s.w * 0.84) / float64(tiles)
			for i := range tiles {
				tx := s.x - s.w*0.42 + (float64(i)+0.5)*tileW
				tileSlot := showcaseChrome
				roll := rng.Float64()
				if roll < 0.22 {
					tileSlot = showcaseRuby
				} else if roll < 0.55 {
					tileSlot = showcaseAmber
				} else if roll < 0.72 {
					tileSlot = showcaseGlass
				}
				b.cuboid(tileSlot, maths.V(tx, s.y, bezelD*0.72), maths.V(tileW*0.78, s.h*0.62, bezelD*0.16))
			}
		case "nixie":
			b.cuboid(showcaseBrass, maths.V(s.x, s.y, bezelD*0.4), maths.V(s.w, s.h, bezelD*0.8))
			digits := 4
			dw := (s.w * 0.82) / float64(digits)
			for i := range digits {
				dx := s.x - s.w*0.41 + (float64(i)+0.5)*dw
				b.cylindrical(showcaseAmber, engineFrameAt(maths.V(dx, s.y, bezelD*0.85)), dw*0.30, 0, bezelD*0.28, 0)
			}
		}
	}
}
