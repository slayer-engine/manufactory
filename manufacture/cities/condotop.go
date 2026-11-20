package cities

// topAndBase is what a building carries on its roof and at its foot: the
// plant room, tanks, antennas and gantry on the roof, and the row of shops
// along the front of its ground storey. In the building's frame.
func (shared court) topAndBase(drawing *drawer, at Place, shape massShape,
	house House) []Placed {
	wall := drawing.fixed("parapet-wall")
	area := roofArea{x0: wall, z0: wall, x1: shape.width - wall,
		z1: shape.depth - wall, y: house.Facade.Height + house.Roof.Slab}
	parts := drawing.crown(at, area)
	return append(parts, drawing.podium(at, shape.depth, shape.from,
		shape.width)...)
}
