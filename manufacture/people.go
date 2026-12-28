package manufacture

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/manufactory/bioforms/ocular"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// The people are data: people.yaml, in the human's folder. Each is one of the
// library's adults with numbers of its own, and nothing in the code knows any
// of them by name.

//go:embed animals/vertebrates/mammals/primates/human/people.yaml
var peopleRaw []byte

// PeopleNames are the kinds of the book of people, in order.
func PeopleNames() []string { return slices.Sorted(maps.Keys(peopleRows())) }

// person is one entry of the book.
type person struct {
	Summary string `yaml:"summary"`
	// From names the adult they begin as.
	From string `yaml:"from"`
	// Wears is what they have on: peacoat, or nothing.
	Wears string `yaml:"wears"`
	// Eyes are living eyes, or the plain globes when it is not given.
	Eyes *personEyes `yaml:"eyes"`
	// Weather is what years outdoors have done to the face, or nothing.
	Weather *personWeather `yaml:"weather"`
	// Freckles are in the skin, at any age, or there are none.
	Freckles *personFreckles `yaml:"freckles"`
	// Hair is how they wear their hair and beard, or as the adult they begin
	// as wears it.
	Hair *personHair `yaml:"hair"`
	// Head is whose head they have, by its numbers, or the adult's own when
	// it is not given. It needs eyes.
	Head *visage.Person `yaml:"head"`
	// Face is what the face of that head does.
	Face visage.Expression `yaml:"face"`
	// Stands turns joints by name, in degrees about X, Y and Z.
	Stands map[string][3]float64 `yaml:"stands"`
	// LooksAt is a point in their own space, in metres.
	LooksAt *[3]float64 `yaml:"looks-at"`
}

// personEyes is primates.LivingEyes as the book writes it.
type personEyes struct {
	Iris   string  `yaml:"iris"`
	Seed   uint64  `yaml:"seed"`
	Pupil  float64 `yaml:"pupil"`
	Lid    float64 `yaml:"lid"`
	Droop  float64 `yaml:"droop"`
	Wet    float64 `yaml:"wet"`
	Yellow float64 `yaml:"yellow"`
	Red    float64 `yaml:"red"`
	Arcus  float64 `yaml:"arcus"`
}

// personWeather is primates.Weathering as the book writes it.
type personWeather struct {
	Seed  uint64  `yaml:"seed"`
	Age   float64 `yaml:"age"`
	Lines float64 `yaml:"lines"`
	Sun   float64 `yaml:"sun"`
	Veins float64 `yaml:"veins"`
	Dry   float64 `yaml:"dry"`
	Oil   float64 `yaml:"oil"`
	Far   float64 `yaml:"far"`
}

// personFreckles is primates.Freckling as the book writes it.
type personFreckles struct {
	Seed   uint64  `yaml:"seed"`
	Many   float64 `yaml:"many"`
	Dark   float64 `yaml:"dark"`
	Spread float64 `yaml:"spread"`
}

// personHair is primates.Grooming as the book writes it.
type personHair struct {
	Beard  float64 `yaml:"beard"`
	White  float64 `yaml:"white"`
	Patchy float64 `yaml:"patchy"`
	Thin   float64 `yaml:"thin"`
	Part   float64 `yaml:"part"`
	Wind   float64 `yaml:"wind"`
	Brows  float64 `yaml:"brows"`
	Recede float64 `yaml:"recede"`
	Far    float64 `yaml:"far"`
	// The words for a haircut: cut, worn, colour and the rest.
	barber.Wear `yaml:",inline"`
}

// grooming is the hair as the maker takes it. A person with no cut keeps the
// hair of the adult they begin as.
func (worn personHair) grooming() (primates.Grooming, error) {
	made := primates.Grooming{Beard: worn.Beard, White: worn.White,
		Patchy: worn.Patchy, Thin: worn.Thin, Part: worn.Part, Wind: worn.Wind,
		Brows: worn.Brows, Recede: worn.Recede, Far: worn.Far}
	if worn.Wear != (barber.Wear{}) {
		made.Cut = &worn.Wear
	}
	return made, made.Validate()
}

// irisNames are the colours an iris may have, by the names the book uses.
var irisNames = map[string]ocular.Colour{"": ocular.Brown, "brown": ocular.Brown,
	"hazel": ocular.Hazel, "amber": ocular.Amber, "green": ocular.Green,
	"blue": ocular.Blue, "gray": ocular.Gray}

// beginnings are the adults a person may begin as.
var beginnings = map[string]primates.Study{
	"grizzled": grizzled,
	"male":     {Male: true, FacialHair: true, SurfaceSkin: true},
	"female":   {FacialHair: true, SurfaceSkin: true},
}

// living is the eyes as the maker takes them.
func (eyes personEyes) living() (*primates.LivingEyes, error) {
	colour, known := irisNames[eyes.Iris]
	if !known {
		return nil, fmt.Errorf("no iris is %q", eyes.Iris)
	}
	return &primates.LivingEyes{Iris: colour, Seed: eyes.Seed, Pupil: eyes.Pupil,
		Lid: eyes.Lid, Droop: eyes.Droop, Wet: eyes.Wet, Yellow: eyes.Yellow,
		Red: eyes.Red, Arcus: eyes.Arcus}, nil
}

// stance is how the person stands and what they look at.
func (one person) stance() primates.Stance {
	made := primates.Stance{Posed: len(one.Stands) > 0}
	for name, degrees := range one.Stands {
		made.Pose = jointTurned(made.Pose, name, degrees)
	}
	if at := one.LooksAt; at != nil {
		point := maths.V(at[0], at[1], at[2])
		made.LookAt = &point
	}
	return made
}

// faced is a stance with the person's face doing what the book says it does.
func (one person) faced(stance primates.Stance) (primates.Stance, error) {
	face := one.Face
	moves := len(face.Actions) + len(face.Left) + len(face.Right)
	if one.Head == nil {
		if moves > 0 || face.Look != [2]float64{} {
			return stance, fmt.Errorf("a face that moves needs a head")
		}
		return stance, nil
	}
	pose, err := primates.WithFace(stance.Pose, face)
	stance.Pose, stance.Posed = pose, true
	return stance, err
}

// jointTurned is a pose with one joint turned about X, then Y, then Z.
func jointTurned(pose skeleton.Pose, name string, degrees [3]float64) skeleton.Pose {
	axes := [3]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis}
	for i, angle := range degrees {
		if angle != 0 {
			pose = pose.Compose(name, skeleton.NewTurn(axes[i], angle*math.Pi/180))
		}
	}
	return pose
}

// row is the person as a row of the kind table.
func (one person) row() (maker, error) {
	study, known := beginnings[one.From]
	if !known {
		return nil, fmt.Errorf("no adult to begin from is %q", one.From)
	}
	study.Auricles = true
	study.Visage = one.Head
	var err error
	if study.Stance, err = one.faced(one.stance()); err != nil {
		return nil, err
	}
	if one.Eyes != nil {
		eyes, err := one.Eyes.living()
		if err != nil {
			return nil, err
		}
		study.Eyes = eyes
	}
	if one.Weather != nil {
		weather := primates.Weathering(*one.Weather)
		study.Weather = &weather
	}
	if one.Freckles != nil {
		freckles := primates.Freckling(*one.Freckles)
		study.Freckles = &freckles
	}
	if one.Hair != nil {
		groomed, err := one.Hair.grooming()
		if err != nil {
			return nil, err
		}
		if groomed.Cut != nil && one.Head == nil {
			return nil, fmt.Errorf("a haircut needs a head: of its own")
		}
		study.Hair = &groomed
	}
	if err := study.Reference().Validate(); err != nil {
		return nil, err
	}
	return one.dressed(study)
}

// dressed is a study in what the person wears.
func (one person) dressed(study primates.Study) (maker, error) {
	switch one.Wears {
	case "":
		return studyRow(study), nil
	case "peacoat":
		return dressedStudy{study: studyRow(study), coat: clothing.DefaultPeacoat()}, nil
	case "peacoat, trousers and boots":
		return shodStudy{dressedStudy{study: studyRow(study), coat: clothing.DefaultPeacoat()}}, nil
	}
	return nil, fmt.Errorf("nothing to wear is %q", one.Wears)
}

// peopleRows are the book's people, by name. The book is part of the library,
// and one that does not read is a mistake in the library, so it panics as the
// other books do.
var peopleRows = sync.OnceValue(func() map[string]maker {
	rows, err := readPeople(peopleRaw)
	if err != nil {
		panic(err)
	}
	return rows
})

// readPeople reads a book of people into rows.
func readPeople(raw []byte) (map[string]maker, error) {
	var book struct {
		People map[string]person `yaml:"people"`
	}
	if err := yamlfile.Read("people.yaml", raw, &book); err != nil {
		return nil, err
	}
	rows := map[string]maker{}
	for name, one := range book.People {
		row, err := one.row()
		if err != nil {
			return nil, fmt.Errorf("people.yaml: %s: %w", name, err)
		}
		rows[name] = row
	}
	return rows, nil
}
