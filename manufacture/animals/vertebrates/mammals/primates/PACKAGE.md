# manufacture/animals/vertebrates/mammals/primates

rg search terms: human, adult torso, human body, adult proportions, AdultAnatomy, face, hair crown, auricle, vellus, skin regions, chest, breast form, areolar, AdultSkinDiffusion, human rig, pelvis

**What it is.** The human body maker: a continuous adult torso and
figure in metres (416 columns by 286 rows of surface). It builds the
skeleton and rig, head, face, eyes, ears, hands, limbs, chest and
pelvis, skin regions and finish, body and head hair, and the framing
features for a face camera. `AdultAnatomy` picks the anatomy.

**Where it sits.** Imported by `manufacture` (`adult_human_kinds.go`,
`adult_torso.go`, `good.go`), `session` and `vaults/human`. It leans on
six `bioforms` packages (framing, hair, ocular, pigment, relief,
skeleton), `scrith/materials/fibre`, `scrith/materials/tissue`, `manufactory/manufacture/geometry`,
`maths`, `mesh` and `scrith/scene/thing`. It does not use `mammals`.

**A head to be seen close.** `WithVisage` puts a head of `bioforms/visage` on
the body, and each thing its face does is a bone, `face-smile` and the like.
`human_visage_skin.go` joins it at the neck. `human_visage_chart.go` and
`human/visage-chart.yaml` lay the old paint chart over it. Such a person may
have a haircut: `human_cut.go` seats them for `bioforms/barber`.

**Freckles.** `WithFreckles` puts them in any adult's skin (`human_freckles.go`).
On a visage they are strewn on the skin itself and not on the chart, which is
stretched there; `human_visage_map.go` says where a place of the chart lies.

**Talking.** `SpokenKeys` makes a take of `bioforms/speech` into the keys of a
pose clip for somebody with a visage, over whatever the body does. The take's
`Breath` and `Stress` are for a chest and a neck to go by (`human_speech.go`).

**Start reading at.** `human.go` and `human_body.go` for the figure;
`human_rig.go` for bones; `human_skin.go` for the finish;
`human_proportions.go` for the numbers; `study.go` for the studio
studies the kind table calls.

**Notes.** About 8,400 lines with tests, in one flat package of 54
files, four of them tests. The `study*.go` files hold `Study`, one
authored study of the reference adult, `Frame`, a posed adult as things,
`ChestStudy`, the bare skin of an adult whose chest differs, and
`ReachClip`, the studio reach over time. It is the only importer of
`manufactory/bioforms/relief`.
