# Comanche: how she was built, and what went wrong

The hundred foot ocean racer of 2014, by VPLP and Guillaume Verdier, built by
Hodgdon in Maine. Recipe: comanche-100.yaml, beside this page. One cycle so far.
No photograph or drawing was looked at: every number that is not published is a
guess from text, and no fresh judge has seen her yet.

## The numbers

Axes: the waterline is y 0, the middle line x 0 with starboard plus, the bow
z -15.24, and aft is plus. A rail point is [along, out, up], which is [z, x, y].

Published, and used:

| what | metres | who says |
|---|---|---|
| length | 30.48 | Hodgdon; VPLP has 30.45 |
| beam | 7.85 | Wikipedia; Yachting World 7.80; VPLP "approx. 8" |
| draught | 6.80 | VPLP; Yachting World 6.50 |
| weight | 31 tonnes | Yachting World; the designers "under 30" |
| mast | 46 long, 47 to 48 above the water | Yachting World, the designers |
| mast stands | more than half way aft, on deck, over the keel | Boat International |
| spreaders | four pairs, swept | Yachting World, Boat International |
| backstays | one to each corner of the transom, with three deflectors | the same |
| keel | swings 35 degrees each way | Yachting World |
| daggerboards | 18 feet, 5.5 m | Soundings |
| mainsail | 410 square metres | Yachting World |

She has no turning wing mast and no outriggers: no source gives her either.

Guessed:

| what | value |
|---|---|
| deck edge above the water, bow / highest / stern | 1.98 / 2.09 at z -6 / 1.46 |
| chine above the water, bow / middle / stern | 1.28 / 0.64 / 0.46 |
| depth of the hull without the keel | 0.53 |
| half width at 3, 6, 9, 12 and 15 m from the bow | 1.44, 2.31, 2.98, 3.44, 3.71 |
| widest | z +8.8, 3.925 a side; 3.82 at the transom |
| keel's hinge | y -0.50, z +0.66 |
| boards | mouth at x 1.99, z -0.64, leaning 17 degrees outboard; 0.80 wide |
| rudders | two, at x 2.75, z 13.66, leaning 15 degrees outboard; 2.75 long |
| bowsprit | 2.6 beyond the bow |
| mast's rake | 3 degrees |
| spreaders above the step | 10, 19.3, 28, 36; 2.30, 1.95, 1.55, 1.10 long |
| boom | 15.0 long, ends 0.8 past the transom |
| cockpit | z 4.2 to the transom, 5.5 to 5.8 wide, half a metre deep |

## The order that worked

1. One table: at each place along her, how wide and high the deck's edge is, how
   wide and high the chine, how deep the keel, how full the bottom. Every rail is
   worked out from it, so all of them are fair together.
2. From the same table, the water she pushes aside. The first table gave 28.1
   cubic metres. With the keel, boards and rudders that is about the 30 her
   weight asks for. A hull drawn by eye does not float at its marks.
3. Two skins that meet at the chine: black above, red below. The paint ends
   exactly at the edge, with nothing laid on.
4. The keel, the boards and the rudders, each on a mount at its own hinge, before
   anything on deck.
5. Deck, cockpit, mast and wires; then the sails.
6. The joints: the keel turns on its hinge, 35 degrees each way; the boards slide
   3.2; the rudders turn; and `root: ship` heels and lifts the whole of her.
7. The poses. Work out from the same table how high she floats when she heels, and
   only then choose the heel. Look at the lee deck's height first.
8. The spinnaker last, once the boom and its sheets have settled.

## The poses

| pose | heel | bow up | lifted | keel | what else |
|---|---|---|---|---|---|
| upright | 0 | 0 | 0 | middle | the first pose, and all that assess looks at |
| reaching | 20 | 1.0 | 0.45 | 35 to weather | lee board down, weather board up |
| full-send | 25 | 1.25 | 0.90 | 35 to weather | the same, and the rudders turned |

Heels are to starboard, so the wind is always over her port side. In full-send her
hull holds 11.1 cubic metres of the 28 it holds at rest: speed carries the rest.

Three variants: bare-poles, under-sail, under-spinnaker. The spinnaker is 1,100
square metres, which is published. Its corners, its colours and the 18 degrees the
boom is let out for it are guesses.

The sun comes through its cloth only if the set says so, by `sheet` under `world:
surfaces:`. The red and the crown want separate lines, `"spinnaker, *"` and
`"spinnaker crown*"`, and so does the doubled cloth of each. Red cloth that lets
0.32 of the red through, and a crown that lets 0.02, give the shaded side its colour
back. Seen from ahead the light still comes in saw-toothed patches near the far
edge, a step to each panel. That is not mended.

## What went wrong

- **The topsides waved.** The deck's edge was three rails a few centimetres apart
  with no edge among them, and the skin swung past them on both sides, so that the
  flat side was hollow. Seen from astern, by eye. Two rails with `edge: true` and a
  flat of 3.5 cm between them mended it.
- **The cockpit was floored over.** A trace lies on the skin as it was before its
  openings were cut, so the painted deck went straight over the hole. Draw a deck
  in pieces that stop at the cut. By eye.
- **Four spokes flew off the port wheel.** `around` with `mirror: true` goes round
  the starboard place on both sides. Write such a part once a side. By eye.
- **A straight wire stopped the engine.** A straight `warp-sweep` is refused for
  some lengths, with "curve query outside domain", by a rounding. Use a `beam`.
- **The tub's end lay in the same plane as the transom**, and the two flickered.
  It ends a centimetre short now. By eye.
- **There was a slot at the stem.** The two skins' end lids stopped at different
  heights and daylight showed between them. Both end at the chine's height now.
- **The lee cockpit was under water.** Heeled 27 degrees with the bow up 3, a pose
  chosen by eye put her lee deck below the sea near the stern. No finding said so.
  The heel, the trim and the lift now come from her lines.
- **The spinnaker went through the mainsail.** Its back edge crossed the main near
  the head. Assess said so, by sail-through. The boom was let out to 18 degrees
  and the sail's clew moved outward and up.
- **The spinnaker's foot dipped in the sea** when she heeled. The clew stands at
  8.2 now, and the foot has little round to it. By eye.
- **A flown sail takes no `rope`.** The recipe is refused with one.

## Still wrong

- Nothing here has been held against a drawing or a photograph. The freeboard,
  the chine, the plan forward and the shape of the bow want it first.
- The wheels do not turn with the rudders, and do not move along their slots.
- The keel meets the hull with no slot and no fairing.
- The bottom has slight waves between its stations. They show only in what the
  paint mirrors, seen nearly edge on.
- The spinnaker's lazy sheet is missing, with the halyards, the clutches and most
  of the running rope. There is nobody aboard.
- Her war paint, and the spinnaker's colours, are made up.
