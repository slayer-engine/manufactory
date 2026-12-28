# Making a car: the prompt for its warp fittings

![BNR32 rear-quarter assembly study authored in pure Manufactory YAML and rendered with ordinary slayer draw.](media/r32-rear-quarter.jpg)

_[bnr32-rear-quarter.yaml](examples/bnr32-rear-quarter.yaml), drawn by `slayer draw` from
[bnr32-rear-quarter-studio.yaml](examples/bnr32-rear-quarter-studio.yaml)._

A car is one recipe in YAML, checked against
`manufacture/vehicles/vehicle.schema.json`. Give an artist, or a model, two
things to read: the `coachwork` guide in `assess`, for the body, and the prompt
below, for what is fixed to it. It is written so that a small model can use it.

`manufacture.CoachVehicle` needs neither: give it the file as it is, even empty,
and it says what to do next.

Every shape it names is checked against the schema by
`TestVehicleAssemblyPromptsMatchSchema`, and its example is
[warp-fittings.yaml](examples/warp-fittings.yaml).

## The prompt

It is kept where assess can print it, in
[assess/fittings_guide.md](../assess/fittings_guide.md), as the guide `fittings`. It
covers `warp-sweep`, `warp-tube`, `warp-profile`, `warp-coons` and `warp-wheel`.

## Then look

Assess the recipe with `manufacture.AssessVehicle`. Act on `part-floating` and
`part-buried` first: they say which way to move a part and how far. Then draw it
with `slayer draw`, from the rear, the front, the side and above, and close up at
each fitting. Assess being quiet does not mean that a car is right.

`manufacture.VehicleWarpAssembly` gives a recipe's warp parts as one
`warp.Assembly`, a `scrooge.Node`, so that a far view pays only for the coarse
whole.

## Poses and variants: one file to an airframe

A vehicle is one file and one name. Swept wings or a later model never get a
file of their own. They are overlays on the file, as in `b-1.yaml`:

- `base-pose` and `base-variant` name what the file's own parts are.
- `poses` and `variants` name the others. Each may give `paint`, `trim`,
  `power-units`, `bays` (each replaces the file's) and `parts`.
- An overlay part is a whole part. With the name of a part of the file it
  replaces it; a new one follows the part its `after` names, or comes last.
- A variant is laid first, then a pose. Every combination must build.

A scene asks the registry, with `Options.Pose` and `Options.Variant`, or
`manufacture.PosedKind`. Left empty, each is the default.
