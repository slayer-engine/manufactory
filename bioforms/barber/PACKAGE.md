# bioforms/barber

rg search terms: haircut, hair style, hairstyle, curls, curly, ringlets, spring, bob, chelsea, shag, wolf cut, pixie, crew cut, blow-out, tousled, sleek, fringe, bangs, parting, layers, nape, balayage, ombre, highlights, streaks, roots, hair dye, colourway, Wear, helmet hair, wig line

**What it is.** The barber: it takes a head and a few words, and gives back
the layers of hair to grow on it. `Wear{Cut: "wolf", Worn: "tousled", Colour:
"copper"}` is a whole answer, and each word is changed by itself. In a book of
people the same words go under `hair:`.

**The words are data.** `cuts.yaml` has a row for each cut: how long each
section of the head is left, the line the ends are cut to, the fringe, and how
blunt, lifted and full it is. `worn.yaml` has the ways of wearing any of them,
the textures and the partings. `colours.yaml` has tones and colourways. A new
cut or colourway is a new row and no Go, and a row that makes no sense is
refused by its name.

**How a hair is made.** Its root says its section, and the section its length
(`head.go`). It leaves the scalp as it is combed, gives in to its weight, and
lies on a block: the skull, the shoulders and a smooth cup over each ear
(`hang.go`, `block.go`). It is cut where it hangs. Then it goes to its lock,
waves, and turns at the end (`lock.go`). `dye.go` gives it its colours.

**How a curl is made.** Hair that grows in curls goes otherwise: its lock is a
spring that stands off the head, and the hairs wind round that together
(`spring.go`). `together.go` tells curls from a cap of noise.

**For who cannot see it.** `Read` cuts a head and measures it: lengths by
section, where the ends hang, how well the scalp is covered, how soft the front
edge is, and, in `front.go`, what a close look at the face finds: the parting,
the temples, and crop between long pieces. `Faults` names what is wrong, from
helmet to over the face. The guide `hair` in assess teaches both.

**Space.** The books are in millimetres and degrees, and all else in metres, X
to the head's own left, Y up and Z ahead.

**What it does not do.** Hair hangs for an upright head and is carried by it as
it turns; it does not swing. It does not feel hats and collars. The tightest
coils, braids, buns and hair tucked behind an ear are not made.

**Where it sits.** Used by the primates package, which finds the hairline and
the ears for it. It leans on `bioforms/hair`, which grows the strands and knows
nothing of haircuts. Not to be confused with `bioforms/pelage`, an animal's coat.

**Start reading at.** `wear.go`, then `hang.go`.
