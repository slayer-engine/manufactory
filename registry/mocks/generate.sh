# the mock of the registry's Phenology, made by uber's mockgen: a
# phenology that is told what it will be asked and what it answers.
go tool mockgen -destination mocks/phenology.go -package mocks \
	github.com/slayer-engine/manufactory/registry Phenology
