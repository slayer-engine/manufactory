package cities

import "fmt"

// Rendered is the mass drawn: its form meshed at the level, where it
// sits in the building, and what its role is made of. A mass is an
// element, so a design draws its masses as it draws all the rest.
func (mass Mass) Rendered(level Detail) (Rendered, error) {
	mesh, err := mass.Form.Mesh(level)
	if err != nil {
		return Rendered{}, fmt.Errorf("cities: mass %s: %w", mass.Name, err)
	}
	mesh.Name = mass.Name
	material, err := Material(mass.Role)
	if err != nil {
		return Rendered{}, fmt.Errorf("cities: mass %s: %w", mass.Name, err)
	}
	return Rendered{Mesh: mesh, Place: mass.Place, Material: material}, nil
}

// Rendered is everything the design is made of, drawn at a level: each
// mass, then each placed element, where it stands on the building.
func (design Design) Rendered(level Detail) ([]Rendered, error) {
	var drawn []Rendered
	for _, mass := range design.Massing {
		one, err := mass.Rendered(level)
		if err != nil {
			return nil, err
		}
		drawn = append(drawn, one)
	}
	for _, placed := range design.Elements {
		one, err := placed.Element.Rendered(level)
		if err != nil {
			return nil, fmt.Errorf("cities: %s: %w", design.Name, err)
		}
		one.Place = one.Place.Within(placed.Place)
		drawn = append(drawn, one)
	}
	return drawn, nil
}
