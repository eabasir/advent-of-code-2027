package day1

import (
	"os"
	"strconv"
)

func P1() {
	input, _ := os.ReadFile("day1/input.txt")

	sum := 0

	inputRunes := []rune(string(input))
	for i, r := range inputRunes {
		if i > 0 {
			if r == inputRunes[i-1] {
				d, _ := strconv.Atoi(string(r))
				sum += d
			}
		}
	}
	println()
	if inputRunes[0] == inputRunes[len(inputRunes)-1] {
		start, _ := strconv.Atoi(string(inputRunes[0]))
		sum += start
	}

	println(sum)

}
