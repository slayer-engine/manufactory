package manufacture

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A file may name one mount as its root. The vehicle is then put together
// upright, in the root's own space, and leant whole when it is done: what is
// mirrored, traced, cut or worn is so before it leans, and not after.

// checkRoot refuses a root there is not, and one that is itself hung on
// something or on both sides.
func (rig vehicleRig) checkRoot() error {
	if rig.root == "" {
		return nil
	}
	mount, known := rig.mounts[rig.root]
	switch {
	case !known:
		return fmt.Errorf("the root is %q, and there is no such mount",
			rig.root)
	case mount.On != "":
		return fmt.Errorf("the root %q hangs on %q: all else hangs on the "+
			"root, so take out its on", rig.root, mount.On)
	case mount.Mirror:
		return fmt.Errorf("the root %q is mirrored, and there is only one "+
			"vehicle: mirror the mounts on it instead", rig.root)
	}
	return nil
}

// rootSwing is where the root is through time, or nil where there is none.
func (rig vehicleRig) rootSwing() *vehicleSwing {
	if rig.root == "" {
		return nil
	}
	// home is left as it is, so that this is where the root is, and not how
	// far it has gone
	return &vehicleSwing{name: rig.root, home: maths.Local(),
		links: []swingLink{rig.link(rig.root, false)}}
}

// leant is the upright vehicle where its root has it. Where a clip moves the
// root everything follows it, and otherwise it is only placed.
func (row vehicleProfile) leant(made good) (good, error) {
	if row.root.still() {
		return made.placed(row.root.frame(0))
	}
	pieces, err := made.things(maths.Local())
	if err != nil {
		return good{}, err
	}
	for i := range pieces {
		pieces[i].Motion = thing.WithinMotion(pieces[i].Motion, row.root)
	}
	volumes := made.LocalVolumes()
	for i := range volumes {
		volumes[i].Motion = thing.WithinMotion(volumes[i].Motion, row.root)
	}
	lights := made.Descriptions()
	for i := range lights {
		lights[i] = lights[i].carried(row.root)
	}
	box := row.root.swept(row.upright())
	return good{native: pieces, volumes: volumes, lights: lights,
		dressed: made.dressed, extent: &box}, nil
}
