package main

// This is an implementation of the Monty Hall problem in Go. The Monty Hall problem is a probability puzzle based on a game show scenario where a contestant is asked to choose one of three doors, behind one of which is a car (the prize) and behind the other two are goats. After the contestant makes their choice, the host, who knows what's behind the doors, opens one of the remaining doors to reveal a goat. The contestant is then given the option to stick with their original choice or switch
// to the other unopened door. The question is whether switching increases the chances of winning the car.

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	const numTrials = 10_000_000 // Bumped up to show performance difference
	var switchWins int

	// Initialize a local, un-locked PRNG source for speed
	src := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(src)

	for range numTrials {
		carDoor := rng.Intn(3)
		initialChoice := rng.Intn(3)

		// Deterministic evaluation without any guess-and-check loops
		if initialChoice == carDoor {
			// If you initially chose the car, switching guarantees a LOSS.
			// The host will open one goat door, leaving the other goat door.
			continue
		} else {
			// If you initially chose a goat, the host MUST reveal the other goat.
			// The remaining closed door is guaranteed to be the car.
			// Switching guarantees a WIN.
			switchWins++
		}
	}

	stayWins := numTrials - switchWins

	fmt.Printf("After %d trials:\n", numTrials)
	fmt.Printf("Wins by switching: %d (%.2f%%)\n", switchWins, float64(switchWins)/numTrials*100)
	fmt.Printf("Wins by staying:   %d (%.2f%%)\n", stayWins, float64(stayWins)/numTrials*100)
}
