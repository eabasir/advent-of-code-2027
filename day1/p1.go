package day1

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type crate struct {
	id   string
	reps int
}

var top [3]crate

func P1() {

	f, err := os.Open("day1/input.txt")

	if err != nil {
		panic(err)
	}
	defer f.Close()

	r := bufio.NewReader(f)

	m := make(map[string]int)

	for {
		l, _, err := r.ReadLine()
		if err != nil {
			ans := 1
			for _, t := range top {
				d, _ := strconv.Atoi(t.id)
				ans *= d
			}

			fmt.Println(ans)
			os.Exit(0)
		}
		id := string(l)

		val, _ := m[id]
		newVal := val + 1
		m[id] = newVal

		c := crate{
			id:   id,
			reps: newVal,
		}

		updateTop(c)
	}

}

func updateTop(c crate) {

	for i := len(top) - 1; i >= 0; i-- {
		t := top[i]
		if t.reps < c.reps {
			top[i] = c
			if i > 0 {
				top[i-1] = t
			}
			return
		}
	}
}
