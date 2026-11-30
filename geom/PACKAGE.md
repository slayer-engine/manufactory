# geom

rg search terms: Vec3, Box, Triangle, BoundsOfTriangles, EmptyBox,
triangle bounds, old triangle code, conifer

**What it is.** A few plain types: `Vec3`, `Box` and `Triangle`, with
`BoundsOfTriangles` and `EmptyBox`. PACKAGES.md says they are retained
for older triangle-generation code, including the original conifers and
GPU adapters.

**Where it sits.** Imported by non-test code only in `manufacture`
(`conifer.go`, `conifer_proper.go`, `cylinder.go`); `gpu` imports it in
tests only. It imports no slayer package. Not to be confused with
`maths`, which holds the vectors the rest of slayer uses, and `mesh`.

**Start reading at.** `geom.go`, the one source file.

**Notes.** It has no package doc comment. It carries its own vector and
box beside the ones in `maths`. Measured with `rg`: the only importing
non-test directory is `manufacture`.
