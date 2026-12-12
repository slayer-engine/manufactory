![Manufactory — every thing in your universe.](doc/media/banner.png)

_The James Webb Space Telescope (`webb`), its gold primary above five
sunshield layers, the most measured of the manufactory's spacecraft; a
Yoshino cherry in flower (`yoshino-cherry`, 330,662 pieces); and a
jacaranda in flower (`jacaranda`, 765,347 pieces), ray-traced with Slayer.
[The scene](doc/media/banner.yaml)_

# Manufactory

Manufactory (`github.com/slayer-engine/manufactory`) makes the things
[Slayer](https://github.com/slayer-engine/slayer) draws: trees and
grasses, birds, fish and whales, aircraft and engines, spacecraft,
observatories, whole cities. A kind is a row of numbers with ranges, and a
seed picks every number the row leaves open, so one kind makes a different
specimen for each seed. Nothing here draws a picture; Slayer does that, on
the shapes and materials of [Scrith](https://github.com/slayer-engine/scrith).

**[Catalogue](catalogue/README.md)** · **[Trees](catalogue/trees.md)** · **[Human studies](catalogue/humans.md)** · **[Slayer engine](https://github.com/slayer-engine/slayer)**

## What is here

- `manufacture/` is the manufactory itself: `KindNames` lists the kinds,
  `Make` builds one from a seed, `ExtentOf` boxes it without building.
  Plants and animals are in its subfolders, with the profile books that
  hold each species' numbers and where they came from.
- `registry/` is the index of everything the manufactory can make: ask
  for one thing by name, walk a family by its kind path, filter by where
  and when things live. Nothing is built while you ask.
- `bioforms/` is skin, hair, eyes and tissue for the animals: paint in
  rest-space coordinates, pigment layers, grooms and relief.
- `gadgets/assembly/` checks solved mechanisms in their local frame and
  keeps the schema the gadget profiles are read by.
- `bdo/` is big dumb objects, such as a star inside a Dyson swarm.
- `geom/` is a few plain types kept for older triangle code.
- `catalogue/` is a picture of each kind, drawn by Slayer, with how it is
  made and where its numbers come from. It is its own Go module, so the
  pictures are not part of what `go get` downloads.

Each package has a `PACKAGE.md` that says what it is and where it sits.
