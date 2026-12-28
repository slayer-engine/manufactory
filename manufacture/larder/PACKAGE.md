# manufacture/larder

rg search terms: larder, provisions, sack, crate, case, ham, onions, cargo net, preserves, marmalade, kimchi, sardine tin, ventresca, label, handwriting, crock, keg, lacquer box, rope, cradle, stay bar

**What it is.** What a ship's larder and cellar are stocked with. Pieces of food and how
they come to rest in a vessel; tins, crocks, kegs, canisters and lacquer boxes; labels,
printed and handwritten; cloth caps; chocks for lying bottles; laid rope.

**Which way it points.** Each thing stands on y nought with its front along plus z.
Metres. A label's art is in millimetres.

**Where it sits.** `manufacture` reads a vehicle file and calls it: `vehicle_vessel.go` for
glass, `vehicle_larder.go` for the rest. It leans on `manufacture/geometry`,
`manufacture/weathering`, typography, and scrith's `mesh`, `maths` and `scene`.

**Start reading at.** `food.go` for the kinds of piece and `pack.go` for how they lie.
`leaf.go` is the cabbage, `fish.go` the fish, `paint.go` their colours. `ware.go` makes
tins and crocks on a `plan.go`. `label.go`, `print.go` and `hand.go` set and ink a label.

`sack.go` has sacks and heaps, `board.go` cases, crates, bins and the stores book,
`hung.go` hooks, meat and nets, and `stencil.go` what is brushed on them.

**Data.** `labels.yaml` has the inks, drawings, layouts and the hand's strokes;
`wares.yaml` the forms, `provisions.yaml` what is dry. What a glass vessel can hold is
in `manufacture/vessels.yaml`.

**Notes.** `Skin.Mesh` works out normals: a mesh given none is shaded flat, whatever it is
told. A skin's `Paint` is its chart, kept as rest points, and textures are asked there.
Labels are printed once and shared. Every drawing is ours; no maker is named.
