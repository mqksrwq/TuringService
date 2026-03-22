package utils

import (
	"math/rand"
)

func generateNumberForModel() int {
	return rand.Intn(2)
}

func chooseModel(number int) string {
	if number == 0 {
		return "User"
	}
	return "AI"
}

func CreateModel() map[string]string {
	Player1 := chooseModel(generateNumberForModel())
	Player2 := chooseModel(generateNumberForModel())
	Judge := chooseModel(generateNumberForModel())

	response := map[string]string{
		"Player1": Player1,
		"Player2": Player2,
		"Judge":   Judge,
	}

	return response
}
