# manufacture/machines/vehicles/watercraft/sailing

rg search terms: sailboat, yacht, j class, hull from numbers, waterline, displacement, sheer, overhang, bilge, keel, Universal Rule, wing sail

**What it is.** A sailboat's hull from the numbers a sailor knows. `Draw` takes a `Boat`,
a class and any numbers of its own, and gives a `Hull` that can say where its deck, its
sides, its keel and its rudder post are, how much water it pushes aside, and what it rates.

**Where it sits.** `manufacture` reads `sailboat:` in a vehicle file and puts the boat
together from the `Hull`: `vehicle_sailboat.go` and the files beside it. The page for a
person who writes one is `../yachts/sailboat.md`, and the guide is `assess`'s `sailboat`.

**Start reading at.** `classes.yaml`, then `hull.go`.

**Notes.** Every number, its range and what it is when left out is in `classes.yaml`, and a
wing's in `wings.yaml`, each with where it is from. A new class is a new entry there. The
depth of a hull is never asked for: it is found, so that she floats her weight. `Fair` finds
hollows and creases, and `TestAnyHullIsFair` asks it of boats from all over the ranges.
