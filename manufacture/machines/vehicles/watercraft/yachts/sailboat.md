# A yacht of your own

You write a few numbers and get a whole boat: hull, deck, keel, rudder, wheel,
rig, sails. This is the shortest file that works:

    version: 1
    name: my-boat
    sailboat: {class: j}

A J is one of the great cutters that raced for the America's Cup in the 1930s.
Ten were built, and that file makes a boat very like them. Draw her first. Then
change one number, and look again.

    version: 1
    name: my-boat
    sailboat:
      class: j
      length: 42
      beam: 6.2
      bilge: 0.2
      hull: {colour: [0.01, 0.02, 0.07]}

Any number you leave out is the class's, and everything on the boat moves to
suit the ones you say. A number that cannot be is refused, with one that would
do.

## What each number does

In each picture the first boat has less, and the second more.

**length** is from the tip of the bow to the end of the stern, in metres.
27 to 44; 39.5 if you say nothing.

![30.5 and 43 metres](pictures/length.png)

**waterline** is how much of that is in the water. What is left over hangs at
the two ends. 22.5 to 28.5; 25.4.

![23 and 28 metres](pictures/waterline.png)

**beam** is how wide she is. 5.4 to 8.2; 6.7.

![5.5 and 8.1 metres, from ahead](pictures/beam.png)

**draft** is how deep her keel goes. 3.9 to 5.4; 4.5.

![3.9 and 5.4 metres](pictures/draft.png)

**displacement** is what she weighs, in tonnes. You never say how deep the hull
is: the depth that floats her weight is found for you. 95 to 215; about 145,
and more for a longer waterline.

![105 and 200 tonnes, from ahead](pictures/displacement.png)

**freeboard** is how high her side is above the water, where it is lowest. 0.85
to 1.9; 1.28.

![0.9 and 1.8 metres](pictures/freeboard.png)

**sheer** is how much higher the bow is than that. It is the sweep of the deck
seen from the side. 0 to 1.6; 0.78.

![0 and 1.5 metres](pictures/sheer.png)

**bow** is `spoon`, which reaches out over the water, or `plumb`, which goes
straight down into it.

![spoon and plumb](pictures/bow.png)

**stern** is `counter`, the same way, or `plumb`.

![counter and plumb](pictures/stern.png)

**bow-overhang** is how far the bow reaches out over the water. The stern has
whatever is left.

![4 and 9.5 metres](pictures/bow-overhang.png)

**bilge** is the turn of her side as it goes under: 0 is slack and round, 1 is
hard.

![0 and 1, from ahead](pictures/bilge.png)

**heel** is how many degrees she leans when she sails. 0 to 32; 17.

**hull** is what she is made of and painted:
`{finish: lacquer, colour: [r, g, b], boot: [r, g, b], bottom: [r, g, b]}`.
The boot is the stripe at the water, and the bottom is all that is under it.
Colours are linear light, from 0 to 1, so a dark blue is a very small number.
`finish: carbon` is bare black cloth under a clear coat.

**deck** is `teak`, `painted` or `carbon`.

**pose** is how she stands: `upright`, `sailing`, `spinnaker` or `bare-poles`.

**tack** is the side the wind is over, `starboard` or `port`. She leans away from
it, and her sails go with her. Give two boats that sail together the same one.
Her own parts, and any turn you write, are for `starboard`, and go across by
themselves.

**bare: true** leaves off everything but the hull, to look at her lines.

## What she sails by

    rig: {kind: sloop, height: 47, area: 702, spinnaker: 900}
    rig: {kind: wing, height: 46, area: 400}
    rig: {kind: none}

A **sloop** has a mast, a boom, a mainsail and two sails ahead of the mast.
`height` is the mast over the deck, `area` all her sail upwind, and `spinnaker`
the big one for sailing off the wind. `sails` is `cotton` or `moulded`, which is
smooth and grey.

A **wing** is a stiff wing in two pieces, stood on its end. It takes `height`
and `area`, and these if you want them:

- `flap`: how much of it is the after piece. 0.35.
- `camber`: how much it curves. The flap is turned to make it. 8.
- `twist`: how many degrees of that are gone at the top. 6.
- `taper`: how long it is at the top, as a share of the foot. 0.55.
- `sections`: how tall each piece is, foot first, as `[8, 10, 10, 8]`, in place
  of a height.
- `skin`: `clear`, so that its ribs are seen, `cloth` or `carbon`.

![a sloop and a wing](pictures/rig-kind.png)

![a mast of 38 metres and one of 54](pictures/rig-height.png)

![a wing of 220 square metres and one of 640](pictures/rig-area.png)

A wing can stand on anything, not only a boat. Write `wings` at the top of any
vehicle file, as a list, and give each a `name` and a place, `at`.

## Changing one thing on her

Everything on her has a name: `helm/binnacle`, `hatch/fore-lid`, `mast`. To take
something off, name it under `drop`. To change it, write a part of the same name
under `parts`. To add something, write one with a new name.

    drop: [helm/binnacle]
    parts:
      - {name: ensign-staff, shape: beam, finish: varnish, radius: 0.02,
         points: [[0, 1.5, 19.2], [0, 3.4, 19.6]]}

Places are `[out, up, along]` in metres: out to starboard, up from the water, and
aft from her middle. The bow is under nought.

## Keeping her in the library

1. Put her file in a folder of her own name, here:
   `yachts/my-boat/my-boat.yaml`.
2. Add one line to `registry/names.list`:
   `MyBoat | my-boat | - | machines/vehicles/watercraft/yachts/my-boat`
3. Run `go generate -run 'go run' ./registry`.

If the line is missing, the error you get has the line in it, ready to copy.
Then she is found by her name, and among all the J's with
`registry.OfClass("j")`. A boat whose hull is drawn by hand, with no `sailboat`
in her file, is found with them if her file says `class: j` at the top.

## Where the numbers are from

The sizes of the ten boats, and the table of the 76 foot class of the Universal
Rule, both published. Each number in `../sailing/classes.yaml` and
`../sailing/wings.yaml` says where it is from, and says so when it is a guess.
What she rates by that rule is told to you, and nothing is refused for it.
