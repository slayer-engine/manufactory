# Changelog

All notable changes to `github.com/slayer-engine/manufactory` are recorded here.

## manufactory v0.2.3 21 dec 2026

- **A nilgai bull (`bovids`).** `family: bovid, species: nilgai`, standing
  or watching, the first hoofed animal. A species is one row of
  `profiles.yaml`: its bones, the muscle on them, the markings of its coat,
  its hair, horns and ears, and its poses. The skin is meshed after the
  pose, and each point of it remembers where it rested, so the markings
  move with the animal.
- **`geometry.FieldMeshShared`** is `FieldMeshGrid` with the field sampled
  by several goroutines. The mesh is the same.

- **A shoebill (`birds`).** `species: shoebill`, standing, gliding, as
  bones or as an outline. It is drawn feather by feather, its head too. The
  bill is as deep as the head, keeled, and ends in a nail. It looks cross:
  the upper lids fall toward the bill and the mouth turns down.

- **A turkey vulture (`birds`).** `species: turkey-vulture`, standing,
  gliding, as bones or as an outline. It is the first bird drawn feather by
  feather: contour feathers follow the posed skin, shafts and barbs are
  painted, and the naked head has folds, a nostril and a hooked bill. The
  other birds are unchanged.

## manufactory v0.2.2 21 dec 2026

Instruments and their cluster, a submersible fleet, the Architeuthis hulls
and their sea life, afterburners by numbers, and tests that say what they
test. Built on scrith v0.2.3 and ninjafilm v0.2.2.

- **Instruments and the cluster (`cluster`, `manufacture`, `assess`).**
  - Added `cluster` with `signal`, `scale`, `joint`, `clock` and a scheme,
    then an instrument with its own lighting, openings and a chart (the lit
    strip of a map projector), `FluxCoupling`, `SightOptics` and `Interlock`
    with `ErrCluster` validation.
  - Gauges are written in a gadget profile: prints, a layout that sinks its
    parts behind a cut face plate, attitudes, and paints the profile mixes
    itself (titanium is a finish). A sunk solid that does not fit inside the
    case's well is refused.
  - Added a procedural gauge wall (habit, density, crowding) and a part
    colour override.
- **Assessment suites (`assess`).** Added the instrument suite with its
  prompt document, the hull suite (true chords and walls, looks by the
  pitch, knows a real hole), the openings criterion, and family suites.
- **Afterburners by numbers (`manufacture`).** Throttle, reach, cells and
  glow are numbers, and plumes move as gas.
- **Warp in recipes (`manufacture`).** Exposed Warp Slices 2 and 3, a handed
  warp wheel, Scrooge assemblies, YAML smooth-union, and a sculpted BNR32
  hero recipe.
- **Architeuthis and its sea (`manufacture`).**
  - Added `architeuthis-inner-hull` and `architeuthis-outer-hull` (a trellis
    exoskeleton, shrouded bow searchlight pods, a clear-glass finish), the
    `architeuthis-sensor-bay` interior and a porcupine-shell generator.
  - Added `porcupine-cell`, `porcupine-cell-exploded` and a 100k tessellated
    `porcupine-array` with a looping animation phase, on one shared builder.
  - Added a `pacific-herring` school, `seagrass-meadow`, reworked kelp
    (stipes, pneumatocysts, broad blades), barnacle colonies and an urchin
    reef.
- **Pure-YAML aircraft and silhouette pass (`manufacture/vehicles`).**
  - Added pure-YAML `a-12.yaml`, `d-21.yaml`, `b-1b.yaml`, `b-1r.yaml`, and
    `f-14-swept.yaml` (68° wing sweep).
  - Applied blind silhouette and mating fixes across the aircraft catalog,
    including `f-14` (trimmed pitot, removed fin-tip boxes/wingtip rails,
    widened canted twin fins, canted/raked intakes) and `b-1b`/`b-1r` (flush
    windscreen, slimmed SMCS vanes, taller fin, deeper nacelles, `f110`/`f119`
    power-unit bays).
  - The same pass reached `ah-1z` (nose TSS turret, chin 20mm cannon,
    stub-wing pylons/rocket pods/rails, IR exhausts), `747-8` (rounded
    radome, narrower airliner wing chord, unified tail colour), and
    `x-1`/`x-15` (reseated canopies).
- **Submersibles fleet and Warp-sculpted Triton (`manufacture/vehicles`).**
  - Added `akula.yaml` (Project 971), `typhoon.yaml` (Project 941 Akula,
    175 m × 23 m twin hull), `ohio.yaml`, `virginia.yaml`, `seawolf.yaml`,
    `oscar.yaml`, `skipjack.yaml`, `bowfin.yaml`, and `triton-36000-2.yaml`
    (*Limiting Factor* rebuilt from reference photos using a continuous
    `warp-profile` fairing and smooth CSG `subtract:` cuts).
- **Ducts, glass transmission, and shared plumes (`manufacture`).**
  - Extended `vehicle_duct.go` to support true elliptical/circular cross-sections
    and optional roll cant angles (`cantDeg`) mirrored across left/right.
  - Upgraded `showcaseGlass` in `vehicle_geometry.go` to transmissive acrylic
    dielectric (`Through: 0.92, Index: 1.49, Gloss: 0.95`).
  - Exported `AfterburnerPlume` in `jet_exhaust.go` for reuse across aircraft
    and engine displays.
- **Test hygiene, `-short` speedups, and `test-schema` v1 rollout.**
  - Replaced the fragile wall-clock child-process timeout in
    `a_00_bounded_assembly_contracts_test.go` with `assess.EvalAssemblyHealth`.
  - Refactored the top 20 slowest tests in `manufacture` with doc-headers,
    paired anti-tests, and synthetic/`-short` checks (cutting full package
    runtime under `-short` from `13m48s` to `6m13s`).
  - Rolled out `// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1`
    and `ft:*` metadata across **601 / 604** test files (**3,805 / 3,812**
    functions).
  - Moved the eight heaviest tests in `manufacture`, and the looks of the 47
    kinds that are heavy to make, behind the `slow` build tag; `game run
    check-slow-manufacture` runs them. The project's test limit is 30
    minutes (`timeout 30m`).
  - Brought tests level with the code they test: `showcaseBuild`'s field,
    ten fishes in the books, today's kelp figures, a family for
    `seagrass-meadow`, true bounds for the trellis cage and the exploded
    porcupine cell, and unpowered vessels that stage no installation.
  - Regenerated `registry/names_gen.go` from `names.list`.
- **Dependencies.** scrith v0.2.3 and ninjafilm v0.2.2.
