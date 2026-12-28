# registry

rg search terms: registry, entry, Named, Under, kind path, taxon, Answer, known, unknown,
not applicable, LivesAt, Flowering, Leafing, Estimate, peak bloom, Powers, names.list, names_gen.go, go:generate

**What it is.** manufactory's index of everything it can make. Ask it for one
thing by name (`Named("j58")`, `Named("Abies alba")`), walk a family
(`Under("machines/vehicles/aircraft/fixed-wing")`), and filter what you walk by what the
things are: where they live and when, what they do in a season, what they power.
Nothing is built while you ask. An entry makes nothing until its constructor
(`New`) is called. Design: `design/registry/DESIGN.md`.

**Entries.** An entry has a short name, an optional science name, a kind path (taxa
for living things, a kind tree for built things, each thing in one place) and
attributes. `Range`, `Era`, `Size`, `Season` and the relation `Powers` are first.

**Three answers.** An attribute is never just a value. `Answer` is *known* (the
value, and where it came from: measured with citations, or authored), *unknown*
(the thing has it, we cannot say, and why) or *not applicable* (the question means
nothing for the thing: a machine has no season). The zero `Answer` is unknown.

**Filters** are plain functions of an entry that say `Keep`, `Drop` or `Unsure`.
`Select` keeps the known matches and reports how many it set aside as unsure, so a
question never quietly loses half its answer.

**Plants answer in gophernology's terms.** `Flowering(place, date)` (in bloom
between first and end bloom), `Leafing(place, date, stage)` (a given leaf stage) are
filters and entry methods; `Estimate(place, year, event)` reads an event's date and
bounds for a year, such as `gophernology.EventPeakBloom`. Each is known, unknown (with
gophernology's reason) or not applicable (a machine). A filter asks the phenology once
per entry.

**A thing lives where its kind path says.** What an entry is made from, its book,
its profile or its code, is kept under `manufacture` in the folder its kind path
names, beside its nearest kin, or in its family's folder. `Default` refuses one
that is anywhere else (`ErrOutOfPlace`) and says where to move it. The files that
were out of place when the rule was made are in `misplaced.list`; a line comes out
when its file moves, and none goes in. See `place.go`.

**A broken book fails early.** `Default` reads each family's book once with its
constructor's own strict reader and keeps it for `New`; a broken one is refused by
name when the registry is made.

**Names claimed twice fail at build.** `names.list` is the source list;
`go generate` writes `names_gen.go`, where each name is a constant and a map is
keyed by them. Go refuses a map literal with two equal constant keys, so a repeated
short or science name does not compile. Entries read their names from that table.

**Vehicles and boats.** Every file of `manufacture/vehicles` and every boat made
in code is one entry under `machines`, with one name (`vehicles.go`). How it
stands and which of its kind it is are `Options.Pose` and `Options.Variant`
(`Named("b-1")` with `Pose: "swept", Variant: "r"`); empty is the default, and
one there is not is refused by name.

A new file with no row in `names.list` is refused. The A-12's file, and the
Architeuthis and porcupine files, are left alone. A vehicle's length is its
bounds' and is measured when first asked; an engine's `Powers` is the vehicles
whose files name it as a power unit.

**Where it sits.** Imports `manufacture` (the constructors it wraps, unchanged) and
`gophernology` (seasons). Nothing imports it yet. Phase 1 holds the conifers and four
built things; the rest of manufactory joins family by family.

**Start reading at.** `entry.go`, then `registry.go`, `filter.go`, `answer.go`.
