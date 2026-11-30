# manufacture/plants/conifers

rg search terms: conifer, spruce, norway spruce, coast redwood, giant sequoia, needles, shoot, PlanShoot, NeedleSkin, Architecture, Branchlets, Tree, conifer-profiles.yaml, SpruceStyle

**What it is.** The recursive shoots used by conifer foliage. The
embedded `conifer-profiles.yaml` has four rows: `spruce`, `norway`,
`coast-redwood` and `giant-sequoia`. `PlanShoot` plans a shoot of
a given style and length; `NeedleSkin` builds a needle's triangles;
`Architecture` and `Tree` describe the whole tree's habit.

**Where it sits.** Imported by `manufacture` and by
`manufacture/testdata`. It leans on `manufacture/branching`,
`geometry`, `profilecheck`, `maths` and `research`. Not to be confused
with `conifer.go` and `conifer_proper.go` in `manufacture`, which hold
older cone-built conifers (`Conifer`, `ConiferProper`).

**Start reading at.** `shoot.go` for `PlanShoot`; `architecture.go`;
`profiles.go` for `Read`.

**Notes.** Two conifer paths exist: this one, and the older cone-based
functions in the parent package. Unclear which kinds still use each.
