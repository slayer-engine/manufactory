Warp is for what is fixed to a car's body and has an edge or a hollow of its own.

Read the coachwork guide first: the body is rails, holes are openings, glass and
lids are traces. Warp is for everything that is fixed to that body and has an
edge or a hollow of its own: lamps, mirrors, wing feet, pipes, louvres, wheels.

## 1. Draw the body alone. Add nothing until its side, front and top are right.

## 2. Which shape

| You want | Use | Its keys |
|---|---|---|
| a pipe, rod, stalk, rail, exhaust, or a ring round a lamp | `warp-sweep` | `radius`, `knots`; for a hollow one `inner-start-radius` and `open-ends: true` |
| a disc, plug, lens, or anything that tapers | `warp-tube` | `start`, `end`, `start-radius`, `end-radius`; hollow as above, plus `inner-end-radius` |
| a mirror shell, a wing foot, a bar with flat sides and round corners | `warp-profile` | `knots`, `start-profile`, `end-profile`, each [half width, half height, corner radius] |
| a small curved panel or lip, plain | `warp-coons` | `coons:` `south`, `north`, `west`, `east`, `thickness`; it also takes `slot-arrays` and `grooves`, but see below |
| a whole wheel: tyre, rim, spokes, disc, nuts | `warp-wheel` | `size` [radius, width, dish], `count` of spokes, `at`, `mirror: true` |

Not warp:
- the body: rails. A lid, window or shut line: a trace. An intake: an opening.
- louvres and gills that anyone will look at: the edge of a slot in a `warp-coons`
  comes out as saw teeth. Cut an opening in the body, put a
  dark box behind it, and set the blades in it as small parts of their own.
- a wing's blade, or anything long and thin and not round: `foil`, whose
  `sections` are [out, up, front edge along, chord, thickness].

Any warp shape but the wheel may be cut with `subtract` or joined with `combine`
(`smooth-union`, `smooth-radius`). Only warp shapes may. A `subtract` on a body
is refused: use `openings`.

## 3. The size rule

A warp part is cut into cells, 72 along its longest side, and anything thinner
than 3 cells comes out torn. So nothing in a part may be thinner than its longest
side divided by 24: not the part, a wall, a slot, or what is left under a slot.

| longest side | thinnest thing in it |
|---|---|
| 0.15 m, a lamp | 6 mm |
| 0.30 m, a mirror or a foot | 13 mm |
| 0.45 m, a panel | 19 mm |
| 1.2 m, a wing | 50 mm: too thick, so use `foil` |
| 4.5 m, a body | 19 cm: so use rails |

Two ways round it: make several small parts and not one large one, or use
`warp-sweep`. A round sweep is drawn from its own rings and not in cells, and is
exact at any length, solid or with `open-ends: true`.

## 4. Where it goes: say one of these

- `at: [out, up, along]`, with `turn-deg` if it is turned. For a pair add
  `mirror: true` and write only the starboard one, the side where out is positive.
- `on: {part: body/shell, z: along, up: height}` puts it on the side of the body,
  and `out:` in place of `up:` on the top. It finds the skin for you. The part's
  own y then points out of the skin. `mirror: true` works here too.
- `mount: name`, for many parts on one place, named at the top of the file:
  `mounts: {name: {at: [...], turn-deg: [...]}}`. A part on it
  takes `mirror` only if the mount says `mirror: true` too. What hinges is a mount
  as well: see the joints guide.

All numbers inside the part are measured from there. Along is z: aft is plus.
`turn-deg: [a, b, c]` turns it about x first, then y, then z.

## 5. Make it touch

- Start a foot, a stalk or a pipe 2 to 5 cm inside the body, never at the skin.
- A flat thing on a round body touches in the middle, and its corners hang in the
  air. Sink it until every edge is under the skin, or curve it as the body curves.
- A lamp goes into a hole: an opening in the body, then rings and discs that all
  have the same `at`. The rim may stand out 5 mm; the glass is 10 mm or more behind it.
- Layers of a lamp touch or overlap by 1 or 2 mm. Two faces in one place flicker.
- Bright metal is `plate`, or `nickel` before about 1930; `chrome` is a grey gloss.
  Plate mirrors the room, so give the scene something bright and something dark.
- `tangent` is the way the line runs there, about as long as the gap to the next
  knot. For a straight one, use end minus start for both. In the middle of a bend,
  point it from the knot before to the knot after, no longer than the shorter gap.

## 6. When it is refused

| It says | Do this |
|---|---|
| mirror does not go with mount | take `mount` out and write `at`, or give the mount `mirror: true` |
| ... does nothing on shape ... | the key belongs to another shape: it says which |
| on says where the part is | take out `at` and `mount`, or take out `on` |
| unknown mount | spell it as it is under `mounts` |
| outer radii (0, 0) must be positive | a tube needs `start-radius`, a sweep `radius` |
| inner radii must stay in [0, outer) | the hollow is wider than the tube |
| open ends require positive inner radius | add `inner-start-radius`, or take out `open-ends` |
| too short for closed wall | a ring needs `open-ends: true` |
| bend radius pinches sweep wall | the bend is too tight: thinner, or a wider bend. It says how wide |
| degenerate tangent | start and end are the same, or a tangent is near three times the gap: shorten it |
| up is nearly collinear | give `up` a direction across the line, not along it |
| corner in [0, min(w,h)] | the corner radius is larger than half the thickness |
| raked trim normal exceeds 60 degrees | cut the end less steeply |
| do not meet at corners | the four curves share corners: south and west start together, south's end is east's start, west's end is north's start, north and east end together |
| folds over | south and north must both run the same way, and so must west and east |
| endpoints must lie in [0, 1] | the last slot is off the panel: fewer, or a smaller step |
| invalid "warp-wheel" geometry | `size` needs three numbers, `count` 1 to 48, dish under 0.45 of the width |
| exceeds allowed envelope | a `warp-wheel` in a narrow tyre: a smaller dish, or more spokes |
| invalid finish | one of: body lacquer trim rubber metal dark glass clear-glass coated-glass window-glass exhaust brass ruby amber chrome gunmetal plate nickel |

## 7. An example that works

These go under `parts:` of the coupe in the coachwork guide. The body has one
more opening, for the lamps:
`{view: rear, oval: [0.36,0.54,0.070,0.070], mirror: true, lip: 0.05}`

```yaml
  # a lamp, in its hole: every layer has the same at, so they share one middle.
  # its own z runs aft, out of the car; the rim is at 0 and all else is behind.
  - {name: lamp/back, shape: warp-tube, finish: dark, at: [0.36,0.54,1.95], mirror: true, start: [0,0,-0.060], end: [0,0,-0.045], start-radius: 0.075}
  - {name: lamp/bezel, shape: warp-sweep, finish: plate, at: [0.36,0.54,1.95], mirror: true, radius: 0.074, inner-start-radius: 0.064, open-ends: true, knots: [{at: [0,0,-0.050], tangent: [0,0,0.056]}, {at: [0,0,0.006], tangent: [0,0,0.056]}]}
  - {name: lamp/red-ring, shape: warp-sweep, finish: ruby, at: [0.36,0.54,1.95], mirror: true, radius: 0.064, inner-start-radius: 0.038, open-ends: true, knots: [{at: [0,0,-0.050], tangent: [0,0,0.038]}, {at: [0,0,-0.012], tangent: [0,0,0.038]}]}
  - {name: lamp/inner-ring, shape: warp-sweep, finish: plate, at: [0.36,0.54,1.95], mirror: true, radius: 0.038, inner-start-radius: 0.032, open-ends: true, knots: [{at: [0,0,-0.050], tangent: [0,0,0.046]}, {at: [0,0,-0.004], tangent: [0,0,0.046]}]}
  - {name: lamp/core, shape: warp-tube, finish: amber, at: [0.36,0.54,1.95], mirror: true, start: [0,0,-0.050], end: [0,0,-0.014], start-radius: 0.032, end-radius: 0.028}
  # a door mirror: a stalk that starts inside the door, and a shell on its end
  - {name: mirror/stalk, shape: warp-sweep, finish: lacquer, at: [0.66,0.85,-0.40], mirror: true, radius: 0.012, knots: [{at: [0,-0.02,0], tangent: [0.10,0.06,0]}, {at: [0.12,0.07,0], tangent: [0.12,0.05,0]}]}
  - {name: mirror/shell, shape: warp-profile, finish: lacquer, at: [0.80,0.93,-0.40], mirror: true, knots: [{at: [0,0,-0.05], tangent: [0,0,0.10]}, {at: [0,0,0.05], tangent: [0,0,0.10]}], start-profile: [0.050,0.030,0.028], end-profile: [0.080,0.050,0.040]}
  # a wing: the blade is long and thin, so it is a foil; its feet are warp, and
  # go into the blade above and into the deck below
  - {name: wing/blade, shape: foil, finish: lacquer, mirror: true, sections: [[0,1.02,1.55,0.22,0.030],[0.40,1.02,1.56,0.21,0.030],[0.64,1.00,1.60,0.16,0.024]]}
  - {name: wing/foot, shape: warp-profile, finish: lacquer, at: [0.36,0.90,1.64], mirror: true, knots: [{at: [0,-0.15,0], tangent: [0,0.27,0]}, {at: [0,0.12,0], tangent: [0,0.27,0]}], start-profile: [0.014,0.070,0.012], end-profile: [0.011,0.045,0.010]}
  # an exhaust: a hollow sweep, exact at any length, that starts under the car
  - {name: exhaust/pipe, shape: warp-sweep, finish: exhaust, at: [0.22,0.27,1.55], mirror: true, radius: 0.036, inner-start-radius: 0.029, open-ends: true, knots: [{at: [0,-0.05,0], tangent: [0,0,0.45]}, {at: [0,-0.01,0.45], tangent: [0,0,0.45]}]}
  # wheels come whole: tyre, spokes, disc and nuts
  - {name: wheel/front, shape: warp-wheel, finish: gunmetal, at: [0.71,0.30,-1.15], size: [0.30,0.19,0.03], count: 5, mirror: true}
  - {name: wheel/rear, shape: warp-wheel, finish: gunmetal, at: [0.72,0.30,1.15], size: [0.30,0.19,0.03], count: 5, mirror: true}
```

The whole file is doc/examples/warp-fittings.yaml.

