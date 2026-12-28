# bioforms/swimming

rg search terms: swim, swims, dolphin, whale, tail beat, flukes, Strouhal, bow ride, leap, breach, roll, dive, blowhole, path, legs, acts, temper

**What it is.** The rig that swims a body whose tail beats up and down.
An author writes a `Spec`: a way, as points in time or as legs, and the
acts along it. `New` works the way out for a `Body`, which is a maker's
word for where its joints are and what each gives. `Swim.At` is then
every joint's turn at any moment, and where the animal is.

The body follows its own track as a train does, each joint giving what
it can and passing the rest outward. The beat follows the speed, at a
Strouhal number of a quarter. The flukes have a joint of their own and
trail the tail. A leap falls as anything falls.

`Faults`, `Meets` and `Solids` say what an author cannot see: a bend past
the joints, a leap that does not fall, a beat unlike its speed, more
speed than any has, one animal through another or through a hull.

**Where it sits.** Imported by `manufacture` and the whales package. It
leans on `bioforms/way` for what any animal on a way needs, on
`manufactory/bioforms/skeleton` and on `maths`. It knows no species,
no skin and no water: how a body meets the sea is the water's business.

**Start reading at.** `spec.go` for what an author writes; `rig.go` for
`At`; `acts.go` for how an act bends the way.

**Notes.** What was published and what was chosen is said beside each
number. Units are metres and seconds; angles are degrees as written.
