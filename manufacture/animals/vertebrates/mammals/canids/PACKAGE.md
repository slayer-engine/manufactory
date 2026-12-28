# manufacture/animals/vertebrates/mammals/canids

rg search terms: canid, dog, miniature pinscher, breed, muzzle, pinna, ear,
eyelid, claw, whisker, tan points, sitting, stepping, watching, asleep, curled,
dozing, profiles.yaml, Specimen, Far, finest, sparkle

**What it is.** Dogs, with a real coat. A dog is one row of `profiles.yaml`:
its height, how stout it is, its colours and marks, and the breed whose body it
has. A breed is bones, the muscle laid on them, the head's parts, the fur and
how it lies, and the poses. The Go knows what a dog is and names no breed.

**How it is made.** The skeleton is posed and set down on the ground, the
muscles melt into one skin (`bioforms/muscle`), and the eyes, ears, nose and
claws go on. Then the coat grows (`bioforms/pelage`), painted by the place each
hair has at rest, so the marks go with the skin in any pose.

**To make another dog.** The same breed: a row with its own height, colours and
patches, and `breed: *name`. A new breed: measure a side view and a front view
as shares of the height at the withers, write the bones, then the flesh, and
look at the skin before the coat. The `canid` and `fur` guides in `assess` say
what goes wrong.

**Asleep.** `curled` is one round thing on his right side, the head riding on
the ring with both ears up; `curled-left` is the same on the other side, for two
dogs on one bed, and is not written out but named under `mirrored`. `dozing` is
looser, with the chin on the forepaws.

A pose named under `asleep` has its eyes
shut and is `sunk` by a share of the dog's height: its underside is cut flat at
nought, so set it down at the height of the bed's top, and let nothing be drawn
under it. The spine bends at `loin` and `rump`.

**Going somewhere.** A row with `of` is one dog of a breed, in this book or in
one beside a set, and `walks` says where it goes and what it does. The rig is
`bioforms/walking`; how a pinscher steps, sits and shakes is `moves` in its breed.

`Living` is one skin, one set of hairs and the stiff parts, made once; `Walker` is
that dog on her way. A dog that walks has no pose. Her eyes shut in five steps, made once like the
rest of her: now and then, when asked to `blink`, and all through a shake.

**A collar.** `collar` in a dog's row, awake: `collar.go` lays the strap on the
posed neck, a coat's depth off the skin, at every frame. The nameplate has nothing
on it, and whose dog it is is nobody's business here.

**Folds.** Bones and muscle alone, turned as far as a curl needs, are joints in a
heap. A sleeping pose may lay `folds`, soft hide that is there in that pose only:
the curl has eight round its rim, one in the middle and one behind the skull.
They cover the folded legs and close the neck. Judge a sleeping pose first as a
flat black shape, from the door and from above, and only then by its coat.

**What it weighs.** Four million triangles close to, nearly all hair.
`Specimen.Far` is under nine hundred thousand.

**Fur that does not sparkle.** `finest` in a dog's row is how thin a hair is ever
drawn: `[[0, 0.0025]]`, a time and a width in metres, or a row for each moment
the camera is nearer or further. Make it about a pixel's width where the dog is.
Which hairs she has is settled once, by the least of the widths; after that only
how wide they are changes, so her triangles are the same all through.
`Far` is one fixed step and knows nothing of the picture; the two go together.

**Where it sits.** Imported by `manufacture` (`canid_profiles.go`).

**Start reading at.** `profiles.yaml`, then `build.go`; `ear.go` and `eye.go`
are the parts a skin of melted muscle cannot give.

**Notes.** Lengths are shares of the height at the withers. A tail or a shin is
many lengths, each as thick where it begins as the last where it ended, with
hardly any melt; two that melt deeply swell at the join. The forechest hangs
from the neck, not the trunk, or it rises like a ball when the dog sits.
