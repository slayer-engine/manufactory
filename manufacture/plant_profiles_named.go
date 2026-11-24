package manufacture

// Named species constructors use profile data from the caller's book.
func (b *PlantProfiles) NewValleyOak() (Kind, error)       { return b.NewPlant("valley-oak") }
func (b *PlantProfiles) NewAlder() (Kind, error)           { return b.NewPlant("alder") }
func (b *PlantProfiles) NewPoplar() (Kind, error)          { return b.NewPlant("poplar") }
func (b *PlantProfiles) NewManzanita() (Kind, error)       { return b.NewPlant("manzanita") }
func (b *PlantProfiles) NewChaparralBrush() (Kind, error)  { return b.NewPlant("chaparral-brush") }
func (b *PlantProfiles) NewJoshuaTree() (Kind, error)      { return b.NewPlant("joshua-tree") }
func (b *PlantProfiles) NewKandeliaObovata() (Kind, error) { return b.NewPlant("kandelia-obovata") }
func (b *PlantProfiles) NewAegicerasCorniculatum() (Kind, error) {
	return b.NewPlant("aegiceras-corniculatum")
}
func (b *PlantProfiles) NewAvicenniaMarina() (Kind, error) { return b.NewPlant("avicennia-marina") }
func (b *PlantProfiles) NewBruguieraGymnorhiza() (Kind, error) {
	return b.NewPlant("bruguiera-gymnorhiza")
}
func (b *PlantProfiles) NewSonneratiaApetala() (Kind, error) { return b.NewPlant("sonneratia-apetala") }
func (b *PlantProfiles) NewPandanusTectorius() (Kind, error) { return b.NewPlant("pandanus-tectorius") }
func (b *PlantProfiles) NewScaevolaTaccada() (Kind, error)   { return b.NewPlant("scaevola-taccada") }
func (b *PlantProfiles) NewMetrosiderosPolymorpha() (Kind, error) {
	return b.NewPlant("metrosideros-polymorpha")
}
func (b *PlantProfiles) NewBarringtoniaAsiatica() (Kind, error) {
	return b.NewPlant("barringtonia-asiatica")
}
func (b *PlantProfiles) NewQuercusIlex() (Kind, error)  { return b.NewPlant("quercus-ilex") }
func (b *PlantProfiles) NewEricaArborea() (Kind, error) { return b.NewPlant("erica-arborea") }
func (b *PlantProfiles) NewSalixAlba() (Kind, error)    { return b.NewPlant("salix-alba") }
