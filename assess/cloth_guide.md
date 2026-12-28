Cloth that hangs with nobody in it: towels and jerseys on a rail, and the slack of an empty suit.

This is for an author who cannot see. It says what each is known by, what goes
wrong with it, by name, and gives a file that loads.

## 1. Over a rail: `shape: hung-cloth`

One piece of cloth over a bar, falling on both sides. The part's place is the
middle of the bar, which runs along x; the front falls toward plus z. `front` and
`back` are how far down each side hangs, and are hardly ever the same.

`weave` is `terry` for a towel, `knit` for wool, `canvas` for a sail or a coat.
`stripes` are given from the hem: how far, and how wide.

A jersey is three of them on one rail: a wide one for its body, and a narrow one at
each side for its sleeves, a little thicker. The sleeves lie on top: give them a `bar`
2 cm bigger, and put them 1 cm forward, or they go through the body's folds.

## 2. Nobody in it: `slack` on a `limb`

A sleeve, a leg or the body of a suit is a `limb`: places down its middle, with how
far it reaches across z and the other way. With no `slack` it is full, as if somebody
were in it. `slack` lets it fall in: `folds` round it, `deep` as a share of its own
thickness, and `crumple` for creases across.

Make the limb itself flatter too: a hung body is .20 by .07, not .20 by .20. Hang it
from something with shoulders, and leave the collar open, so that one sees in.

Faults, by name:

- **somebody in it**: full arms and legs, standing off the wall. Give it `slack`, and
  let the arms fall straight down.
- **cardboard**: `deep` under .2, or folds all alike. Use .4 to .55.
- **a bag of string**: `deep` over .65. The cloth has all gone in.
- **one towel, twice**: the same `seed`, the same drop. Change both.
- **the hanger's square**: front and back the same length. Somebody threw it there.
- **through the rail**: `bar` smaller than the rail it is on.

```yaml
version: 1
name: cloth-on-a-rail
parts:
  - {name: rail, shape: beam, finish: polished-brass, radius: 0.012, points: [[-0.9,0,0],[0.9,0,0]]}
  - {name: towel, shape: hung-cloth, finish: paper, colour: [0.62,0.58,0.49], at: [-0.62,0,0], seed: 1, cloth: {wide: 0.32, front: 0.62, back: 0.50, bar: 0.013, thick: 0.007, folds: 2, deep: 0.02, weave: terry, stripe: [0.03,0.06,0.18], stripes: [[0.06,0.016]]}}
  - {name: jersey, shape: hung-cloth, finish: paper, colour: [0.58,0.52,0.40], at: [0,0,0], seed: 2, cloth: {wide: 0.44, front: 0.60, back: 0.52, bar: 0.013, thick: 0.008, folds: 3, deep: 0.03, weave: knit, stripe: [0.44,0.38,0.28], stripes: [[0.03,0.012]]}}
  - {name: jersey-sleeve, shape: hung-cloth, finish: paper, colour: [0.58,0.52,0.40], at: [-0.19,0,0.010], seed: 3, repeat: 2, step: [0.38,0,0], cloth: {wide: 0.125, front: 0.46, back: 0.12, bar: 0.033, thick: 0.013, folds: 1, deep: 0.022, weave: knit, stripe: [0.44,0.38,0.28], stripes: [[0.03,0.014]]}}
  - {name: leg, shape: limb, finish: alcantara, colour: [0.30,0.215,0.115], seed: 4, limb: [[0.62,0.012,0,0.066,0.090],[0.62,-0.20,0,0.066,0.092],[0.62,-0.45,0,0.054,0.080],[0.62,-0.70,0,0.046,0.072]], slack: {folds: 7, deep: 0.5, crumple: 0.14}}
```
