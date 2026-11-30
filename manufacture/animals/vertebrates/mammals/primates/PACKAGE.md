# manufacture/animals/vertebrates/mammals/primates

rg search terms: human, adult torso, human body, adult proportions, AdultAnatomy, face, hair crown, auricle, vellus, skin regions, chest, breast form, areolar, AdultSkinDiffusion, human rig, pelvis

**What it is.** The human body maker: a continuous adult torso and
figure in metres (416 columns by 286 rows of surface). It builds the
skeleton and rig, head, face, eyes, ears, hands, limbs, chest and
pelvis, skin regions and finish, body and head hair, and the framing
features for a face camera. `AdultAnatomy` picks the anatomy.

**Where it sits.** Imported by `manufacture` (`adult_*` files),
`session`, `studies/torso` and `vaults/human`. It leans on six
`bioforms` packages (framing, hair, ocular, pigment, relief,
skeleton), `manufacture/geometry`, `maths`, `mesh` and `scene/thing`.
It does not use `mammals`.

**Start reading at.** `human.go` and `human_body.go` for the figure;
`human_rig.go` for bones; `human_skin.go` for the finish;
`human_proportions.go` for the numbers.

**Notes.** About 7,400 lines with tests, in one flat package of 45
files. It is the only importer of `bioforms/relief`.
