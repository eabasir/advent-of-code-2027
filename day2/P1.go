package day2

import (
	"math"
	"os"
	"strconv"
	"strings"
)

func P1() {
	input, _ := os.ReadFile("day2/input.txt")

	rows := strings.Split(string(input), "\n")

	checksum := 0

	for _, row := range rows {
		cells := strings.Split(row, "\t") // use " " for example.txt
		min, max := int(math.Inf(1)), 0
		for _, cell := range cells {
			num, _ := strconv.Atoi(cell)
			if num < min {
				min = num
			}
			if num > max {
				max = num
			}
		}
		checksum += (max - min)

	}

	println(checksum)

}
