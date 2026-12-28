# manufacture/weldment

rg search terms: weld, pipe frame, smooth union, surface nets, trellis, cage, joint

**What it is.** Straight pipes melted into one skin. A `Frame` holds pipes, each with a
radius and a number for its metal; `Melt` gives back a skin whose joints swell as welds
do, and says which metal each face came from.

**Where it sits.** `manufacture`'s trellis cage uses it. It leans on scrith's `maths`.

**Start reading at.** `weldment.go`: `Frame`, then `Melt`.

**Notes.** The union is exponential and the skin is found by surface nets, a block at a
time in parallel. Where two sheets of skin would share a corner, one is moved in by a
hair, because a mesh joins corners by their place.
