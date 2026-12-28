What a larder and a cellar are stocked with: food in glass, tins, crocks, kegs, boxes, labels, cradles and rope.

This is for an author who cannot see. Each part says what the thing is known
by, what goes wrong with it, by name, and gives a file that loads.

## 1. Food in glass: `shape: vessel`

A form from `vessels.yaml`, and what it `holds`. A new food is a new row there
and no code: an `index`, what the liquid `takes`, and rows of `bits`.

| kind | is known by | size is [across, long, thick] | `bend` | `rough` |
|---|---|---|---|---|
| `berry` | drupelets, near black | of the berry | none | how far they stand, .17 |
| `ball` | a dimple where the stalk was | of the fruit | the dimple, .2 to .35 | .02 |
| `half` | a pale cut face with a hollow | across, across, deep | the hollow, .4 | .1 |
| `wedge` | skin on the back, two flat cuts | thick, long, deep | none | .03 |
| `wheel` | rind, pith, nine cells | across, across, thin | a bow, .1 | how far the flesh sinks, .5 |
| `shred` | peel: two colours, two sides | wide, long, thin | radians, 1 | .05 |
| `ring` | onion | across, high, wall | none | .1 |
| `tube` | scallion, hollow, cut at a slant | across, long, wall | the slant, .6 | .1 |
| `fillet` | silver skin, flesh in chevrons | wide, long, thick | radians, .15 | how far flakes part, .3 |
| `belly` | ventresca: leaves with fat between | wide, long, thick | radians, .2 | .34 |
| `roll` | rollmops | across, high, one turn's thickness | turns, 1.9 | .05 |
| `chunk` | eel cut through: dark skin, pale face | across, long, deep | radians, .1 | .05 |
| `fish` | a sardine, blue back, no head | high, long, thick | radians, .1 | none |
| `leaf` | napa: thick pale rib, frilled edge | wide, long, rib | where it folds, .46 | the frills, .16 |
| `lump`, `flake`, `bubble` | ginger, chilli, air | of the piece | a curve | .3 |
| `bulb` | onion, lemon: drawn up to a neck | across, high, across | the neck, .6 or .2 | .05 |
| `egg` | stands on its blunt end | across, high, across | none | none |
| `ham` | shank up, lean and fat to the front | wide, long, deep | the shank's lean, .2 | .12 |
| `flitch` | bacon: rind behind, streaks before | wide, long, thick | its curl, .1 | .16 |
| `salami` | white bloom, string round it | across, long, across | none | how it bulges, .1 |

`lay` says how they lie: `settled` for round fruit, which comes to rest;
`standing` for fish; `loose` for peel in jelly; `glass` for what sticks to the
wall; `foot` for seeds; `top`; `laid` in a tin; `folded` for a leaf only.
`piled` is settled, but just as many as `count` says: for crates and nets.
`racked` is for eggs, and `hung` for what is on a hook.

`colour`, `second` and `third` go to skin, inside and lines as the kind has
them. On fish, `colour` is the flesh, `second` the skin and `third` the fat.
`lets` is the light through two millimetres. `stain` is paste on it.

Faults, by name:

- **black jam**: dark between the pieces. The liquid sends no light back. Give
  it `milk` of a third and a bright `shade`.
- **wood chips**: kimchi made of small flat bits. Kimchi is a few big leaves,
  folded, with ribs. Seven leaves to a small jar, not a hundred and fifty.
- **clean cabbage**: no `stain`, or a `stained` under .4.
- **red all over**: `stained` over .75. The ribs have to stay pale.
- **gravel**: fruit laid `loose` runs through itself. Use `settled`.
- **twins**: two contents with one `index`. Slayer takes them for one liquid and
  refuses. Give each its own, a thousandth apart.
- **one jar, thirty times**: use `stowed`. It turns them, pushes some back, and
  leaves some half empty. What is in each is turned its own way round too, so
  two `sorts` look like many, and a hundred jars weigh little more than two.

```yaml
version: 1
name: larder-shelf
parts:
  - {name: board, shape: box, finish: varnish, at: [0,-0.015,0], size: [1.0,0.03,0.3]}
  - {name: cherries, shape: vessel, at: [-0.4,0,0], repeat: 6, step: [0.106,0,0], seed: 3, stowed: {turn-deg: 15, back: 0.03, full: [0.86,0.86,0.5]}, vessel: {form: clip-jar, holds: cherries, label: {art: hers, words: [cherries, june], picture: cherry, from: 0.028, to: 0.068, wide-deg: 74}}}
  - {name: kimchi, shape: vessel, at: [0.32,0,0], seed: 4, vessel: {form: crock-jar, holds: kimchi, full: 0.92, label: {art: kimchi, words: [whole leaf], from: 0.028, to: 0.066, wide-deg: 59, turn-deg: 90}}}
```

## 2. Labels: `label`, `top` and `side`

An `art` from `labels.yaml`, with the `words` and the `picture` it leaves open.
`hers` is written by hand, in small letters. `inks` changes one ink for another.
Words that are too long are set smaller, and refused when they could not be read.

A label's art has a shape. Give it the same one on the glass: `wide-deg` is
57.3 times the width over the radius there. If not, paper is left round it.

Faults, by name:

- **blank paper**: refused. There is no label without an art.
- **borrowed name**: a real maker's name or mark. Say what is in it instead.
- **label over the food**: on a jar one wants to see into, turn the label to the
  side with `turn-deg`, or stick it low.
- **behind the bar**: a rail across the words. Keep a rail at the jars' feet.

## 3. Tins, crocks, kegs, canisters, boxes: `shape: ware`

A tin is known by its rolled rim, by the steps pressed in its lid, and by its key
or ring. Its lid is the picture and its side is a word that goes round. Stacked,
only the side shows, so stand one up in front, `turn-deg: [76, 0, 0]`.

A crock is grey, with blue on it and two ears. A keg is staves in hoops, wider in
the middle. A lacquer box is a black that mirrors, with gold on it.

Faults, by name:

- **a box of nothing**: a plain box where a tin should be.
- **lying about**: at sea a tin leans on something or is held. Put what is stood
  up against a stack, behind a rail.
- **dry sardines**: `open: true` with nothing in `holds`.

```yaml
version: 1
name: larder-tins
parts:
  - {name: board, shape: box, finish: varnish, at: [0,-0.015,0], size: [0.9,0.03,0.3]}
  - {name: stack, shape: ware, at: [-0.2,0,-0.05], repeat: 3, step: [0.115,0,0], rows: [{count: 4, step: [0,0.0292,0]}], seed: 1, stowed: {turn-deg: 3, gone: [11]}, ware: {form: sardine-tin, top: {art: sardine-lid}, side: {art: sardine-side}}}
  - {name: shown, shape: ware, at: [-0.085,0.0295,-0.012], turn-deg: [76,0,0], ware: {form: sardine-tin, top: {art: sardine-lid}, side: {art: sardine-side}}}
  - {name: open, shape: ware, at: [0.18,0,0.05], ware: {form: sardine-tin, side: {art: sardine-side}, open: true, holds: sardines-laid}}
  - {name: crock, shape: ware, at: [0.34,0,0], ware: {form: small-crock, side: {art: crock, words: [haring]}}}
```

## 4. Provisions for a long time: sacks, cases, crates, nets and hooks

These are wares too. What they hold is in `provisions.yaml`: `flour`, `rice`,
`coffee`, `potatoes`, `ham`. A new one is a row there and no code. Fine dry goods
are a `heap`, with a size of `grain`; the rest are `bits`.

A `sack` lies down, its hems to left and right, and its `side` is brushed on its
front. An `open-sack` stands with its mouth rolled down. A `case` is nailed deal
with rope to lift it by, a `crate` is slats with a paper label, a `bin` has a lid
on straps, an `egg-rack` stacks.

A `hook` and an `onion-net` hang down from their place, so put the place at the
middle of a rail's top. A `cargo-net` stands before a stack. A `ledger` lies open.
A `dial`, a `big-dial` and a `slate` are cards that stand up and face plus z. Put a
dial's own brass case round it, and its hand a few millimetres before it.

`side` is a stencil on a sack, a case and a bin: `art: sack` or `case`, whose
white is the cloth or the wood.

Reckon before stowing: people, days, a day's share, and what a sack holds. A kilo
and a quarter of dry food a day for each is near it.

Faults, by name:

- **a shop, not a ship**: one row to a shelf and air over it. Fill to the
  deckhead, leave a way as wide as shoulders, and tie it down.
- **bricks**: sacks set a whole thickness apart. Step them .15 for a sack .17
  thick, so that they bed into each other, and turn them a little.
- **one sack, ninety times**: give `stowed` four `sorts` where they lie side by
  side.
- **heavy above**: flour and casks low, eggs and sausage high.
- **floating**: a hook with no rail, a stack with no bearers, a net on nothing.
- **ham in the face**: hang meat over what nobody walks through.

```yaml
version: 1
name: larder-provisions
parts:
  - {name: sole, shape: box, finish: sole, at: [0,-0.03,0], size: [2.6,0.06,1.2]}
  - {name: flour, shape: ware, at: [-0.80,0,0], repeat: 3, step: [0,0.150,0], seed: 1, stowed: {turn-deg: 3, back: 0.01, sorts: 3}, ware: {form: sack, side: {art: sack, words: [MEEL, 25 KG]}}}
  - {name: tuna, shape: ware, at: [-0.10,0,0], repeat: 2, step: [0,0.252,0], seed: 2, stowed: {turn-deg: 2}, ware: {form: case, side: {art: case, words: [TONIJN, 24 x 200 G], picture: tuna}}}
  - {name: oranges, shape: ware, at: [0.45,0,0], seed: 3, ware: {form: crate, holds: oranges, side: {art: fruit, words: [ORANJES, sevilla], picture: orange}}}
  - {name: coffee, shape: ware, at: [0.98,0,0], seed: 4, ware: {form: open-sack, holds: coffee, side: {art: case, words: [KOFFIE, 40 KG], picture: bean}}}
  - {name: rail, shape: beam, finish: gunmetal, radius: 0.0085, points: [[-1.2,1.602,0],[1.2,1.602,0]]}
  - {name: hams, shape: ware, at: [-0.75,1.6,0], repeat: 3, step: [0.34,0,0], seed: 5, stowed: {turn-deg: 20, sorts: 3}, ware: {form: hook, holds: ham}}
  - {name: onions, shape: ware, at: [0.60,1.6,0], seed: 6, ware: {form: onion-net, holds: onions}}
```

## 5. Rope: `shape: rope`

Known by three strands going round one way, a turn in about three thicknesses,
and by the yarns in each going the other, so that they lie nearly along it.
`coil` puts it down on a deck, and `points` say where its end goes after.

Faults, by name:

- **pool float**: a smooth ring. It is a stack of `turned` rings, not a rope.
- **candy cane**: `lay` over 5. The strands hardly go round.
- **a perfect coil**: `loose` of nought. Nobody puts one down so; use a third.

```yaml
version: 1
name: larder-rope
parts:
  - {name: coil, shape: rope, seed: 1, rope: {radius: 0.0125, colour: [0.42,0.29,0.13], coil: {radius: 0.2, turns: 7, loose: 0.35}}}
```

## 6. Bottles at sea: `shape: cradle` and `shape: stay-bar`

A ship rolls more than she pitches, so a bottle lies fore and aft. A `cradle` is
one lying bottle with a chock under its belly and one under its neck, cut to it
and lined with leather. It lies along z, its foot at the part's own place and its
middle at that height; `foot` is how far under the middle the shelf is.

A `stay-bar` lies along z in front of a row, in open catches. Its `sleeves` are
leather, where it meets the bottles. `arm` reaches back to the posts.

Faults, by name:

- **a wine shop**: necks to the walk, nothing holding them. One roll empties it.
- **label to the floor**: a lying bottle's label is under it at `turn-deg: 0`.
  125 faces up and to starboard, -125 up and to port.
- **heavy above**: champagne on the top row. Heaviest goes lowest.
- **the bar in the air**: too far from the glass to stop anything. Its leather
  should touch.

```yaml
version: 1
name: larder-cradles
parts:
  - {name: board, shape: box, finish: varnish, at: [0,-0.011,0.35], size: [0.3,0.022,0.8]}
  - {name: bottles, shape: cradle, at: [0,0.058,0], repeat: 2, step: [0,0,0.36], cradle: {foot: 0.058}, vessel: {form: claret, holds: red-wine, lying: true, label: {art: wine, words: [CHIANTI, red], from: 0.055, to: 0.127, wide-deg: 128, turn-deg: 125}}}
  - {name: bar, shape: stay-bar, at: [0.0463,0.058,0.35], stay-bar: {length: 0.8, radius: 0.006, sleeves: [-0.26,0.10], sleeve: 0.034, arm: -0.014}}
```
