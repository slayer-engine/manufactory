# cluster/joint

rg search terms: joint, needle, turn, slide, roll, drum, odometer,
ball, attitude, flap, split-flap, pose at a time

**What it is.** The joints a gauge moves by. `Turn`, `Slide`, `Roll`,
`Ball` and `Flap` each give a part's pose at a time from a signal, as
the joints of `scrith/scene/assembly` give one from a clock.

**Where it sits.** Meant for `manufacture`'s gadget pipeline. It leans
on `cluster/signal`, `cluster/scale` and scrith's `maths`. Not to be
confused with `scrith/scene/assembly`, whose joints turn for ever at a rate.

**Start reading at.** `joint.go`, the only source file.

**Notes.** The frame is a gauge's own: the face in the plane of x and
y, and z out of the face toward the reader.
