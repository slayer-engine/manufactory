# bioforms/pelage

rg search terms: fur, coat, pelage, short hair, lie of the hair, whorl, parting,
stroke, comb, swatch, Coat, Grow, Lie, Coarser, AtLeast

**What it is.** Fur as numbers. A `Coat` says how long, thick and dense the hair
is and how far it lifts; its `Strokes` say which way it lies over the body, its
`Whorls` where it turns out from, and its `Patches` where it is shorter, thinner
or bare. `Grow` puts it on a posed skin as real strands. A longer coat is the
same thing with other numbers.

**How it looks.** Each strand is round and shaded as it is, so the coat shines
across the way it lies and is soft at the edge. There is no fibre model in it,
so Metal draws it. Paint the skin under it with `Under`: bright skin shows as
gaps. A sun drawn as a disc is mirrored in every glossy strand and glitters; use
lamps, or several plain suns.

`Sleek` keeps a black coat from grey speckle: about .35, for at .6 and more it is rubber from across a room.
`Guard` is the few longer hairs that soften an animal's edge against the light.

**What it weighs.** A strand of two bends is 6 triangles and a cap, about 7.
Three million strands to the square metre covers skin with hair 8.5 mm long and
.05 mm in radius. `Coarser` is the same coat for across a room, by one step.
`AtLeast` is the same coat with no hair thinner than a width, about a pixel's at
the animal: that is what keeps a moving coat from sparkling.

**Where it sits.** Imported by `manufacture` (`fur_swatch.go`). It leans on
`bioforms/hair`, which roots the strands and carries them through a pose.

**Start reading at.** `pelage.go` for `Coat`; `swatch.go` to look at one: the
kinds `fur-swatch-short` and `fur-swatch-long`.
