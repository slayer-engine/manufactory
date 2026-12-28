package manufacture

// The names the folded kinds had, kept for tests only: records and test
// tables still say them.
const (
	alfaHeroLabel = "alfa-hero"
	anchoredLabel = "-at-anchor"
)

// posedName is a kind, its pose and its variant.
type posedName struct{ name, pose, variant string }

// foldedLabels is what each old name is now.
var foldedLabels = map[string]posedName{
	"b-1b":                      {"b-1", "", ""},
	"b-1r":                      {"b-1", "swept", "r"},
	"f-14-swept":                {"f-14", "swept", ""},
	alfaHeroLabel:               {alfaKind, "", alfaPainted},
	boatSampan + anchoredLabel:  {boatSampan, boatAtAnchor, ""},
	boatFishing + anchoredLabel: {boatFishing, boatAtAnchor, ""},
	boatFerry + anchoredLabel:   {boatFerry, boatAtAnchor, ""},
}
