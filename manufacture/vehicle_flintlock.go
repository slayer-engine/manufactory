package manufacture

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// addFlintlock adds a duelling pistol of about 1780, as the ordinary parts it
// is made of. It is 0.39 m long, lies along x with its muzzle at plus x, and
// shows its lock to plus z. Its proportions are by eye, after English pistols
// of that time; the engraving and the maker's name are left off.
func (row *vehicleProfile) addFlintlock(spec vehiclePartSpec) error {
	if spec.Mirror || spec.Repeat > 1 || spec.On != nil {
		return fmt.Errorf("write each flintlock out: it is not mirrored or repeated")
	}
	parent, found := maths.Local(), true
	if spec.Mount != "" {
		if parent, found = row.mounts[spec.Mount]; !found {
			return fmt.Errorf("unknown mount %q", spec.Mount)
		}
	}
	bench := spec.Name + "/bench"
	row.mounts[bench] = spec.vehicleSocket.frame(1).Within(parent)
	defer delete(row.mounts, bench)
	row.moves[bench] = row.moves[spec.Mount].onward(spec.vehicleSocket.frame(1))
	defer delete(row.moves, bench)
	for _, one := range flintlockParts() {
		one.Name, one.Mount, one.Seed = spec.Name+"/"+one.Name, bench, spec.Seed
		if one.Name == spec.Name+"/stock" && spec.Colour != nil {
			one.Colour = spec.Colour
		}
		if err := row.add(one); err != nil {
			return fmt.Errorf("%s: %w", one.Name, err)
		}
	}
	return nil
}

// flintlockParts are the pieces a flintlock is put together from.
func flintlockParts() []vehiclePartSpec {
	walnut := [3]float64{.105, .040, .016}
	flint := [3]float64{.16, .13, .10}
	limb := func(name, finish string, stations ...[5]float64) vehiclePartSpec {
		return vehiclePartSpec{Name: name, Shape: "limb", Finish: finish, Limb: stations}
	}
	tube := func(name, finish string, from, to [3]float64, start, end, bore float64) vehiclePartSpec {
		return vehiclePartSpec{Name: name, Shape: "warp-tube", Finish: finish,
			Start: from, End: to, StartRadius: start, EndRadius: end,
			InnerStartRadius: bore, InnerEndRadius: bore, OpenEnds: bore > 0}
	}
	stock := limb("stock", "varnish",
		[5]float64{.222, -.0105, 0, .0085, .0075}, [5]float64{.150, -.0125, 0, .0120, .0105},
		[5]float64{.060, -.0140, 0, .0155, .0150}, [5]float64{.010, -.0130, 0, .0170, .0190},
		[5]float64{-.035, -.0130, 0, .0160, .0175}, [5]float64{-.070, -.0230, 0, .0140, .0145},
		[5]float64{-.098, -.0440, 0, .0140, .0145}, [5]float64{-.116, -.0720, 0, .0155, .0170},
		[5]float64{-.126, -.0990, 0, .0190, .0225}, [5]float64{-.131, -.1130, 0, .0180, .0215})
	stock.Colour = &walnut
	stone := limb("flint", "dark", [5]float64{.010, .0375, .0245, .0060, .0024},
		[5]float64{.017, .0365, .0245, .0062, .0021}, [5]float64{.024, .0350, .0245, .0060, .0006})
	stone.Colour = &flint
	return []vehiclePartSpec{
		stock,
		// the barrel: swamped at the breech, a flare at the muzzle
		tube("barrel-breech", "gunmetal", [3]float64{-.022, .004, 0}, [3]float64{.075, .004, 0}, .0140, .0118, .0062),
		tube("barrel", "gunmetal", [3]float64{.074, .004, 0}, [3]float64{.244, .004, 0}, .0112, .0096, .0062),
		tube("barrel-band", "polished-brass", [3]float64{.073, .004, 0}, [3]float64{.078, .004, 0}, .0126, .0126, .0062),
		tube("muzzle", "gunmetal", [3]float64{.240, .004, 0}, [3]float64{.250, .004, 0}, .0100, .0112, .0062),
		limb("breech-tang", "gunmetal", [5]float64{-.018, .0085, 0, .0070, .0050},
			[5]float64{-.036, .0052, 0, .0052, .0022}, [5]float64{-.058, -.0010, 0, .0035, .0016}),
		limb("fore-sight", "polished-brass", [5]float64{.230, .0142, 0, .0008, .0012},
			[5]float64{.234, .0162, 0, .0010, .0022}, [5]float64{.239, .0142, 0, .0008, .0012}),
		// the ramrod and what it slides in
		tube("ramrod", "varnish", [3]float64{.030, -.0270, 0}, [3]float64{.246, -.0225, 0}, .0036, .0040, 0),
		tube("ramrod-tip", "polished-brass", [3]float64{.236, -.0227, 0}, [3]float64{.250, -.0224, 0}, .0044, .0050, 0),
		tube("ramrod-pipe-fore", "polished-brass", [3]float64{.176, -.0239, 0}, [3]float64{.194, -.0236, 0}, .0060, .0060, .0041),
		tube("ramrod-pipe-aft", "polished-brass", [3]float64{.092, -.0257, 0}, [3]float64{.114, -.0252, 0}, .0062, .0062, .0041),
		// the lock
		limb("lock-plate", "metal", [5]float64{-.054, -.0110, .0150, .0026, .0020},
			[5]float64{-.036, -.0105, .0152, .0030, .0070}, [5]float64{-.005, -.0095, .0155, .0032, .0105},
			[5]float64{.030, -.0090, .0152, .0032, .0100}, [5]float64{.062, -.0085, .0140, .0028, .0050},
			[5]float64{.072, -.0085, .0132, .0022, .0018}),
		limb("cock", "gunmetal", [5]float64{-.004, -.0100, .0205, .0024, .0062},
			[5]float64{-.010, .0010, .0210, .0026, .0056}, [5]float64{-.015, .0130, .0218, .0026, .0046},
			[5]float64{-.010, .0250, .0228, .0028, .0042}, [5]float64{.000, .0318, .0240, .0036, .0040},
			[5]float64{.010, .0338, .0245, .0062, .0022}, [5]float64{.017, .0332, .0245, .0060, .0016}),
		limb("cock-spur", "gunmetal", [5]float64{-.006, .0290, .0236, .0024, .0030},
			[5]float64{-.012, .0390, .0238, .0020, .0022}, [5]float64{-.021, .0450, .0240, .0014, .0014}),
		limb("cock-jaw", "gunmetal", [5]float64{-.002, .0405, .0245, .0052, .0016},
			[5]float64{.008, .0410, .0245, .0064, .0020}, [5]float64{.016, .0398, .0245, .0058, .0014}),
		tube("cock-screw", "metal", [3]float64{.003, .0320, .0245}, [3]float64{.004, .0520, .0245}, .0019, .0019, 0),
		tube("cock-screw-head", "metal", [3]float64{.004, .0510, .0245}, [3]float64{.0043, .0560, .0245}, .0042, .0034, 0),
		tube("cock-pivot", "metal", [3]float64{-.004, -.0100, .0170}, [3]float64{-.004, -.0100, .0245}, .0036, .0032, 0),
		stone,
		limb("pan", "polished-brass", [5]float64{.020, .0030, .0190, .0052, .0022},
			[5]float64{.030, .0015, .0200, .0066, .0040}, [5]float64{.041, .0030, .0190, .0050, .0022}),
		limb("frizzen", "metal", [5]float64{.045, .0050, .0200, .0050, .0018},
			[5]float64{.034, .0066, .0205, .0062, .0018}, [5]float64{.0285, .0110, .0215, .0066, .0018},
			[5]float64{.0290, .0230, .0225, .0068, .0016}, [5]float64{.0340, .0350, .0232, .0058, .0013}),
		limb("frizzen-spring", "gunmetal", [5]float64{.040, -.0040, .0185, .0016, .0012},
			[5]float64{.054, .0010, .0185, .0018, .0014}, [5]float64{.066, -.0035, .0180, .0016, .0012},
			[5]float64{.056, -.0085, .0180, .0014, .0012}, [5]float64{.042, -.0095, .0180, .0014, .0010}),
		tube("lock-screw", "metal", [3]float64{-.034, -.0100, .0170}, [3]float64{-.034, -.0100, .0195}, .0030, .0026, 0),
		// the brass: guard, trigger, butt cap
		limb("guard", "polished-brass", [5]float64{.058, -.0285, 0, .0050, .0014},
			[5]float64{.034, -.0320, 0, .0044, .0014}, [5]float64{.018, -.0420, 0, .0046, .0015},
			[5]float64{-.004, -.0500, 0, .0056, .0016}, [5]float64{-.026, -.0470, 0, .0050, .0015},
			[5]float64{-.040, -.0350, 0, .0042, .0014}, [5]float64{-.054, -.0330, 0, .0046, .0014},
			[5]float64{-.078, -.0470, 0, .0050, .0014}, [5]float64{-.096, -.0640, 0, .0036, .0013}),
		limb("trigger", "metal", [5]float64{.002, -.0260, 0, .0028, .0024},
			[5]float64{-.001, -.0340, 0, .0026, .0018}, [5]float64{.004, -.0430, 0, .0022, .0014}),
		limb("butt-cap", "polished-brass", [5]float64{-.1285, -.1060, 0, .0198, .0236},
			[5]float64{-.1315, -.1150, 0, .0194, .0232}, [5]float64{-.1335, -.1215, 0, .0130, .0160}),
	}
}
