package assess

// How a solid known by its distance is walked up to.
const (
	marchShare = .7   // of the distance told, for one that tells too much
	marchLeast = 1e-3 // metres, the least step
	marchNear  = 2e-4 // metres, near enough to be on the skin
)
