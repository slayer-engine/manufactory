# manufacture/animals/vertebrates/mammals/whales

rg search terms: whale, orca, killer whale, dolphin, common dolphin, bottlenose, OrcaPose, orca clip, orca anatomy, orca skin, Palette, whales profiles, cetacean, swims

**What it is.** The whale maker. Its book, `profiles.yaml`, has the
`orca`, `common-dolphin` and `bottlenose-dolphin`. The orca has its own
skeleton, skin, black and white `Palette`, and swim poses and clips
(`OrcaPose`). A dolphin species is a `dolphin` block of sizes and marks,
in hundredths of its length, and its bones and skin are made from that.

A book beside a set may add rows with `of`: one animal of a species, with
its own `length`, `self` (fin, nicks, scars, how dark) and `swims`, which is
a `swimming.Spec`. An orca row with `swims` moves by that rig too; without
it, she is made as she always was.

**Where it sits.** Imported by `manufacture` (`whale_profiles.go`,
`whale_swimmer.go`). It leans on `manufactory/bioforms/skeleton`,
`manufactory/bioforms/swimming`, `mammals`, `manufactory/manufacture/geometry`,
`profilecheck`, `maths`, `mesh` and `scrith/scene/thing`. Not to be confused
with `pinnipeds`, the seals and walrus.

**Start reading at.** `profiles.go` for `Book`; `orca.go` and
`orca_anatomy.go` for the orca; `dolphin_form.go` for what a dolphin's row
says, `dolphin_shape.go` for its skin and `dolphin_marks.go` for its colours;
`swimmer.go` for both on the rig.

**Notes.** Test files carry a `orca_clean_05_` prefix; unclear what 05
counts. A dolphin's skin takes some seconds to cut the first time a species
is asked for, and is kept: every other animal of it is that skin, resized.
