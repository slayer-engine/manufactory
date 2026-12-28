# Manufactory

<!-- firehouse: top -->
![manufactory: makes the things in a scene, from trees to towns.](doc/media/banner.png)
<!-- /firehouse: top -->

Manufactory makes the things in a scene, from trees to towns.

You give it a name and a number. The name says what to make, and the number says
which one. Fishing boat 7 is the same boat every time, on anybody's machine, down
to the rivets. Fishing boat 8 is somebody else's.

<table>
<tr>
<td width="50%"><img src="doc/media/front/coast-redwood.jpg" alt="Coast redwood: a young one, in a meadow at the edge of a wood."></td>
<td width="50%"><img src="doc/media/front/orca.jpg" alt="Orca: under water, over the rocks, beside the kelp."></td>
</tr>
<tr>
<td><img src="doc/media/front/toyota-2jz-gte.jpg" alt="Toyota 2JZ-GTE, an engine: on a bench by a window."></td>
<td><img src="doc/media/front/fishing-boat.jpg" alt="Fishing boat: at sea, at dusk."></td>
</tr>
<tr>
<td><img src="doc/media/front/frontage-ramen.jpg" alt="Ramen frontage: a shop that is open, on a street of flats."></td>
<td><img src="doc/media/front/harbor-seal.jpg" alt="Harbor seal: hauled out on the rocks, looking at you."></td>
</tr>
</table>

There are more than eleven hundred kinds, and [the catalogue](catalogue/README.md)
has a picture of nearly every one.

## Ask for one

In a [Slayer](https://github.com/slayer-engine/slayer) scene it's one line:

```yaml
boat: {kind: fishing-boat, seed: 7}
```

In Go it's two:

```go
kind, err := manufacture.KindNamed("fishing-boat")
boat, err := manufacture.Make(kind, manufacture.Sow(7))
```

`boat.Bounds()` says how big she is, `boat.PartCount()` how many parts she has, and
`boat.Things` hands you all of them. [The whole of it](manufacture/example_test.go)
is run with the tests, so it goes on being true.

```sh
go get github.com/slayer-engine/manufactory@latest
```

Trees and animals go by their species. A scene keeps those under `recipes`, and asks
for them as often as it likes:

```yaml
recipes:
  teak: {plant: {family: seasonal, species: tectona-grandis}}
  orca: {animal: {family: whale, species: orca}}
```

## What it makes

- **[Trees](catalogue/trees.md),** six hundred and thirty-two of them, most of them by
  botanical family, and the flowers, ferns, moss and stones underneath.
- **Animals** that are alive and animals that aren't, from sardines to
  [sauropods](catalogue/groups/sauropods.md). They have bones, and you can ask for just
  the bones.
- **[Engines](catalogue/groups/gadgets.md)** with the crank, the rods and the pistons
  in them, and [cars, aeroplanes](catalogue/groups/vehicles.md),
  [boats](catalogue/groups/boats.md), [telescopes](catalogue/groups/observatories.md)
  and [spacecraft](catalogue/groups/spacecraft.md) for them to go in.
- **[Towns](catalogue/groups/city-buildings.md),** one house at a time or ten thousand
  at once, with [shops](catalogue/groups/shopfronts.md),
  [signs](catalogue/groups/signs.md) and [gargoyles](catalogue/groups/gargoyles.md).
- **[People](catalogue/humans.md),** with hair by the strand, and clothes that are cut,
  sewn and let fall.

Anything can be had rough, for a quick look or for the far side of a valley, or
finished, for when somebody walks up to it: `complexity: quick`, `complexity: demo`.

Its measurements come from somewhere. Each entry in the catalogue says how the thing
is made and where the numbers are from, and it says so when somebody just decided.

## Something missing?

Then it can be made, and from that day on it has a name. These were written for an
agent that has never done it before, and they work for people:

- [a car, and what is bolted to it](doc/vehicle-assembly-prompts.md)
- [a hull](doc/hull-prompts.md)
- [a gauge, a clock or a whole dashboard](doc/instrument-prompts.md)
- [wings, foils and spoilers](doc/examples/aero/README.md)

The wolf at the top of the page is one of the new ones: bones first, then muscle, then
a coat, and then he gets up and goes. He comes with the next release.

## Where things are

`manufacture` has all the kinds, in folders by what they are. `bioforms` is what
animals share: skeletons, hides, hair, and how to walk. `cluster` makes instruments.
`assess` looks a thing over before you draw it, and says in plain words what's wrong
with it. `catalogue` is a module of its own, so its pictures don't come along when you
build.

[Changelog](CHANGELOG.md) · [The rest of the studio](https://github.com/slayer-engine).
Manufactory is a part of Slayer, a film studio made of words. Apache License 2.0.

<!-- firehouse: bottom -->
![say it. shoot it. keep it.](doc/media/closing.png)
<!-- /firehouse: bottom -->
