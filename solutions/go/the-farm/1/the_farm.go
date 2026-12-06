package thefarm

import (
	"fmt"
	"errors"
)

// TODO: define the 'DivideFood' function
func DivideFood(fc FodderCalculator, numCows int) (float64, error) {
	totalFodder, err := fc.FodderAmount(numCows)
	if err != nil {
		return 0, err
	}
	factor, err := fc.FatteningFactor()
	if err != nil {
		return 0, err
	}
	fpc := totalFodder * factor / float64(numCows)
	return fpc, nil
}

// TODO: define the 'ValidateInputAndDivideFood' function
func ValidateInputAndDivideFood(fc FodderCalculator, numCows int) (float64, error) {
	if numCows <= 0 {
		return 0, errors.New("invalid number of cows")
	}
	result, err := DivideFood(fc, numCows)
	if err != nil {
		return 0, err
	}
	return result, nil
}

// TODO: define the 'ValidateNumberOfCows' function
type InvalidCowsError struct {
	numCows int
	message string
}

func (ice *InvalidCowsError) Error() string {
	return fmt.Sprintf("%d cows are invalid: %v", ice.numCows, ice.message)
}

func ValidateNumberOfCows(numCows int) error {
	if numCows < 0 {
		return &InvalidCowsError{
			numCows: numCows,
			message: "there are no negative cows",
		}
	} else if numCows == 0 {
		return &InvalidCowsError{
			numCows: numCows,
			message: "no cows don't need food",
		}
	} else {
		return nil
	}
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
