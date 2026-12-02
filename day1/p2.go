package day1

import (
	"os"
	"strconv"
)

func P2() {
	input, _ := os.ReadFile("day1/input.txt")
	inputRunes := []rune(string(input))

	steps := len(inputRunes) / 2
	sum := 0

	for i, r := range inputRunes {
		next := i + steps
		if next > len(inputRunes)-1 {
			next -= len(inputRunes)
		}
		if r == inputRunes[next] {
			d, _ := strconv.Atoi(string(r))
			sum += d
		}

	}

	println(sum)

}
