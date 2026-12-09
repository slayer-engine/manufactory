# the mock of the cover's Ground, made by uber's mockgen: ground that is
# told what it will be asked and what it answers.
go tool mockgen -destination mocks/ground.go -package mocks \
	github.com/janearc/slayer/manufactory/manufacture/plants/cover Ground
