package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// spacecraftLooks uses authored display colours, not optical constants.
// Webb's mirrors and sunshield are then made over from its surfaces file,
// which names real metals; see webbSurfaces.
func spacecraftLooks(design string) looks {
	mirror := maths.Grey(spacecraftValue("white"))
	if design == "webb" {
		mirror = maths.RGB(spacecraftValue("gold-red"),
			spacecraftValue("gold-green"),
			spacecraftValue("gold-blue"))
	}
	white := maths.Grey(spacecraftValue("white"))
	if design == "prima" {
		white = maths.Grey(primaValue("body-look"))
	}
	solar := maths.RGB(spacecraftValue("solar-red"),
		spacecraftValue("solar-green"), spacecraftValue("solar-blue"))
	structure := maths.Grey(spacecraftValue("structure"))
	foil := maths.Grey(spacecraftValue("foil"))
	if design == "prima" {
		mirror = maths.Grey(primaValue("mirror-look"))
		structure = maths.Grey(primaValue("structure-look"))
		foil = maths.Grey(primaValue("shield-look"))
	}
	bodyLook := thing.Polished("telescope housing",
		white, spacecraftValue("gloss"), spacecraftValue("index"))
	foilLook := thing.Polished("thermal shield", foil,
		spacecraftValue("gloss"), spacecraftValue("index"))
	if design == "prima" {
		// PRIMA's dark, layered sunshade is a matte concept surface. A bright
		// specular foil response erased its folds under the authored sun.
		bodyLook = thing.Diffuse("telescope housing", white)
		foilLook = thing.Diffuse("thermal shield", foil)
	}
	return looks{
		body: bodyLook,
		leaf: thing.Diffuse("solar array",
			solar),
		spaceMirror: thing.Polished("primary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceSecondary: thing.Polished("secondary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceStructure: thing.Diffuse("spacecraft structure",
			structure),
		spaceFoil: foilLook,
	}
}
