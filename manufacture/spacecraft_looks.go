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
		white = maths.RGB(primaValue("hull-red"), primaValue("hull-green"),
			primaValue("hull-blue"))
	}
	solar := maths.RGB(spacecraftValue("solar-red"),
		spacecraftValue("solar-green"), spacecraftValue("solar-blue"))
	structure := maths.Grey(spacecraftValue("structure"))
	foil := maths.Grey(spacecraftValue("foil"))
	panelColour := structure
	goldColour := maths.Grey(spacecraftValue("white"))
	if design == "prima" {
		mirror = maths.RGB(primaValue("mirror-red"), primaValue("mirror-green"),
			primaValue("mirror-blue"))
		structure = maths.RGB(primaValue("truss-red"), primaValue("truss-green"),
			primaValue("truss-blue"))
		foil = maths.RGB(primaValue("canopy-red"), primaValue("canopy-green"),
			primaValue("canopy-blue"))
		panelColour = maths.RGB(primaValue("panel-red"),
			primaValue("panel-green"), primaValue("panel-blue"))
		goldColour = maths.RGB(primaValue("gold-red"),
			primaValue("gold-green"), primaValue("gold-blue"))
	}
	bodyLook := thing.Polished("telescope housing",
		white, spacecraftValue("gloss"), spacecraftValue("index"))
	foilLook := thing.Polished("thermal shield", foil,
		spacecraftValue("gloss"), spacecraftValue("index"))
	if design == "prima" {
		bodyLook = thing.Diffuse("telescope housing", white)
		foilLook = thing.Diffuse("thermal shield", foil)
	}
	panelLook := thing.Diffuse("radiator panel", panelColour)
	goldLook := thing.Diffuse("gold instrument hardware", goldColour)
	trussLook := thing.Diffuse("spacecraft structure", structure)
	if design == "prima" {
		panelLook = thing.Polished("silver radiator panel", panelColour,
			0.38, 2.4)
		goldLook = thing.Polished("gold instrument hardware", goldColour,
			0.52, 2.2)
		trussLook = thing.Polished("silver telescope truss", structure,
			0.33, 2.1)
	}
	return looks{
		body: bodyLook,
		leaf: thing.Diffuse("solar array",
			solar),
		spaceMirror: thing.Polished("primary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceSecondary: thing.Polished("secondary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceStructure: trussLook,
		spaceFoil:      foilLook,
		spacePanel:     panelLook,
		spaceGold:      goldLook,
	}
}
