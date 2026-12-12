# Vehicle Assembly Sculpting Prompts for Manufactory

![BNR32 rear-quarter assembly study authored in pure Manufactory YAML and rendered with ordinary slayer draw.](media/r32-rear-quarter.jpg)

_Rendered natively via `slayer draw` from
[bnr32-rear-quarter-studio.yaml](examples/bnr32-rear-quarter-studio.yaml) and
[bnr32-rear-quarter.yaml](examples/bnr32-rear-quarter.yaml) using `warp-coons`,
`warp-profile`, `warp-tube`, `warp-wheel`, `subtract`, and `mounts`._

Manufactory exposes Scrith's checked Warp geometry (`warp-tube`, `warp-sweep`,
`warp-profile`, `warp-coons`, `warp-wheel`, `combine`, `subtract`) and explicit
mounting frames (`mounts`, `mount`, `bays`) directly in ordinary vehicle YAML
profiles validated by `manufacture/vehicles/vehicle.schema.json`. Every YAML
shape and field cited here is verified against `vehicle.schema.json` by
`TestVehicleAssemblyPromptsMatchSchema`.

## Core Rule: Author Mated Assemblies in YAML, Never Monolithic Voxel Hacks

- **Models vs. Assemblies:** The host vehicle defines the primary chassis datum
  and named `mounts` (hubs, lamp pockets, spoiler seats, gill/louver frames,
  exhaust ports). Each multi-part component (wheel+brake, tail-lamp stack,
  spoiler, quarter panel) mounts onto its named frame in local coordinates.
- **No Go test harnesses for ordinary vehicles:** Use `warp-coons` for crowned
  bodywork, flying buttresses, and UV `grooves` / `slot-arrays` (shutlines,
  cooling gills, louvers); `warp-profile` for wings, raked finishers, and mirror
  pods; `warp-tube` for hollow lamp bezels, lenses, and exhaust tips; `subtract`
  for clean socket bores and wheel arches; and `warp-wheel` for handed concave
  wheels with built-in brake discs and tire-envelope checks.
- **Scrooge LOD:** Calling `manufacture.VehicleWarpAssembly` builds a checked
  `warp.Assembly` (`scrooge.Node`) directly from the YAML recipe so distant
  views pay only for the coarse aggregate while close-ups resolve full detail.

## YAML Capability-to-Prompt Matrix

| Automotive feature | Manufactory YAML shape & keys | Built-in validation |
|---|---|---|
| Crowned panels, fenders, C-pillars, flying buttresses | `shape: warp-coons` (`coons`: `south`, `north`, `west`, `east`, `thickness`, `direction`) | Corner match, fold/inversion check, curvature vs thickness |
| Continuous filleted body skins (no 0 mm origami panel joins) | `combine` (`op`: `smooth-union` / `union` / `smooth-intersect`, `smooth-radius`, `mirror`) | Proven 1-Lipschitz smooth blend across adjacent surfaces |
| Crisp 2.5 mm shutlines, angled cooling gills, deck louvers | `grooves`, `slot-arrays` inside `coons` | Patch-UV analytical cuts, zero voxel stair-stepping |
| Wheel arches, lamp sockets, license recesses | `subtract` (`warp-tube` / `warp-profile` / `warp-coons`, `mirror`, optional `smooth-radius`) | Reversed cut normals, conservative bounds |
| Spoilers, endplates, raked finishers, mirror pods | `shape: warp-profile` (`knots`, `start-profile`, `end-profile`, `twist-deg`, `start-rake`, `end-rake`) | Proven Lipschitz bound, rake angle <= 60 deg |
| Hollow tail-lamp rings, lenses, exhaust tips | `shape: warp-tube` (`start`, `end`, `start-radius`, `end-radius`, `inner-start-radius`, `open-ends`) | Analytic `shape.Hitter`, zero axial bounds bloat |
| Curved exhausts, intake plumbing, trim rails | `shape: warp-sweep` (`knots`, `radius`, `inner-start-radius`, `open-ends`) | Curvature pinch, self-overlap, turn-back mouth check |
| Handed concave forged 5-spoke wheels with brake rotor & studs | `shape: warp-wheel` (`size: [radius, width, dish]`, `count`, `finish: gunmetal`) | Tapered flat-faced `ProfileSweep` spokes; compile-time `warp.CheckEnvelope` |
| Non-emissive deep optics & metallic trims | `finish`: `ruby`, `amber`, `chrome`, `gunmetal`, `glass`, `body`, `trim`, `dark` | Realistic specular depth without flat emissive glow |
| Named attachment points & mirroring | `mounts`, `mount`, `mirror` | Right-handed mirrored normals on `warp-coons` |

## Ready-to-Use YAML Vehicle Assembly Prompt

```markdown
Author <VEHICLE_NAME> as an ordinary Manufactory YAML vehicle profile
(`version: 1`) validated by `manufacture/vehicles/vehicle.schema.json` and
rendered through ordinary `slayer draw` (no ad-hoc Go render harness).

1. Inspect EVERY supplied reference photograph first and record a view-by-view
   inventory of every distinct feature (lamp lenses, garnish colour, indicator
   position, bumper crease, spoiler stanchions, wheel spoke face) before
   writing a single coordinate.
2. Declare shared datum `mounts` up front (axle hubs, rear/front lamp seats,
   spoiler seat, exhaust port) in right-handed vehicle coordinates (ground
   Y = 0, forward -Z, rearward +Z, symmetric across X = 0).
3. Build exterior coachwork as ONE continuous filleted body skin using
   `combine` (`op: smooth-union`, `smooth-radius: 0.015`–`0.030`, `mirror: true`)
   across rounded `warp-profile` and `warp-coons` volumes instead of abutting
   flat sharp-edged sheets. Cut wheel arches, lamp pockets, and license recesses
   via `subtract` (`smooth-radius` for rolled lips) and shutlines via `grooves`.
4. Build multi-part hardware assemblies on their declared `mount` frames:
   - Wheels: `shape: warp-wheel` with `size: [radius, width, dish]`, `count`
     spokes, and `finish: gunmetal` or `metal` (automatically handed, tapered
     flat-faced spokes, and envelope-checked inside the tire sidewalls).
   - Tail lamps: match the exact reference architecture (e.g. body-coloured
     curved garnish or smoked housing, concentric `open-ends: true` `warp-tube`
     bezels, `chrome` reflectors, non-emissive `ruby` lenses, and separate
     `amber` / reverse segments placed exactly where the photos show them).
   - Spoilers and trim: tapered, raked `warp-profile` blades and uprights with
     clean open air gaps.
5. Run the unified `manufactory/assess` recursive refinement loop before finish:
   - `manufacture.ReadVehicleProfile` succeeds with zero schema violations.
   - `manufacture.AssessVehicleWarp` (`manufactory/assess.VehicleCoachworkSuite`)
     surfaces sharp exterior edges, seam overlaps, envelope overshoots, and LOD
     issues using the shared `scrith/assess.Report` — inspect problem parts via
     `asm.PartsIn(f.Region.Area)`, refine, and verify `report.Delta(prev)`.
   - Render matte clay + gloss overhead-softbox reflection strip (Pass 1) first,
     then single-lamp close-up (Pass 2), then full finish hero stills via
     `slayer draw` (Pass 3).
```

See [bnr32-rear-quarter.yaml](examples/bnr32-rear-quarter.yaml) for a complete,
runnable reference recipe using every assembly primitive above.
