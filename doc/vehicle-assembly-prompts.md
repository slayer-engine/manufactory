# Vehicle Assembly Sculpting Prompts for Manufactory

![BNR32 rear-quarter assembly study authored in pure Manufactory YAML and rendered with ordinary slayer draw.](media/r32-rear-quarter.jpg)

_Rendered natively via `slayer draw` from
[bnr32-rear-quarter-studio.yaml](examples/bnr32-rear-quarter-studio.yaml) and
[bnr32-rear-quarter.yaml](examples/bnr32-rear-quarter.yaml) using `warp-coons`,
`warp-profile`, `warp-tube`, `warp-wheel`, `subtract`, and `mounts`._

Manufactory exposes Scrith's checked Warp geometry (`warp-tube`, `warp-sweep`,
`warp-profile`, `warp-coons`, `warp-wheel`, `subtract`) and explicit mounting
frames (`mounts`, `mount`, `bays`) directly in ordinary vehicle YAML profiles
validated by `manufacture/vehicles/vehicle.schema.json`. Every YAML shape and
field cited here is verified against `vehicle.schema.json` by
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
| Crisp 2.5 mm shutlines, angled cooling gills, deck louvers | `grooves`, `slot-arrays` inside `coons` | Patch-UV analytical cuts, zero voxel stair-stepping |
| Wheel arches, lamp sockets, license recesses | `subtract` (`warp-tube` / `warp-profile`, optional `smooth-radius`) | Reversed cut normals, conservative bounds |
| Spoilers, endplates, raked finishers, mirror pods | `shape: warp-profile` (`knots`, `start-profile`, `end-profile`, `twist-deg`, `start-rake`, `end-rake`) | Proven Lipschitz bound, rake angle <= 60 deg |
| Hollow tail-lamp rings, lenses, exhaust tips, spokes | `shape: warp-tube` (`start`, `end`, `start-radius`, `end-radius`, `inner-start-radius`, `open-ends`) | Analytic `shape.Hitter`, zero axial bounds bloat |
| Curved exhausts, intake plumbing, trim rails | `shape: warp-sweep` (`knots`, `radius`, `inner-start-radius`, `open-ends`) | Curvature pinch, self-overlap, turn-back mouth check |
| Handed concave wheels with brake rotor & studs | `shape: warp-wheel` (`size: [radius, width, dish]`, `count`, `finish: gunmetal`) | Compile-time `warp.CheckEnvelope` inside tire sidewalls |
| Non-emissive deep optics & metallic trims | `finish`: `ruby`, `amber`, `chrome`, `gunmetal`, `glass`, `body`, `trim`, `dark` | Realistic specular depth without flat emissive glow |
| Named attachment points & mirroring | `mounts`, `mount`, `mirror` | Right-handed mirrored normals on `warp-coons` |

## Ready-to-Use YAML Vehicle Assembly Prompt

```markdown
Author <VEHICLE_NAME> as an ordinary Manufactory YAML vehicle profile
(`version: 1`) validated by `manufacture/vehicles/vehicle.schema.json` and
rendered through ordinary `slayer draw` (no ad-hoc Go render harness).

1. Declare shared datum `mounts` up front (axle hubs, rear/front lamp seats,
   spoiler seat, exhaust port) in right-handed vehicle coordinates (ground
   Y = 0, forward -Z, rearward +Z, symmetric across X = 0).
2. Build exterior coachwork from checked `warp-coons` shells with `mirror: true`
   for symmetric flanks, cutting wheel arches via `subtract` (`smooth-radius`
   for rolled fender lips) and panel shutlines / cooling gills via `grooves`
   and `slot-arrays`. Keep `Su x Sv` pointing outward.
3. Build multi-part hardware assemblies on their declared `mount` frames:
   - Wheels: `shape: warp-wheel` with `size: [radius, width, dish]`, `count`
     spokes, and `finish: gunmetal` or `metal` (automatically handed and
     envelope-checked inside the tire sidewalls).
   - Tail lamps: raked `warp-profile` finisher with `subtract` socket bores plus
     concentric `open-ends: true` `warp-tube` bezels, `chrome` reflectors,
     non-emissive `ruby` annuli, and `amber` / `chrome` cores.
   - Spoilers and trim: tapered, raked `warp-profile` blades and uprights with
     clean open air gaps.
4. Verify before final finish:
   - `manufacture.ReadVehicleProfile` succeeds with zero schema violations.
   - `manufacture.VehicleWarpAssembly` passes `scrooge.Frugal` at hero close-up
     and distant footprints.
   - Render matte clay + gloss overhead-softbox reflection check first, then
     single-lamp close-up, then full finish stills via `slayer draw`.
```

See [bnr32-rear-quarter.yaml](examples/bnr32-rear-quarter.yaml) for a complete,
runnable reference recipe using every assembly primitive above.
