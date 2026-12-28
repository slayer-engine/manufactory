# bioforms/walking

rg search terms: walk, walks, trot, scamper, gallop, gait, quadruped, dog, footfall, claws, sill, skid, sit, sniff, shake, ears, tail, collar, vial, path, legs, after, acts, temper, step, coaming, slope, ride, lift, careful

**What it is.** The rig that moves a body on four legs. An author writes a
`Spec`: a way, as points in time, as legs, or after another walker, and the
acts along it. A breed's book writes `Moves`: its gaits, the angles its feet are
carried at, its postures, how its ears and tail hang. `New` works the walk out
for a `Body`, and `Walk.At` is then every joint's turn at any moment, and where
the animal is.

Feet come first. Each is put down where its joint will be half way through its
time down, and stays there; the body goes over it, and each leg is worked out
from its foot. So a foot that bears does not slide, except in a skid, where all
four do together. Between two gaits every number goes from the one to the other.

The floor may go up: `steps` are edges and slopes, and `rides` are floors that
carry it, as a lift does. A `careful` animal has one foot in the air at a time,
the one left furthest behind first, and its body goes with its feet and not with
the way. A walk that has none of the three is what it was without them.

`Touches`, `Scrapes` and `Knocks` are every moment that can be heard: claws on
the floor, a foot that slides, the vial on a collar striking its ring or plate.
They come from the walk that is drawn.

`Faults`, `Meets` and `Solids` say what an author cannot see: a foot that slides
or floats, a corner too tight, two animals in step or in one another, one
through a post. They ask the bones, and not the walk's own word.

**Where it sits.** Imported by `manufacture` and the canids package. It leans on
`bioforms/way` for what any animal on a way needs, `bioforms/muscle` for posing
bones, and `maths`. It knows no species and no skin.

**Start reading at.** `spec.go` for what an author writes; `moves.go` for what a
book does; `steps.go` for feet; `floors.go` for steps, rides and care; `walk.go`
for `At`; `leg.go` for how a leg is worked out.

**Notes.** What was published and what was chosen is said beside each number.
`Touch` in a gait may be over one: 1.03 is .03 of the next stride, and between two
gaits a foot's time goes from the one number to the other.
