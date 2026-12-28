# bioforms/speech

rg search terms: speech, lip sync, visemes, mouth shapes, phonemes, IPA, talking,
singing, recording, timed words, jaw, tongue, breath, blink, stress, Table, Line,
Take, Speak, stem-performance

**What it is.** A mouth that follows a voice. The voice is always a real person's
recording that somebody brings, and no sound is made here. A `Line` is that
recording's words with their sounds timed; a `Table` is what one creature can do
with its mouth; `Speak` puts the two together, and the `Take` it gives says where
every control is at any moment.

**What goes in.** `ReadLine` reads what `slayer stem-performance` writes for one
performer: words, their sounds in the International Phonetic Alphabet, and how
loud the voice was. The same yaml may be written by hand, with no recording at
all, as `testdata/boats.yaml` is. Where the voice's height is known it goes in as
`pitch:`, in semitones over the middle of the voice.

**The least a creature must say.** Its jaw, and the table may end there:

    jaw: {control: beak, talks: 0.2, most: 0.5}

`control` is the creature's own word for what opens it, `talks` how far it goes
for the widest vowel of quiet talk and `most` how far it goes at all, both in
whatever that control is measured in. With no more than this it shuts for every
M, B and P and opens for its vowels.

**What more it may say.** All of these may be left out:

- `tongue: {reach: ..., lift: ..., share: 0.5}`, the controls that bring its tip
  forward and up, from 0 to 1, and how much of a sound's reach and lift it does.
- `shapes:`, one row for each shape in `sounds.yaml`, with how far each control
  of the lips goes for it. A row names only what it cares for. One named at 0 is
  held shut; one not named does as the sounds beside it do.
- `lives:`, what brows, cheeks and lids do: `stress` for the syllable that
  carries the sense, `loud`, `begins` for the first of a phrase, and `blink`.

**How mouths run together.** Each sound pulls the controls toward its place, less
the farther off it is, and the lips from farther than the jaw. So the lips of an
OO are round before its voice begins, and a fast vowel does not get all the way.
A sound that must be made lands whatever its neighbours do, and is held for a
picture of film at the least (`take.go`).

A vowel that is long, loud, high or leant on opens the jaw farther. A breath is
taken before a phrase where there is time for one, and in a silence the mouth is
quiet (`spans.go`, `lively.go`).

**For the rest of a body.** `Take.Breath` is how full the lungs are and
`Take.Stress` how much the syllable of the moment carries, both from 0 to 1, for
a chest, a neck and hands to go by.

**How to check one.** The suite `speech` in assess finds lips that never close
for a closing sound, a mouth that flutters, a control past its range, a face that
is dead while the voice goes on, and a mouth that is not quiet in a silence. It
takes keys from anywhere, and not only from here. The guide `speech` teaches it.

**Where it sits.** Below every creature, and it knows none. The human table is
`bioforms/visage/speech.yaml`, and `manufacture/mosasaur-speech.yaml` is one with
a jaw and a tongue and no lips.

**Start reading at.** `sounds.yaml`, then `table.go` and `take.go`.
