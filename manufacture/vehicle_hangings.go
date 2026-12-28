package manufacture

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Hangings are the pictures aboard a whole ship in one file, a row to each. A
// room's file says `pictures:` and the list's name, and every row for that room
// is hung in it: the cloth, the paint, a frame screwed to the wall, and a small
// hooded light over it. To move a picture, change its row.
//
// A row says the canvas, the wall, how far along the wall and how high the
// picture's middle is, and how wide it is. Its height is the canvas's own.

//go:embed hangings/*.yaml
var hangingLists embed.FS

type hangingList struct {
	Version int `yaml:"version"`
	// Walls are the flat walls of each room that a picture may hang on.
	Walls    map[string]map[string]hangingWall `yaml:"walls"`
	Pictures []hanging                         `yaml:"pictures"`
}

// hangingWall is a wall square to x or to z, and which way it faces.
type hangingWall struct {
	X     *float64 `yaml:"x,omitempty"`
	Z     *float64 `yaml:"z,omitempty"`
	Faces int      `yaml:"faces"`
}

type hanging struct {
	Picture string     `yaml:"picture"`
	Manner  string     `yaml:"manner"`
	Room    string     `yaml:"room"`
	Wall    string     `yaml:"wall"`
	At      [2]float64 `yaml:"at"`
	Wide    float64    `yaml:"wide"`
	Frame   string     `yaml:"frame"`
	// Light is none, a hood that only glows, or a lamp that lights the paint.
	Light string `yaml:"light"`
	// Glow is how brightly the paint shines by itself.
	Glow float64 `yaml:"glow,omitempty"`
}

const (
	hungGlow   = .30  // how a canvas shines when its row does not say
	hungProud  = .024 // how far the paint stands off the wall
	hungOver   = .004 // how much of the canvas its frame covers
	hoodOver   = .060 // how far over the frame the light is
	hoodOut    = .110 // and how far out
	hoodRadius = .012
	hungKelvin = 2400
	lampShare  = .045 // a lamp's strength over a picture a metre high
)

// hungFrame is a kind of frame: how wide its face is, how thick it is, and
// what it is made of.
type hungFrame struct {
	face, deep float64
	finish     string
	colour     *[3]float64
	slip       string // a thin inner rail, if it has one
}

var hungFrames = map[string]hungFrame{
	"gilt":   {.052, .042, "polished-brass", &[3]float64{.62, .43, .16}, "old-brass"},
	"brass":  {.026, .034, "old-brass", nil, ""},
	"ebony":  {.046, .036, "varnish", &[3]float64{.018, .012, .009}, "old-brass"},
	"walnut": {.038, .032, "varnish", &[3]float64{.115, .048, .020}, ""},
	"iron":   {.018, .028, "gunmetal", nil, ""},
}

// readHangings reads a list by its name: from beside the room's own file if it
// is there, or else from those built in.
func readHangings(name string, beside func(string) ([]byte, error)) (hangingList, error) {
	var list hangingList
	file := "hangings/" + name + ".yaml"
	if !vehicleName(name) || strings.Contains(name, "/") {
		return list, fmt.Errorf("no list of pictures called %q", name)
	}
	raw, err := besideOr(hangingLists, file, beside)
	if err != nil {
		return list, fmt.Errorf("no list of pictures called %q: %w", name, err)
	}
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	if err := reader.Decode(&list); err != nil {
		return list, fmt.Errorf("%s: %w", file, err)
	}
	if err := reader.Decode(new(any)); err != io.EOF {
		return list, fmt.Errorf("%s: expected one list", file)
	}
	if list.Version != 1 || len(list.Pictures) == 0 {
		return list, fmt.Errorf("%s: wants version 1 and a row or more", file)
	}
	hung := make(map[string]bool, len(list.Pictures))
	for _, one := range list.Pictures {
		if hung[one.Picture] {
			return list, fmt.Errorf("%s: %q hangs twice", file, one.Picture)
		}
		hung[one.Picture] = true
		if _, known := list.Walls[one.Room][one.Wall]; !known {
			return list, fmt.Errorf("%s: %q hangs on %s, %s, which is not a wall it knows",
				file, one.Picture, one.Room, one.Wall)
		}
	}
	return list, nil
}

// besideOr reads a file that came with a recipe, or the one built in. Only a
// file that is not there sends it to the other.
func besideOr(built embed.FS, file string, beside func(string) ([]byte, error)) ([]byte, error) {
	if beside != nil {
		raw, err := beside(file)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return raw, err
		}
	}
	return built.ReadFile(path.Clean(file))
}

// hung is the vehicle with its pictures on its walls, and with the paint of
// every canvas in it read.
func (spec vehicleSpec) hung(beside func(string) ([]byte, error)) (vehicleSpec, error) {
	if spec.Pictures != "" {
		list, err := readHangings(spec.Pictures, beside)
		if err != nil {
			return spec, err
		}
		if spec.Mounts == nil {
			spec.Mounts = map[string]vehicleMount{}
		}
		room := strings.TrimPrefix(spec.Name, spec.Pictures+"-")
		for _, one := range list.Pictures {
			if one.Room != room {
				continue
			}
			if err := one.hang(&spec, list.Walls[room][one.Wall], beside); err != nil {
				return spec, fmt.Errorf("picture %q: %w", one.Picture, err)
			}
		}
	}
	if beside == nil {
		return spec, nil
	}
	for i := range spec.Parts {
		if part := &spec.Parts[i]; part.Shape == "canvas" && part.strokes == nil && vehicleName(part.Picture) {
			raw, err := canvasFile(part.Picture, beside)
			if err != nil {
				return spec, fmt.Errorf("no picture called %q: %w", part.Picture, err)
			}
			part.strokes = raw
		}
	}
	return spec, nil
}

// mount is where a picture's middle is on the wall, with z out of the wall.
func (wall hangingWall) mount(at [2]float64) (vehicleMount, error) {
	if (wall.X == nil) == (wall.Z == nil) || (wall.Faces != 1 && wall.Faces != -1) {
		return vehicleMount{}, fmt.Errorf("a wall is at one of x and z, and faces 1 or -1")
	}
	if wall.X != nil {
		return vehicleMount{vehicleSocket: vehicleSocket{At: [3]float64{*wall.X, at[1], at[0]},
			TurnDeg: [3]float64{0, 90 * float64(wall.Faces), 0}}}, nil
	}
	turn := 0.0
	if wall.Faces < 0 {
		turn = 180
	}
	return vehicleMount{vehicleSocket: vehicleSocket{At: [3]float64{at[0], at[1], *wall.Z},
		TurnDeg: [3]float64{0, turn, 0}}}, nil
}

// hang puts one picture's mount, parts and lamp on a vehicle.
func (one hanging) hang(spec *vehicleSpec, wall hangingWall, beside func(string) ([]byte, error)) error {
	frame, known := hungFrames[one.Frame]
	if !known {
		return fmt.Errorf("no frame called %q", one.Frame)
	}
	if !vehicleName(one.Picture) || strings.Contains(one.Picture, "/") {
		return errors.New("a picture is called by its canvas's name")
	}
	if !(one.Wide >= .08 && one.Wide <= 6) || !vehicleValues(one.At[:], 1000) {
		return errors.New("a picture is .08 to 6 metres wide, and somewhere")
	}
	raw, err := canvasFile(one.Picture, beside)
	if err != nil {
		return fmt.Errorf("no such canvas: %w", err)
	}
	_, tall, err := parseCanvas(one.Picture, raw)
	if err != nil {
		return err
	}
	on := "hung/" + one.Picture
	if _, taken := spec.Mounts[on]; taken {
		return errors.New("the room has a mount of that name")
	}
	if spec.Mounts[on], err = wall.mount(one.At); err != nil {
		return err
	}
	glow := one.Glow
	if glow == 0 {
		glow = hungGlow
	}
	w, h := one.Wide, one.Wide*tall
	add := func(name string, part vehiclePartSpec) {
		part.Name, part.Mount = on+"/"+name, on
		spec.Parts = append(spec.Parts, part)
	}
	place := func(x, y, z float64) vehicleSocket { return vehicleSocket{At: [3]float64{x, y, z}} }
	add("cloth", vehiclePartSpec{Shape: "box", Finish: "dark", vehicleSocket: place(0, 0, hungProud/2-.001),
		Size: [3]float64{w, h, hungProud - .002}})
	add("paint", vehiclePartSpec{Shape: "canvas", Picture: one.Picture, Glow: glow, strokes: raw,
		vehicleSocket: place(0, 0, hungProud), Size: [3]float64{w, h, 0}})
	outX, outY := w/2-hungOver+frame.face, h/2-hungOver+frame.face
	seed := uint64(len(spec.Parts))*17 + 3
	add("rail", vehiclePartSpec{Shape: "box", Finish: frame.finish, Colour: frame.colour, Seed: seed,
		vehicleSocket: place(0, -outY+frame.face/2, frame.deep/2), Size: [3]float64{2 * outX, frame.face, frame.deep},
		Repeat: 2, Step: [3]float64{0, 2*outY - frame.face, 0}})
	add("stile", vehiclePartSpec{Shape: "box", Finish: frame.finish, Colour: frame.colour, Seed: seed + 1,
		vehicleSocket: place(-outX+frame.face/2, 0, frame.deep/2),
		Size:          [3]float64{frame.face, 2*outY - 2*frame.face, frame.deep},
		Repeat:        2, Step: [3]float64{2*outX - frame.face, 0, 0}})
	if frame.slip != "" { // a round slip where the frame meets the paint
		x, y, z := w/2-hungOver, h/2-hungOver, frame.deep-.002
		add("slip", vehiclePartSpec{Shape: "beam", Finish: frame.slip, Radius: .005,
			Points: [][3]float64{{-x, -y, z}, {x, -y, z}, {x, y, z}, {-x, y, z}, {-x, -y, z}}})
	}
	// a ship's frame is screwed to the wall, through a brass ear at each corner
	for _, ear := range []struct {
		name string
		y    float64
	}{{"low", -.30 * h}, {"high", .30 * h}} {
		add("ear-"+ear.name, vehiclePartSpec{Shape: "box", Finish: "old-brass",
			vehicleSocket: place(-outX-.010, ear.y, .002), Size: [3]float64{.024, .022, .003},
			Repeat: 2, Step: [3]float64{2*outX + .020, 0, 0}})
		add("screw-"+ear.name, vehiclePartSpec{Shape: "turned", Finish: "polished-brass",
			vehicleSocket: vehicleSocket{At: [3]float64{-outX - .012, ear.y, .003}, TurnDeg: [3]float64{90, 0, 0}},
			Outline:       [][2]float64{{0, 0}, {.0055, 0}, {.0050, .0014}, {.0030, .0024}, {0, .0028}},
			Repeat:        2, Step: [3]float64{2*outX + .024, 0, 0}})
	}
	if one.Light == "none" {
		return nil
	}
	if one.Light != "hood" && one.Light != "lamp" {
		return fmt.Errorf("its light is none, hood or lamp, not %q", one.Light)
	}
	up, half := outY+hoodOver, min(max(.21*w, .05), .26)
	add("arm", vehiclePartSpec{Shape: "beam", Finish: "old-brass", Radius: .0045,
		Points: [][3]float64{{0, outY - .015, frame.deep}, {0, up - .010, frame.deep + .012}, {0, up, hoodOut}}})
	add("hood", vehiclePartSpec{Shape: "beam", Finish: "old-brass", Radius: hoodRadius,
		Points: [][3]float64{{-half, up, hoodOut}, {half, up, hoodOut}}})
	// The bright strip is behind the hood and under it, where only the paint sees it.
	add("strip", vehiclePartSpec{Shape: "beam", Finish: "lamp", Radius: .0035,
		Points: [][3]float64{{-half + .012, up - .005, hoodOut - .0115}, {half - .012, up - .005, hoodOut - .0115}}})
	if one.Light == "lamp" {
		spec.Lamps = append(spec.Lamps, vehicleLamp{Name: on, Mount: on, Kelvin: hungKelvin,
			At: [3]float64{0, up - .016, hoodOut - .020}, Aim: [3]float64{0, -(up + .1*h), hungProud - hoodOut},
			Arc: 110, Soft: 55, Strength: lampShare * max(h, .4), Beyond: .02})
	}
	return nil
}
