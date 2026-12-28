# The manufactory's catalogue

Everything the manufactory can make, drawn by Slayer: 1,117 kinds, 1,083 of them pictured here. Each picture is the thing as its description makes it, with nothing painted over, and each entry says how the thing is made and where its numbers come from.

![Flared bark, a tall crown and recursively branched flat sprays.](images/coast-redwood.png)

_`coast-redwood`: Flared bark, a tall crown and recursively branched flat sprays · [Its entry](groups/conifers.md#coast-redwood)_

## What is here

- [City buildings](groups/city-buildings.md): 21 kinds
- [Macrostructures and landforms](groups/macrostructures-and-landforms.md): 5 kinds
- [Scale references](groups/scale-references.md): 1 kind
- [Human studies](humans.md): 33 kinds, described and not pictured
- [Material studies](groups/material-studies.md): 4 kinds
- [Personal telescopes](groups/personal-telescopes.md): 3 kinds
- [Ground observatories](groups/ground-observatories.md): 7 kinds
- [Trees](trees.md): 632 kinds, in 89 groups, most of them by botanical family
- [Foliage](groups/foliage.md): 2 kinds
- [Understory](groups/understory.md): 1 kind
- [Wood and stone](groups/wood-and-stone.md): 6 kinds
- [Props](groups/props.md): 1 kind
- [Buildings](groups/buildings.md): 7 kinds
- [Vehicles](groups/vehicles.md): 33 kinds
- [Fire and lamps](groups/fire-and-lamps.md): 12 kinds
- [Observatories](groups/observatories.md): 8 kinds
- [Visitors](groups/visitors.md): 2 kinds
- [Crewed spacecraft](groups/crewed-spacecraft.md): 5 kinds
- [Planetary landers](groups/planetary-landers.md): 1 kind
- [Gadgets](groups/gadgets.md): 115 kinds
- [Vessels](groups/vessels.md): 2 kinds
- [Launchers](groups/launchers.md): 5 kinds
- [Summit yard](groups/summit-yard.md): 15 kinds
- [Maunakea families](groups/maunakea-families.md): 9 kinds
- [Haleakala families](groups/haleakala-families.md): 13 kinds
- [Observatory equipment](groups/observatory-equipment.md): 1 kind
- [Historical and unbuilt concepts](groups/historical-and-unbuilt-concepts.md): 2 kinds
- [Flowers](groups/flowers.md): 4 kinds
- [Ground cover](groups/ground-cover.md): 3 kinds
- [Native island and coast plants](groups/native-island-and-coast-plants.md): 7 kinds
- [Desert and chaparral](groups/desert-and-chaparral.md): 4 kinds
- [Mangroves](groups/mangroves.md): 5 kinds
- [Sea](groups/sea.md): 10 kinds, 9 pictured
- [Dinosaurs](groups/dinosaurs.md): 1 kind
- [Prehistoric reptiles](groups/prehistoric-reptiles.md): 3 kinds
- [Pterosaurs](groups/pterosaurs.md): 3 kinds
- [Sauropods](groups/sauropods.md): 4 kinds
- [Snakes](groups/snakes.md): 9 kinds
- [Birds](groups/birds.md): 32 kinds
- [Fish](groups/fish.md): 31 kinds
- [Seals, orca and walrus](groups/seals-orca-and-walrus.md): 15 kinds
- [Boats](groups/boats.md): 6 kinds
- [Waterfront](groups/waterfront.md): 1 kind
- [Camping](groups/camping.md): 3 kinds
- [Shopfronts](groups/shopfronts.md): 4 kinds
- [Signs](groups/signs.md): 4 kinds
- [Gargoyles](groups/gargoyles.md): 13 kinds
- [Spacecraft](groups/spacecraft.md): 9 kinds

## How these were drawn

Every picture was drawn by Slayer v0.2.0 as published (`go install github.com/slayer-engine/slayer/door/cmd/slayer@v0.2.0`), at 800 by 600 pixels with four rays a pixel, at the quick detail where a kind has it. Each has Slayer's catalogue camera direction, two lamps and plain dark backdrop.

- **The kinds on Slayer's catalogue menu** are cards of `slayer catalogue render`, which frames each thing by its size. Where a kind's materials are not yet drawn on the GPU, its card was drawn on the processor; it looks the same.
- **The tree species from the profile books** are not on that menu. Each was drawn with `slayer draw` from a scene asking for the species by name, `plant: {family: seasonal, species: tectona-grandis}`, with the catalogue's lamps and backdrop. Its camera was placed by drawing a small picture first and measuring the tree in it, so a wide crown is as whole as a tall trunk.

To draw them yourself:

```sh
slayer catalogue list
slayer catalogue render spruce a380-800 --out my-book
```

and for a species, a recipe in any scene:

```yaml
recipes:
  teak: {plant: {family: seasonal, species: tectona-grandis}}
```

The binaries that drew this edition, by SHA-256:

- `caed11de31915b7ccb8941a6db69fb4ade1dc9d55c61dca1e2a33a070449e23a` (1,083 pictures)

