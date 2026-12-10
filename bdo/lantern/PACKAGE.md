# lantern

rg search terms: Dyson swarm, star with panels, pierced lantern, light shafts,
BDO, Design, New, Default, Beamed, Played, Lantern, Shells, wear, black glass
panels

**What it is.** A big dumb object: builds a star inside a Dyson swarm,
inward-facing panels on tilted orbits that let light escape in shafts, with a
point emitter as the star. Sizes are relative to the star and scaled by its
radius when placed.

It is a parametric constructor: `New` takes a `Design` (the numbers, the
materials and the music channels), refuses one that would not draw and never
reads a file. `Default` is a valid lantern that is no one's. `played.go` plays
a design's channels; `wear.go` and `wearfield.go` age the panels.

**Where the data is.** A lantern someone likes is data: zappy is
`assets/models/bdo/lantern/zappy.yaml` and `zappy-channels.yaml`, read by
slayer's `bdo` package and given to `New`.

**Where it sits.** Imported by slayer's `scene/named`, `gpu`, `session`,
`bdo` and `improv/searching`. It leans on `emit`, `maths`,
`scrith/maths/noise`, `mesh`, `scrith/scene/shape` and `scrith/scene/thing`.

**Start reading at.** `lantern.go` for the arrangement; `panels.go` for the
panels; `beamed.go` for `Design` and `New`; `default.go` for `Default`.

**Notes.** The doc comment gives about 87% light interception for the baseline
arrangement, taken from `lantern_test.go`.
