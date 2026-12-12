# assess

Package `assess` provides reusable family acceptance suites built directly on
the shared `github.com/slayer-engine/scrith/assess` primitives.

All Manufactory object families — vehicles (`VehicleCoachworkSuite`),
turbomachinery (`TurbomachinerySuite`), rigs (`RigSuite`, consumed by
`assets/rigs`), and general mechanical, propulsion, aircraft, and bioform
assemblies (`MechanicalSuite`) — emit `scrith/assess.Report` and `Finding`.

Mechanical fit checks from `gadgets/assembly` (`FitReport`) and print
readiness checks from `scrith/printcheck` compose into the same suites with
zero parallel reporting types.
