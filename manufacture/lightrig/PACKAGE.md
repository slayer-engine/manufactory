# lightrig

rg search terms: light rig, lamp address, lamp name, level table, driver,
emitter, receiver, mirror rig, porcupine, shine, contact pattern

**What it is.** Lamps by address, and one table of how lit each is. A
`Rig` is an ordered list of lamps, each with a number, a name, a place,
a facing and a kind. A `Driver` fills one level for each lamp for a
time. A `Board` puts a driver on a rig, and hands out textures
(`Shine`) that paint a lamp's mesh from the table, so the geometry is
made once and only the table changes.

`Array` is a rig of lamps in a regular grid of cells, which stores
neither names nor places. `List` is a rig of lamps given one at a time.
`Mirror` is the rig that answers another, lamp for lamp. The drivers are
`Signals`, `Contacts` and `Joined`.

**Where it sits.** Used by `manufacture`'s porcupine makers. It leans on
`cluster/signal` for signals and scrith's `maths` and `scene/texture`.
It makes no vehicle and no mesh.

**Start reading at.** `rig.go`; then `driver.go`; then `shine.go`.

**Notes.** A lamp is dark off its own reach, `Kind.Size`, so a mesh
must lie within that of the lamp's place. A table is kept for the last
time asked, and every texture ticked to that time shares it. Where a
pixel is wider than the lamps are apart, a lamp gives the mean light of
the lamps of its kind around it.
