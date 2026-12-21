package registry

import "github.com/slayer-engine/manufactory/manufacture"

// WhaleControls describes a whale constructor's choices. The boolean is
// false for other entries. Further adjustable profile controls are unknown.
func (entry *Entry) WhaleControls() (manufacture.WhaleControlSet, bool) {
	if entry == nil || !entry.whale {
		return manufacture.WhaleControlSet{}, false
	}
	return manufacture.WhaleControls(), true
}
