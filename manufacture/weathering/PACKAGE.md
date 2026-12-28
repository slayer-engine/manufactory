# manufacture/weathering

rg search terms: rust, verdigris, patina, rivet, plate, strake, salt, barnacle ring, plank, deck, caulking, carbon, twill

**What it is.** Paint for what is old. `Metal` rusts from its seams and runs downward,
or goes green if it is `Copper`; `Planks` is a timber deck with tar between its boards;
`Shell` is a barnacle's, clean to dirty. `Carbon` is not old: it is woven cloth under
resin, which a part asks for with `finish: carbon`.

**Where it sits.** A vehicle part asks for it under `worn:`, read by `manufacture`.
`assess` guides it (`GuideWorn`). It leans on scrith's `maths` and `maths/noise`.

**Start reading at.** `weathering.go`, then `planks.go`.

**Notes.** Each paint is arithmetic on a place in the vehicle's own space, so a pattern
carries on from one part to the next. Marks narrower than a pixel fade to their mean.
The colours are picked by eye.
