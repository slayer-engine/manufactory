package walking

// What drifts, each by its own waves, so that no two of an animal's small
// movements go together.
const (
	driftAcross = iota
	driftHang
	driftLook
	driftNod
	driftEarRight
	driftEarLeft
	driftTail
	driftStart
	driftSteps // the last: its list is as long as a walk has steps
)
