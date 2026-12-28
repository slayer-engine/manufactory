// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

const hungShip = "architeuthis"

const (
	hangLook   = .55 // from how far off a picture is looked at for what is before it
	hangStands = .030
	hangGap    = .045
)

type hangHitter interface {
	Hit(maths.Ray, float64, float64) (float64, bool)
}

// bareRoom is a room of the ship as it is built, without its pictures.
func bareRoom(t *testing.T, room string) []thing.Thing {
	t.Helper()
	name := hungShip + "-" + room
	raw, err := vehicleProfiles.ReadFile(VehicleFile(name))
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "pictures:") {
			kept = append(kept, line)
		}
	}
	spec, err := readVehicleSpec(name, []byte(strings.Join(kept, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	row, err := spec.compile()
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.madeAt(Sow(7), "quick")
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return things
}

// near keeps what could stand in a picture's way: a room is thousands of things.
func near(things []thing.Thing, at maths.Subspace, x, low, high float64) []thing.Thing {
	way := transformed(maths.NewBox(maths.V(-x, low, -2), maths.V(x, high, hangLook)), at)
	var kept []thing.Thing
	for _, one := range things {
		if solid, is := one.Shape.(*mesh.Mesh); is {
			b := transformed(solid.Bounds(), one.At(0))
			if b.Min.X > way.Max.X || b.Max.X < way.Min.X || b.Min.Y > way.Max.Y ||
				b.Max.Y < way.Min.Y || b.Min.Z > way.Max.Z || b.Max.Z < way.Min.Z {
				continue
			}
		}
		kept = append(kept, one)
	}
	return kept
}

// before is the most that anything stands off the wall in front of a picture
// and its light, and the furthest the wall falls away behind it.
func before(things []thing.Thing, at maths.Subspace, x, low, high float64) (stands, falls float64) {
	things = near(things, at, x, low, high)
	stands, falls = -9, -9
	for i := 0; i <= 14; i++ {
		for j := 0; j <= 14; j++ {
			from := at.Out(maths.V(-x+2*x*float64(i)/14, low+(high-low)*float64(j)/14, hangLook))
			ray := maths.Ray{At: from, Dir: at.Out(maths.V(0, 0, -1)).Sub(at.Out(maths.V(0, 0, 0)))}
			first := 2.0
			for k := range things {
				if hitter, can := things[k].Shape.(hangHitter); can {
					if d, hit := hitter.Hit(things[k].At(0).RayIn(ray), 0, first); hit {
						first = min(first, d)
					}
				}
			}
			stands, falls = max(stands, hangLook-first), max(falls, first-hangLook)
		}
	}
	return stands, falls
}

// hungBox is half a picture's width with its frame and ears, and how far it
// reaches under and over its middle.
func hungBox(t *testing.T, one hanging) (x, low, high float64) {
	t.Helper()
	_, tall, err := readCanvas(one.Picture)
	if err != nil {
		t.Fatal(err)
	}
	face := hungFrames[one.Frame].face - hungOver
	x, high = one.Wide/2+face+.024, one.Wide*tall/2+face
	low = -high
	if one.Light != "none" {
		high += hoodOver + hoodRadius
	}
	return x, low, high
}

// TestNoPictureCoversAnything
//
//	tests: readHangings, hangingWall.mount
//	behaviour: every picture lies on its wall, with nothing of the room in front
//	of it or its light, no other picture on it, and a wall behind all of it
//	ft:id=manufacture.vehicle_hangings.no_picture_covers_anything
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoPictureCoversAnything(t *testing.T) {
	t.Parallel()
	list, err := readHangings(hungShip, nil)
	if err != nil {
		t.Fatal(err)
	}
	rooms := map[string][]hanging{}
	for _, one := range list.Pictures {
		rooms[one.Room] = append(rooms[one.Room], one)
	}
	for room, hung := range rooms {
		t.Run(room, func(t *testing.T) {
			up := 0
			for _, item := range roomProfile(t, hungShip+"-"+room).parts {
				if item.spec.Shape == "canvas" && strings.HasPrefix(item.spec.Name, "hung/") {
					up++
				}
			}
			if up != len(hung) {
				t.Errorf("%d pictures are up of %d", up, len(hung))
			}
			things := bareRoom(t, room)
			for i, one := range hung {
				mount, err := list.Walls[room][one.Wall].mount(one.At)
				if err != nil {
					t.Fatal(err)
				}
				x, low, high := hungBox(t, one)
				stands, falls := before(things, mount.vehicleSocket.frame(1), x, low, high)
				t.Logf("%s: %.2f wide, %.2f to %.2f high; the room stands %.3f off its wall and falls %.3f away",
					one.Picture, 2*x, one.At[1]+low, one.At[1]+high, stands, falls)
				if stands > hangStands {
					t.Errorf("%s: something stands %.0f mm off the wall there", one.Picture, stands*1000)
				}
				if falls > hangGap {
					t.Errorf("%s: the wall is %.0f mm behind it in places", one.Picture, falls*1000)
				}
				for _, two := range hung[:i] {
					ox, olow, ohigh := hungBox(t, two)
					if two.Wall == one.Wall && math.Abs(two.At[0]-one.At[0]) < x+ox &&
						one.At[1]+low < two.At[1]+ohigh && two.At[1]+olow < one.At[1]+high {
						t.Errorf("%s hangs over %s", one.Picture, two.Picture)
					}
				}
			}
		})
	}
}

// TestAPictureOverAPortIsSeen
//
//	tests: before
//	behaviour: a picture hung over the passage's shut-off valves is found to have
//	them in front of it
//	anti-test of: TestNoPictureCoversAnything
//	ft:id=manufacture.vehicle_hangings.a_picture_over_valves_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPictureOverValvesIsSeen(t *testing.T) {
	list, err := readHangings(hungShip, nil)
	if err != nil {
		t.Fatal(err)
	}
	mount, err := list.Walls["passage"]["starboard"].mount([2]float64{.38, 1.6})
	if err != nil {
		t.Fatal(err)
	}
	stands, _ := before(bareRoom(t, "passage"), mount.vehicleSocket.frame(1), .3, -.2, .3)
	if stands <= hangStands {
		t.Errorf("the valves stand %.3f m off the wall, and are not seen", stands)
	}
}

// TestAPackedCanvasLosesNoPaint
//
//	tests: unpacked, parseCanvas
//	behaviour: a canvas packed with gzip has every stroke of the plain one, and
//	one cut short is refused and not hung half painted
//	ft:id=manufacture.vehicle_hangings.a_packed_canvas_loses_no_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPackedCanvasLosesNoPaint(t *testing.T) {
	plain := "size 500.00\n" + strings.Repeat("0.2 0.3 0.4 80 100 100 900 400\n0.9 0.1 0 12 5 5 7.5 9\n", 500)
	var packed bytes.Buffer
	to := gzip.NewWriter(&packed)
	if _, err := to.Write([]byte(plain)); err != nil {
		t.Fatal(err)
	}
	if err := to.Close(); err != nil {
		t.Fatal(err)
	}
	want, tall, err := parseCanvas("plain", []byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	got, high, err := parseCanvas("packed", packed.Bytes())
	if err != nil || high != tall || !reflect.DeepEqual(got, want) {
		t.Errorf("%d strokes packed and %d plain: %v", len(got), len(want), err)
	}
	if _, _, err := parseCanvas("torn", packed.Bytes()[:packed.Len()/2]); err == nil {
		t.Error("a canvas cut short is hung")
	}
}

// TestARowIsRefusedInWords
//
//	tests: readHangings, hanging.hang
//	behaviour: a picture that hangs twice, a wall nobody built, a frame nobody
//	makes and a canvas that is not aboard are each refused by name; and a canvas
//	that comes beside the file is hung
//	ft:id=manufacture.vehicle_hangings.a_row_is_refused_in_words
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARowIsRefusedInWords(t *testing.T) {
	row := "  - {picture: %s, room: hut, wall: %s, at: [0, 1.5], wide: .4, frame: %s, light: hood}\n"
	head := "version: 1\nwalls: {hut: {fore: {z: 0, faces: 1}}}\npictures:\n"
	good := fmt.Sprintf(row, "scrap", "fore", "iron")
	const canvas = "size 500.00\n0.2 0.3 0.4 80 100 100 900 400\n"
	for _, one := range []struct{ rows, says string }{
		{good, ""},
		{good + good, "hangs twice"},
		{fmt.Sprintf(row, "scrap", "aft", "iron"), "not a wall"},
		{fmt.Sprintf(row, "scrap", "fore", "tin"), "no frame called"},
		{fmt.Sprintf(row, "lost", "fore", "iron"), "no such canvas"},
	} {
		beside := func(file string) ([]byte, error) {
			switch file {
			case "hangings/shed.yaml":
				return []byte(head + one.rows), nil
			case "canvases/scrap.txt":
				return []byte(canvas), nil
			}
			return nil, fs.ErrNotExist
		}
		_, err := ReadVehicleProfileBeside("shed-hut.yaml", []byte("version: 1\nname: shed-hut\npictures: shed\nparts:\n"+
			"  - {name: wall, shape: box, finish: varnish, at: [0,1,-0.05], size: [2,2,0.1]}\n"), beside)
		if (err == nil) != (one.says == "") || (err != nil && !strings.Contains(err.Error(), one.says)) {
			t.Errorf("wanted %q, got %v", one.says, err)
		}
	}
	broken := errors.New("the drawer is stuck")
	_, err := ReadVehicleProfileBeside("shed-hut.yaml", []byte("version: 1\nname: shed-hut\npictures: shed\nparts:\n"+
		"  - {name: wall, shape: box, finish: varnish, at: [0,1,-0.05], size: [2,2,0.1]}\n"),
		func(string) ([]byte, error) { return nil, broken })
	if !errors.Is(err, broken) {
		t.Errorf("a file that cannot be read is passed over: %v", err)
	}
}
