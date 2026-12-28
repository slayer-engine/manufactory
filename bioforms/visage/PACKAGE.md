# bioforms/visage

rg search terms: human head, face, visage, Person, Draw, Controls, Expression, Actions, FACS, action units, smile, jaw, eyelids, lips, ears, nostrils, teeth, tongue, Landmarks, anthropometry, Farkas, army survey

**What it is.** A human head that stands a close look: one closed skin, with
the inside of the mouth, the nostrils and the lids in it, that folds under
itself at the ears and the lips. Nobody in it is anybody.

A `Person` is numbers, each with a range and a usual value for women and for
men, most out of published surveys and the rest by eye; each says which.
`Draw` makes somebody up: the numbers that go together are drawn together,
and the two sides stand a little apart.

An `Expression` is what the face does, by the units of the Facial Action
Coding System. The skin slides over the bone, and the flesh keeps its volume.

**How to use it.** `New(person)` is the head at rest; `head.Express(face)` the
same head doing something, with the same points in the same order. `Skin(Fine)`
is its surface, `Mouth()` its teeth, gums and tongue, `Eyes()` where the
eyeballs belong, and `Landmarks()` the places a photograph shows, by name.

`Controls()` and `Actions()` list every number and every action with what it
says in plain words, its unit and its range, so that no program need keep a
list of its own. The guides `head` and `face` in assess read them out.

A head talks by `Speech()`, the human table for package `bioforms/speech`: what
the face does for each shape of speech is in `speech.yaml`. `Saying(take, t)` is
its expression at a moment. The tongue goes where a sound is made, against the
teeth or behind them, however far the jaw is down (`tongue.go`).

**What it is made of.** A net of some two thousand points, joined once
(`net.go`) and stood by a sculptor's marks (`grid.yaml`, `nose.yaml`,
`mouth.yaml`, `ear.yaml`, `eye.yaml`). `handles.yaml` names the places a face
is moved by; `controls.yaml` and `actions.yaml` say how far each goes. What is
between follows by package `cage`.

The lids and the ears are worked out, not moved: a lid rides on the eye. A
number may also turn a part about a place, as the end of a nose about its foot
(`turns.go`).

A forehead creases by itself where what the face does has gathered its skin
(`creases.go`), and a cheek folds beside the mouth as a smile draws the corner
under it (`folds.go`, and `folds:` in `actions.yaml`). The net knows nothing of
either: a `patch` of the divided skin is raised and sunk (`patch.go`).

**Space.** Millimetres, X to the head's own left, Y up, Z ahead, and nought
midway between the middles of the two eyes.

**Where it sits.** Used by the primates package, which puts it on a body with
`HumanSpec.WithVisage` and lays the old paint chart over it, so that hair,
beard, brows and weather go on as before. It has no colour of its own. Not to
be confused with `bioforms/ocular`, which paints an eye.

**Start reading at.** `person.go`, then `express.go`.
