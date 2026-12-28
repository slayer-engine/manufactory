# Endeavour, 1934: how she was built, and what went wrong

The J-class cutter as she was raced in September 1934: dark blue, white boot
top, red below. Recipe: endeavour-1934.yaml, beside this page. One cycle so far.
No photograph or drawing was looked at: she is built from published numbers and
published text.

Poses: `sailing`, close hauled with the wind over her starboard side, heeled 17
degrees to port; `port-tack`, the same with the wind over the other side;
`spinnaker`, off the wind; `upright`. Variant `bare-poles`.

`port-tack` is no mirror. Her sails, sheets, runners and bowed stays go across,
and she and her boom swing the other way. Her hull, her deck and her number
stay, and the number is still higher on the starboard side of the sail. Any
pose of hers may say `tack: port`.

## The numbers

y 0 is the water, x out to starboard, z aft, and z 0 halfway along her.

Published:

| what | metres | from |
|---|---|---|
| length overall | 39.47 (129 ft 6 in) | Wikipedia; cupinfo gives 129.8 ft |
| waterline as raced | 25.4 (83 ft 3 in) | the J Class Association |
| beam | 6.71 (22 ft) | the same |
| draught | 4.50 (14 ft 9 in) | Wikipedia |
| rated sail area | 702 square metres (7,561 sq ft) | cupinfo |
| mast above the deck | 46.9 (154 ft) | a university page on the class |
| mast across | 0.56 (22 in), steel | a newspaper archive, from a search |

The waterline of 88 ft 2 in printed everywhere is today's boat, which is heavier.

Published features: the quadrilateral jib with two sheets; more winches than her
rival; a spinnaker much larger than her rival's, with "a vertical line of holes
down the centreline" (americascup.com, history, 1934), which the newspapers of
that week called the Annie Oakley.

Guessed: the overhangs, freeboard, sheer and every hull section; the mast's
place; boom 20.2, after Enterprise's 66 ft 6 in; every deck fitting; the buff of
the spars.

Guessed of the spinnaker: its area, 900 square metres, one and a half times its
luff times its pole; its cloth and colour; the pole, 16 m, as long as the
headstay's foot is ahead of the mast; how it was braced and sheeted. The 18,000
square feet that is often quoted, 1,672 square metres, is Endeavour II's of 1936.

## What went wrong

Worst first.

1. The quadrilateral jib stood through the shrouds. Its clew was too near the
   mast. Found by eye; assess had passed it. It is a check now, sail-through,
   and it asks the same of every sail.
2. The hull was refused, "two faces run an edge the same way", where the keel's
   line turns sharply. The two sides of a rails body meet down the middle, and
   if the rail beside the keel has fewer points than the keel the two skins
   cross. Give every low rail a point wherever the keel has one.
3. The counter had a bump under the transom. The keel's line broke there at two
   points 40 cm apart and the rails beside it did not. Points at 18.9, 19.15 and
   19.35 on all of them took it out.
4. A line traced on the flat side view stopped short of both ends. The hull is
   3.3 m wide amidships and 1 m at the ends, and a trace gives up when the skin
   is more than reach further away than the nearest. Write reach: 4 for a boat.
   At the very stem the skin is too oblique, and the trace is refused: begin the
   gold line 1.8 m aft of it.
5. Gold as polished metal showed only the sky, and was grey. Gold leaf at that
   distance is a colour: give the part one.
6. Moulded sails: yarns in pieces 75 cm long cut under the belly and came
   through as dashes. No piece laid on a curve may be longer than the cloth's
   own faces.
7. A scallop of 12 mm at each slide of a jib looked like bites out of the cloth
   wherever the sun came along the luff. 5 mm is enough.
8. The spinnaker's cloth was crumpled like paper: its waves were half a metre
   long and too steep. Light cloth lifts in wide, soft waves.
9. The deck mirrored the sky. Scrubbed teak has little gloss; so has a varnished
   hatch seen from above, .35 and not more.
10. The spinnaker's pole ended half a metre under the corner it should hold. A
    part's turn-deg goes about x first and then about y, so a small turn about x
    raises or lowers the far end wherever y points it: under nought raises it.
    Found by assess, which said only that the lift on its end was floating.

## Light through a sail

Say it in the set, under `world: surfaces:`, with slayer's `sheet`, by the names
the cloths go by:

| cloth | names | lets through |
|---|---|---|
| spinnaker | `spinnaker*`, `doubled spinnaker*` | .30 .28 .24, `forward` .35 over 14 degrees |
| cotton | `sailcloth*`, `doubled sailcloth*` | .14 .125 .095, all of it spread |

These are guesses. What a cloth sends back and what it lets through come to
under one, which is why the spinnaker's colour is as dark as .64.

`lit` is a glow that stands in where the set says nothing. It lights both sides
the same, throws nothing on the water, and shines at night. A sheet puts it out.

## Assess, and what is false in it

- `daylight` sees right through the hull from the side, with nine holes, and
  offers walls to paste. There is one opening, the cockpit in the deck. Do not
  paste them: they come out through the keel.
- `corner-hard` on the deck's edge is true, and wanted: the topsides end there,
  under the rail that covers it.
- `part-faceted` on the winches. Small things, seen only from the deck.

## In what order to build it next time

1. The keel's line, then the deck's edge, by number. Draw side, front and top
   with nothing on them.
2. The rails between, each with the keel's stations.
3. The mast, the stays, and what each is made fast to.
4. The sails, corners first. Read what sail-through says before looking.
5. The deck and its fittings last.
