package lasagnamaster

// TODO: define the 'PreparationTime()' function
func PreparationTime(layers []string, prepTimePerLayer int) int {
	l := len(layers)
	if prepTimePerLayer == 0 {
		return l * 2
	}
	return l * prepTimePerLayer
}

// TODO: define the 'Quantities()' function
func Quantities(layers []string) (int, float64){
	var noodles int
	var sauce float64
	for i := 0; i < len(layers); i++ {
		if layers[i] == "noodles" {
			noodles += 50
		}
		if layers[i] == "sauce" {
			sauce += 0.2
		}
	}
	return noodles, sauce
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendList, myList []string) {
	myList[len(myList)-1] = friendList[len(friendList)-1]
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(twoPortionsAmounts []float64, numPortions int) []float64 {
	if len(twoPortionsAmounts) <= 0 {
		return []float64{}
	}
	scale := float64(numPortions) / 2
	scaledAmounts := make([]float64, len(twoPortionsAmounts))
	for i := 0; i < len(twoPortionsAmounts); i++ {
		scaledAmounts[i] = twoPortionsAmounts[i] * scale
	}
	return scaledAmounts
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
