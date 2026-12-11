module github.com/slayer-engine/manufactory

go 1.27.4

tool go.uber.org/mock/mockgen

require (
	github.com/janearc/celestial v0.0.13
	github.com/janearc/gophernology v0.0.2
	github.com/janearc/libtheme-css v0.4.6
	github.com/janearc/puzzlemouth v0.1.7
	github.com/slayer-engine/ninjafilm v0.0.0-20261211075305-ebc9d97cf0c4
	github.com/slayer-engine/scrith v0.0.0-20261211075333-9013165328b8
	github.com/slayer-engine/typography v0.0.0-20261211075259-4309b1ebeb66
	go.uber.org/mock v0.6.0
	gopkg.in/yaml.v3 v3.0.1
	pgregory.net/rapid v1.3.0
)

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

replace github.com/slayer-engine/scrith => ../scrith

replace github.com/slayer-engine/typography => ../typography

replace github.com/slayer-engine/ninjafilm => ../ninjafilm
