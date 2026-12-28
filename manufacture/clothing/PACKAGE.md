# clothing

What a posed adult wears, fitted outside the skin of the pose.

`Peacoat.Dress` takes a `*primates.HumanPose` and gives back the things worn:
a double-breasted melton coat (body, two sleeves, lapped front, lapels,
collar, pocket welts, back seam and vent), eight brass anchor buttons and
their thread, a scarf, and the front of a dark jersey under it. Every piece
is a closed mesh with thickness at its edges. `DefaultPeacoat` is an old sea
coat.

The kind `adult-human-male-peacoat` in `manufacture` is the male study in it.

Before trusting a new pose or new numbers, ask `assess.CoatSuite` about
`assess.CoatSubject(things, coat)`: it names skin through the cloth, cloth too
tight or too loose, buttons off the cloth and values no real coat has, each
with what to change. `assess.GuideTo(assess.GuideCoat)` lists the keys and
presets.

The pattern is cut to the adult male standing with his arms down. It is not
skinned to the skeleton: a pose with a raised arm wants a new sleeve run.

## On nobody

`Bra.Dropped` is a bra where it was dropped, folded on itself with the clasp
undone. Set `Table` to the radius of a round table and what passes the edge
hangs down; nought is a floor. The kinds are `bra` and `bra-on-side-table`,
whose origin is the middle of the table's top. The place of every piece is
given flat, as x, height and z, and `dropped` turns it over the edge.
