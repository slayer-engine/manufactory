package harborseal

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestFirstClosedThroughoutStroke(t *testing.T) {
	for i := 0; i <= 32; i++ {
		skin, err := First(math.Pi / 2 * math.Sin(2*math.Pi*float64(i)/32))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("pose %d: open skin", i)
		}
	}
}
func TestFirstRejectsBadYaw(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Pi} {
		if _, err := First(v); err == nil {
			t.Fatalf("accepted %v", v)
		}
	}
}

func TestFirstSignedVolumeReports(t *testing.T) {
	signed := func(yaw float64) float64 {
		skin, err := First(yaw)
		if err != nil {
			t.Fatal(err)
		}
		v := 0.
		for i := 0; i < skin.FaceCount(); i++ {
			a, b, c := skin.Corners(i)
			v += a.Dot(b.Cross(c)) / 6
		}
		return v
	}
	a, b := signed(0), signed(math.Pi/2)
	if a <= 0 || b <= 0 {
		t.Fatalf("nonpositive volume rest=%g bend=%g", a, b)
	}
	t.Logf("signed volume rest %.6f m³; 90-degree turn %.6f m³; ratio %.4f", a, b, b/a)
}

func TestSecondClosedThroughoutStroke(t *testing.T) {
	for i := 0; i <= 32; i++ {
		skin, err := Second(math.Pi / 2 * math.Sin(2*math.Pi*float64(i)/32))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("pose %d open", i)
		}
	}
}

func TestSecondDeformationMetrics(t *testing.T) {
	a, err := Second(0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Second(math.Pi / 2)
	if err != nil {
		t.Fatal(err)
	}
	pa, pb := a.Points(), b.Points()
	faces := a.Faces()
	if len(pa) != len(pb) {
		t.Fatal("topology changed")
	}
	vol := func(points []maths.Vec) float64 {
		v := 0.
		for _, f := range faces {
			v += points[f[0]].Dot(points[f[1]].Cross(points[f[2]])) / 6
		}
		return v
	}
	lo, hi := math.Inf(1), 0.
	for _, f := range faces {
		for i := 0; i < 3; i++ {
			x, y := f[i], f[(i+1)%3]
			ratio := pb[x].Sub(pb[y]).Len() / pa[x].Sub(pa[y]).Len()
			lo = math.Min(lo, ratio)
			hi = math.Max(hi, ratio)
		}
	}
	t.Logf("volume rest %.6f bent %.6f ratio %.5f; edge length ratio range %.3f–%.3f", vol(pa), vol(pb), vol(pb)/vol(pa), lo, hi)
	if vol(pa) <= 0 || vol(pb) <= 0 {
		t.Fatal("invalid signed volume")
	}
}

func TestThirdClosedThroughoutStroke(t *testing.T) {
	for i := 0; i <= 32; i++ {
		skin, err := Third(math.Pi / 2 * math.Sin(2*math.Pi*float64(i)/32))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("pose %d open", i)
		}
	}
}

func TestThirdLandmarkAndDeformationMetrics(t *testing.T) {
	rest, err := Third(0)
	if err != nil {
		t.Fatal(err)
	}
	bent, err := Third(math.Pi / 2)
	if err != nil {
		t.Fatal(err)
	}
	a, b := rest.Points(), bent.Points()
	faces := rest.Faces()
	point := a[1+(85-1)*48+6]
	want := b[1+(85-1)*48+6]
	if got := ThirdLandmark(point, math.Pi/2); !got.Near(want, 1e-10) {
		t.Fatalf("attachment %v != %v", got, want)
	}
	vol := func(p []maths.Vec) float64 {
		v := 0.
		for _, f := range faces {
			v += p[f[0]].Dot(p[f[1]].Cross(p[f[2]])) / 6
		}
		return v
	}
	lo, hi := math.Inf(1), 0.
	for _, f := range faces {
		for i := 0; i < 3; i++ {
			x, y := f[i], f[(i+1)%3]
			ratio := b[x].Sub(b[y]).Len() / a[x].Sub(a[y]).Len()
			lo = math.Min(lo, ratio)
			hi = math.Max(hi, ratio)
		}
	}
	t.Logf("volume rest %.6f bent %.6f ratio %.5f; edge ratio range %.3f–%.3f", vol(a), vol(b), vol(b)/vol(a), lo, hi)
}

func TestFourthClosedThroughoutStroke(t *testing.T) {
	for i := 0; i <= 16; i++ {
		skin, err := Fourth(math.Pi / 2 * math.Sin(2*math.Pi*float64(i)/16))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("pose %d open", i)
		}
	}
}

func TestEyeLensClosed(t *testing.T) {
	eye, err := EyeLens()
	if err != nil {
		t.Fatal(err)
	}
	if !eye.Closed() {
		t.Fatal("eye lens is open")
	}
}

func TestFourthDeformationMetrics(t *testing.T) {
	rest, err := Fourth(0)
	if err != nil {
		t.Fatal(err)
	}
	bent, err := Fourth(math.Pi / 2)
	if err != nil {
		t.Fatal(err)
	}
	a, b := rest.Points(), bent.Points()
	faces := rest.Faces()
	sample := len(a) / 2
	if got := FourthLandmark(a[sample], math.Pi/2); !got.Near(b[sample], 1e-10) {
		t.Fatalf("landmark %v != %v", got, b[sample])
	}
	vol := func(p []maths.Vec) float64 {
		v := 0.
		for _, f := range faces {
			v += p[f[0]].Dot(p[f[1]].Cross(p[f[2]])) / 6
		}
		return v
	}
	lo, hi := math.Inf(1), 0.
	for _, f := range faces {
		for i := 0; i < 3; i++ {
			x, y := f[i], f[(i+1)%3]
			ratio := b[x].Sub(b[y]).Len() / a[x].Sub(a[y]).Len()
			lo = math.Min(lo, ratio)
			hi = math.Max(hi, ratio)
		}
	}
	t.Logf("%d points %d faces; volume rest %.6f bent %.6f ratio %.5f; edge ratio range %.3f–%.3f", len(a), len(faces), vol(a), vol(b), vol(b)/vol(a), lo, hi)
}

func TestFifthClosedAndHeadAttached(t *testing.T) {
	for i := 0; i <= 16; i++ {
		phase := 2 * math.Pi * float64(i) / 16
		yaw := math.Pi / 2 * math.Sin(phase)
		feather := .25 * math.Cos(phase)
		skin, err := Fifth(yaw, feather)
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("pose %d open", i)
		}
	}
	rest, err := Fifth(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	posed, err := Fifth(.8, .2)
	if err != nil {
		t.Fatal(err)
	}
	a, b := rest.Points(), posed.Points()
	idx := len(a) / 2
	if !FifthLandmark(a[idx], .8, .2).Near(b[idx], 1e-10) {
		t.Fatal("landmark detached")
	}
}

func TestFifthDeformationMetrics(t *testing.T) {
	rest, err := Fifth(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	bent, err := Fifth(math.Pi/2, 0)
	if err != nil {
		t.Fatal(err)
	}
	a, b := rest.Points(), bent.Points()
	faces := rest.Faces()
	vol := func(p []maths.Vec) float64 {
		v := 0.
		for _, f := range faces {
			v += p[f[0]].Dot(p[f[1]].Cross(p[f[2]])) / 6
		}
		return v
	}
	lo, hi := math.Inf(1), 0.
	for _, f := range faces {
		for i := 0; i < 3; i++ {
			x, y := f[i], f[(i+1)%3]
			ratio := b[x].Sub(b[y]).Len() / a[x].Sub(a[y]).Len()
			lo = math.Min(lo, ratio)
			hi = math.Max(hi, ratio)
		}
	}
	t.Logf("%d points %d faces; volume rest %.6f bent %.6f ratio %.5f; edge ratio range %.3f–%.3f", len(a), len(faces), vol(a), vol(b), vol(b)/vol(a), lo, hi)
	for _, side := range []float64{-1, 1} {
		p, n := FifthEye(side)
		if math.IsNaN(n.X) || math.Abs(n.Len()-1) > 1e-9 || math.Abs(fifthField(p)) > .01 {
			t.Fatalf("invalid eye %v %v", p, n)
		}
	}
}

func TestFifthFeatherIsContinuousAcrossMidline(t *testing.T) {
	a := FifthLandmark(maths.V(-.8, .04, -1e-8), 0, .3)
	b := FifthLandmark(maths.V(-.8, .04, 1e-8), 0, .3)
	if a.Sub(b).Len() > 1e-6 {
		t.Fatalf("feather jumps across midline: %v, %v", a, b)
	}
}
