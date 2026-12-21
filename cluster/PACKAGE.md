# cluster

rg search terms: instrument cluster, gauge, scheme, colour role, dial,
dashboard, cockpit, cab, needle, signal, instrument, inset, counter,
split flap, horizon

**What it is.** Instruments for the insides of vehicles. This package
holds what an instrument's parts share, its colours by role (`Scheme`),
and the instrument itself (`Instrument`): a case, what is printed on its
face, the parts that move (needles, cards, tapes, counters, boards,
horizons), readouts that light up, and smaller instruments set into it.

An `Instrument` is plain data that names the signals it reads and holds
none. `Validate` says whether it can be made, `Needs` lists the names it
reads, `Joints` gives the joint of each moving part for a set of bound
signals, and `Artwork` gives everything printed on it as marks. Its
subpackages are the mechanical side: `signal`, `scale`, `joint` and
`clock`.

**Where it sits.** Meant for `manufacture`, which will build gauges as
gadget assemblies from these. It leans on scrith's `maths` and
`scene/swatches`, and on ninjafilm's `display` for readouts and
`display/artwork` for marks. Not to be confused with ninjafilm's
`display`, which is what lights up and which the objects made here
carry.

**Start reading at.** `scheme.go`; then `instrument.go`, whose doc
comments say what each part and each method does; then `signal`,
`scale`, `joint`.

**Notes.** Nothing here makes geometry. A part inside an inset, or a
drum or cell of a counter or board, is named by `PartID`, as
"manifold/needle" or "odometer/0". The plan is in the-vorrh's plans, in
the brief and the assessment of 2026-12-14.
