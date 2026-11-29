package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

func buildMerlin(a *gadgetAssembly) {
	a.feet(.61, .22, 1.31)
	a.casing(gadgetAt(0, .17, -.02), gadgetCasting, .53, .36, 1.49, .08)
	a.casing(gadgetAt(0, .11, .02), gadgetBlack, .42, .15, 1.25, .045)
	a.axial(.47, gadgetCasting, [2]float64{0, -1.06}, [2]float64{.17, -1.06},
		[2]float64{.27, -.93}, [2]float64{.29, -.69}, [2]float64{0, -.67})
	a.axial(.47, gadgetHardware, [2]float64{0, -1.18}, [2]float64{.076, -1.18},
		[2]float64{.076, -1.06}, [2]float64{.127, -1.04}, [2]float64{0, -1.035})
	a.casing(gadgetAt(0, .33, .85), gadgetCasting, .58, .50, .49, .08)
	a.axial(.61, gadgetHardware, [2]float64{0, .97}, [2]float64{.19, .97},
		[2]float64{.19, 1.10}, [2]float64{.15, 1.14}, [2]float64{0, 1.14})
	a.casing(gadgetAt(0, .54, .05), gadgetBlack, .28, .19, 1.39, .031)
	a.rod(maths.V(0, .69, -.61), maths.V(0, .69, .75), .075, gadgetCasting)
	for bolt := range 10 {
		turn := fullTurn * float64(bolt) / 10
		x := .18 * math.Cos(turn)
		y := .47 + .18*math.Sin(turn)
		a.rod(maths.V(x, y, -.997), maths.V(x, y, -1.025), .013, gadgetHardware)
	}

	for _, side := range []float64{-1, 1} {
		pose := maths.NewSubspace(maths.V(side*.09, .39, -.04),
			maths.Rotation(maths.ZAxis, -side*30*maths.Degree), 1)
		a.casing(pose, gadgetCasting, .29, .57, 1.49, .044)
		cover := pose
		cover.Origin = pose.Out(maths.V(0, .55, 0))
		a.casing(cover, gadgetCover, .30, .11, 1.47, .044)
		for cylinder := range 6 {
			z := -.60 + .24*float64(cylinder)
			a.rod(pose.Out(maths.V(0, .64, z)), pose.Out(maths.V(0, .68, z)), .017, gadgetHardware)
			a.rod(pose.Out(maths.V(side*.108, .51, z+.048)),
				pose.Out(maths.V(side*.108, .56, z+.048)), .012, gadgetHardware)
			port := pose.Out(maths.V(side*.12, .37, z))
			elbow := port.Add(maths.V(side*.06, -.026, .035))
			a.rod(port, elbow, .043, gadgetExhaust)
			a.rod(elbow, elbow.Add(maths.V(side*.025, -.02, .12)), .039, gadgetExhaust)
		}
		a.rod(maths.V(side*.30, .43, -.64), maths.V(side*.30, .43, .66), .018, gadgetHardware)
	}
}

func buildDesmosedici(a *gadgetAssembly) {
	a.tint(gadgetCover, maths.RGB(.38, .27, .16))
	a.tint(gadgetCasting, maths.RGB(.28, .30, .31))
	a.feet(.39, .09, .42)
	a.casing(gadgetAt(0, .035, .06), gadgetBlack, .26, .14, .34, .044)
	a.casing(gadgetAt(0, .14, .07), gadgetCasting, .44, .25, .50, .055)
	for _, bank := range []float64{-1, 1} {
		// The transverse V uses a road-bike display pose, tilted forward.
		tilt := (bank*45 - 28) * maths.Degree
		pose := maths.NewSubspace(maths.V(0, .27, -.02), maths.Rotation(maths.XAxis, tilt), 1)
		a.casing(pose, gadgetCasting, .35, .255, .19, .035)
		cover := pose
		cover.Origin = pose.Out(maths.V(0, .25, 0))
		a.casing(cover, gadgetCover, .36, .071, .205, .028)
		for _, x := range []float64{-.094, .094} {
			from := pose.Out(maths.V(x, .245, -bank*.082))
			to := from.Add(maths.V(0, 0, -bank*.082))
			a.rod(from, to, .037, gadgetExhaust)
			a.rod(pose.Out(maths.V(x, .306, .048)),
				pose.Out(maths.V(x, .331, .048)), .010, gadgetHardware)
		}
	}
	a.rod(maths.V(.18, .22, .075), maths.V(.30, .22, .075), .142, gadgetCover)
	a.rod(maths.V(.29, .22, .075), maths.V(.326, .22, .075), .108, gadgetCasting)
	a.rod(maths.V(-.19, .24, .069), maths.V(-.30, .24, .069), .126, gadgetBlack)
	a.rod(maths.V(-.30, .24, .069), maths.V(-.34, .24, .069), .096, gadgetCover)
	for bolt := range 6 {
		angle := fullTurn * float64(bolt) / 6
		y := .22 + .126*math.Sin(angle)
		z := .075 + .126*math.Cos(angle)
		a.rod(maths.V(.294, y, z), maths.V(.313, y, z), .011, gadgetHardware)
	}
	for _, station := range []float64{-.062, .027, .116, .205} {
		a.casing(gadgetAt(0, .074, station), gadgetCasting, .27, .047, .019, .005)
	}
}

func buildDetroit(a *gadgetAssembly) {
	a.tint(gadgetCasting, maths.RGB(.12, .35, .28))
	a.tint(gadgetCover, maths.RGB(.15, .41, .32))
	a.feet(.72, .15, 1.36)
	a.casing(gadgetAt(0, .085, 0), gadgetBlack, .59, .25, 1.24, .074)
	a.casing(gadgetAt(0, .25, 0), gadgetCasting, .80, .40, 1.26, .067)
	a.casing(gadgetAt(0, .65, .03), gadgetCasting, .43, .28, .97, .047)
	a.casing(gadgetAt(0, .91, -.06), gadgetCover, .35, .17, .63, .038)
	for rib := range 5 {
		z := -.28 + float64(rib)*.11
		a.casing(gadgetAt(0, 1.051, z), gadgetCasting, .29, .044, .034, .009)
	}
	a.axial(.48, gadgetCasting, [2]float64{0, .55}, [2]float64{.34, .55},
		[2]float64{.355, .78}, [2]float64{.295, .84}, [2]float64{0, .84})
	a.axial(.46, gadgetBlack, [2]float64{0, -.82}, [2]float64{.18, -.82},
		[2]float64{.18, -.68}, [2]float64{0, -.68})
	for _, side := range []float64{-1, 1} {
		pose := maths.NewSubspace(maths.V(side*.12, .53, 0),
			maths.Rotation(maths.ZAxis, -side*30*maths.Degree), 1)
		a.casing(pose, gadgetCasting, .36, .30, 1.23, .046)
		cover := pose
		cover.Origin = pose.Out(maths.V(0, .29, 0))
		a.casing(cover, gadgetCover, .33, .11, 1.22, .038)
		a.rod(maths.V(side*.53, .61, -.47), maths.V(side*.53, .61, .58), .084, gadgetExhaust)
		for cylinder := range 4 {
			z := -.46 + .30*float64(cylinder)
			a.rod(pose.Out(maths.V(side*.16, .19, z)), maths.V(side*.54, .62, z), .058, gadgetExhaust)
			a.rod(pose.Out(maths.V(0, .39, z)), pose.Out(maths.V(0, .43, z)), .018, gadgetHardware)
			a.casing(gadgetAt(side*.40, .28, z), gadgetCasting, .06, .20, .043, .013)
		}
		a.rod(maths.V(side*.54, .61, .57), maths.V(side*.54, .80, .67), .075, gadgetExhaust)
	}
	a.rod(maths.V(-.27, .53, -.68), maths.V(-.27, .53, -.81), .098, gadgetHardware)
	a.rod(maths.V(.27, .60, -.66), maths.V(.27, .60, -.80), .100, gadgetBlack)
	for _, pulley := range []maths.Vec{maths.V(0, .46, -.813), maths.V(.27, .60, -.787)} {
		face := pulley.Add(maths.V(0, 0, -.016))
		a.rod(pulley, face, .052, gadgetCasting)
	}
}
