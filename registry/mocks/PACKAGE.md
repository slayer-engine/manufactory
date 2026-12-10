# registry/mocks

rg search terms: mock phenology, MockPhenology, NewMockPhenology, gomock, mockgen,
registry test mock, generated mock, season mock

**What it is.** A mock package: the generated go.uber.org/mock mock of
`registry.Phenology` (`phenology.go`), made by `generate.sh`. It is for tests of
anything that asks a registry for a plant's season.

**Where it sits.** Imported by `registry`'s tests only. It imports gophernology.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `phenology.go` by hand.
