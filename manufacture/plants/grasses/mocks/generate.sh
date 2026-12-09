# the mock of the grasses' Ground, made by uber's mockgen: ground that is
# told what it will be asked and what it answers.
go tool mockgen -destination mocks/ground.go -package mocks \
	github.com/janearc/slayer/manufactory/manufacture/plants/grasses Ground
