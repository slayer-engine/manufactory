# manufacture/geometry/cage

rg search terms: subdivision surface, Catmull Clark, control net, limit surface, fairing, bi-Laplacian, thin plate, least squares, Cholesky, probe

**What it is.** Smooth closed skins from nets of few points. `Net.Divide` cuts
a net finer by Catmull and Clark's rule and leaves every point on the surface
the rule tends to; the cutting is done once, and after that a skin is moved by
moving its net. `NewFair` finds where the net must stand for the finished skin
to pass through given places and bend as little as it can between them.
`Net.Probe` reads the skin over some points without making it.

**Where it sits.** Imported by `bioforms/visage`. It leans on `scrith/maths`
only, and knows nothing of heads.

**Start reading at.** `net.go`, then `fair.go`.

**Notes.** A net must be closed: every edge has two faces, or `Divide` says
which has not.
