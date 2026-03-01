package main

import (
	"fmt"
	"math"
)

func main() {
	// Satellite parameters
	numSatellites := 10
	speed := 7.5       // arbitrary units
	orbitRadius := 10.0
	timePeriod := 1.0  // seconds per step
	numSteps := 10     // number of simulation steps

	fmt.Println("Starting satellite simulation with", numSatellites, "satellites")

	for i := 0; i < numSatellites; i++ {
		angle := 2 * math.Pi * float64(i) / float64(numSatellites) // starting angle for this satellite
		fmt.Printf("Satellite %d positions:\n", i)

		for step := 0; step < numSteps; step++ {
			// update angle
			angle += speed * timePeriod / orbitRadius
			if angle > 2*math.Pi {
				angle -= 2 * math.Pi
			}

			// calculate position
			x := orbitRadius * math.Cos(angle)
			y := orbitRadius * math.Sin(angle)

			fmt.Printf("  Step %d: x=%.2f, y=%.2f\n", step, x, y)
		}
	}
	fmt.Println("Simulation finished")
}
