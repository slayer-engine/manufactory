# bioforms/muscle

rg search terms: muscle, flesh, bone rows, quadruped, stance, pose, melt, skin
field, rest place, Stand, Lay, Skin, Surface

**What it is.** An animal's skin from rows of bone and muscle, as a book writes
them. `Stand` poses the bones, `Lay` puts each muscle where its bone went and
presses the hollows in, and `Body.Skin` meshes the whole. Every corner of the
skin knows where it was at rest, which is what a coat is painted and grown by.

**Where it sits.** Imported by the mammals that are made this way, the antelopes
and the dogs. It leans on `bioforms/skeleton` and `manufacture/geometry`. It
knows no animal.

**Start reading at.** `body.go` for `Row` and `Body`; `stance.go` for `Bone`,
`Turn` and `Stance`.

**Folds.** A `Row` with `Fold` set is soft hide that lies so in one pose, laid
after the muscles. It has shape and nothing else: the hide over it is the nearest
muscle's, one of a pair counting for little where the fold covers it, and
`Body.Lowest` does not stand on it.

**A skin that moves.** `Body.Hide` cuts a skin once, standing, and `Hide.On`
puts the same corners and faces on the body in any other pose: each corner is
carried by its nearest bones and brought to the flesh of the few muscles near
it. What is rooted in it stays where it grew, so a coat does not boil from frame
to frame, and a pose costs a sixth of cutting one.

It takes no folds, so a dog asleep is still cut in its pose. Where two parts
press together the hide goes in between them, and does not fill the crease as a
cut skin does. `holding.go` says what holds a corner. Where a leg is thrown far
it may still fold over: a hole is where a ray meets the back of the skin first.

**Notes.** Muscles one after another in a book melt in that order, a pair into
each other first. The nilgai is held to the last bit by nothing but care: compare
its skin before and after a change here.
