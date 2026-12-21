# Manufactory

_Hero banner scene: [doc/media/assets/banner.yaml](doc/media/assets/banner.yaml) (render with `slayer draw`)._

**[Slayer engine](https://github.com/slayer-engine/slayer)** · **[Scrith](https://github.com/slayer-engine/scrith)** · **[Assets](https://github.com/slayer-engine/assets)** · **[Ferruccio](https://github.com/slayer-engine/ferruccio)**

Manufactory (`github.com/slayer-engine/manufactory`) is the procedural maker
library for [Slayer](https://github.com/slayer-engine/slayer). Given a named
`kind` and a deterministic `seed`, it builds engines, aircraft, ships,
vehicles, plants, animals, buildings, cities, planets, and checked assemblies.

## What is in Manufactory

| Area | Package / path | Summary |
| --- | --- | --- |
| Registered makers | `manufacture/` | Named kinds, deterministic `Sow(seed)`, complexity rungs (`demo`, `quick`, full), and assembly helpers (`VEngineComponent`, `NewVEngineAssembly`, `KindNames`). |
| Assemblies & mates | `gadgets/assembly/` | Hierarchical attachment frames, named mates, tolerances, and `CheckReference` fit validation. |
| Bioforms & pigment | `bioforms/` | Rest-space pigment layers, skeletons, ocular studies, and anatomical rigs. |
| Checked recipes & docs | `doc/` | Authoring guides, recipes, and reference notes. |

## Using Manufactory

Manufactory targets the Go toolchain pinned in `go.mod` and builds on top of
[Scrith](https://github.com/slayer-engine/scrith).

```sh
go get github.com/slayer-engine/manufactory@latest
```

## Slayer engine ecosystem

Manufactory is part of the `slayer-engine` suite of Go modules:

- **[slayer](https://github.com/slayer-engine/slayer):** ray tracer, scene
  staging, CPU and Metal renderers, and CLI.
- **[scrith](https://github.com/slayer-engine/scrith):** foundation library
  for geometry, materials, spectral radiance, physics, and Metal bridge.
- **[ninjafilm](https://github.com/slayer-engine/ninjafilm):** photographic
  film stocks and darkroom development.
- **[assets](https://github.com/slayer-engine/assets):** shared sets, models,
  rigs, icons and golden test data.
- **[ferruccio](https://github.com/slayer-engine/ferruccio):** native macOS
  scene editor and interactive viewport on Apple silicon.
- **[azazel](https://github.com/slayer-engine/azazel),
  [omnipositor](https://github.com/slayer-engine/omnipositor),
  [slash](https://github.com/slayer-engine/slash),
  [grissom](https://github.com/slayer-engine/grissom),
  [tooling](https://github.com/slayer-engine/tooling):** render queue,
  compositor, interactive shell, terrain server and shared test auditing.

## License

Apache License 2.0.
