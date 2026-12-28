# manufacture

rg search terms: manufactory, kind, KindNames, KindNamed, Make, seed, ExtentOf, row of numbers, span, Complexities, Building, SpacecraftFrom, boats, observatory, city, pterosaur, maturity, embedded profile book

**What it is.** The manufactory: it makes objects from a kind and a seed. A kind is a
row of numbers with ranges; the seed picks every number the row leaves open. `KindNames`
lists the kinds, `Make` builds one, `ExtentOf` boxes it without building. It holds
hundreds of kinds: boats, observatories, spacecraft, cities, retail, pterosaurs, owls,
plants, animals and more. Animals and plants delegate to the subpackages below, which
hold the profile books.

**Where it sits.** Called by `session` (44 files), `set` (28),
`catalogue`, `job`, `gpu` and `scene/named`. It leans on about 50
slayer packages: the `manufacture/*` subpackages, `bioforms/*`,
`materials`, `geom`, `maths` and `scene/*`. Not to be confused with
`set`, which reads the scene file and names a kind, or `session`.

**Start reading at.** `offered.go` for the public surface; `kinds.go`
for the row types and ranges; `maturity.go` for what each kind is made
of; `building.md` for the shared component vocabulary.

**Notes.** About 81,000 lines in 579 files (36,000 lines are tests) in one package; the
file-name prefix is the only grouping (city, assembly, spacecraft, ground, gadget, boat,
retail and others). The animal and plant makers are in subpackages, with their profile
books.

What stays here, for bird, kelp, coral, cactus, fish, seal, whale, reptile, human and
conifer kinds, is the per-family registry line: a row in the kind table that calls the
family package and wraps what it makes. The public wrappers `walrus_study.go`,
`purussaurus_study.go`, `pliosaur_continuous_skin.go`, `allosaurus_bioform.go` and
`adult_torso.go` stay for the same reason: each is a few lines that call the family
package for callers of `manufacture`.

`KindOwner` (`kind_owner.go`) says which package builds a kind, from the kind's own row,
and a test fails for an animal or human kind that answers manufacture. `digest.go` is
the digest that `slayer catalogue hash` records for a kind made from a seed. `kinds.go`
says the numbers in the rows are fiction unless a row says otherwise.

`tree_stages.go` draws the Yoshino cherry, the American elm and the
London plane at each stage of their year (`TreeStage`, `WithStage`,
`StagedTree`). A stage an old kind drew is that kind; the new stages'
shares, colours and litter are authored, and `stageLooks` says each.

`vehicle_warp.go` exposes Scrith Warp shapes (`warp-tube`, `warp-sweep`,
`warp-profile`, `warp-coons`, `warp-wheel`, `combine`, `subtract`), Scrooge LOD
(`VehicleWarpAssembly`), and spatial assessment (`AssessVehicleWarp`, built on
`manufactory/assess` and `scrith/assess`) in YAML vehicle profiles validated by
`vehicles/vehicle.schema.json`. See `doc/vehicle-assembly-prompts.md` and
`doc/examples/bnr32-rear-quarter.yaml`.

`vehicle_rails.go` makes a `body` from `rails`, the lines that run along it, and
`vehicle_trace.go` cuts `openings` in a body and lays `trace` parts on its
skin, each an outline drawn on a flat view. `porsche-959.yaml` uses
all three, and the `coachwork` guide teaches them.

`vehicle_aero.go` extends foil stations with signed camber and incidence.
See [lifting surfaces and underfloors](../doc/examples/aero/README.md) for
a wing, hydrofoil, lifting body, spoiler and open Warp tunnel.

`vehicle_smooth.go` curves a `body`, `foil`, `tub` or `duct-loft` through
its sections (`geometry.Curve`, monotone, every section hit) and shades it
smooth. A turn of 45 degrees, or one of 20 or more with no like turn beside
it, stays an edge. The keys an author has:

- `faceted: true` on a part: straight lines between sections, flats and all,
  and the roundness check says nothing.
- `crease: [2, 5]` on a lofted part: a real edge at those sections, counted
  from nought.
- `as-authored: true` on a file: every part is built with straight lines, and
  is still checked.
- `count:` on a body: its sides round, a multiple of four; left out, at least
  120, on which the plate seams fall.

`vehicle_round.go`'s `AssessVehicle` asks of every vehicle and boat whether
what ought to be round shows its flats.

`posed.go` and `vehicle_options.go` give one vehicle or boat its poses and
variants: `KindChoices` says them and `PosedKind` builds them. `KindNamed`
gives the default.

`gauge.go`, `gauge_print.go` and `gauge_profile.go` make gauges. `InstrumentKind`
makes a `cluster.Instrument` a kind of its own, and a gadget assembly profile may
hold one as a node's `instrument:`.

Such a profile says `fiction: true` in place of `sources:`, writes `signals:`
(a const, ramp, table, map, sum, wobble or lag, each by name), and may give a
joint of kind `turn`, `slide`, `roll`, `flap` or `ball` that follows a signal
or an attitude and takes no drive. `ReadGadgetAssemblyWithSignals` binds
signals and attitudes from outside, and a bound one wins over a written one of
its name.

A drive's joint that gives a signal, scale or any other gauge field is refused.
See `doc/examples/tachometer-fiction.yaml`, and `gadgets/profile` for the
schema.
