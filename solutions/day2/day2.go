package day2

import (
	"fmt"
	"llauderesv/advent-of-code-2026/utils"
	"strconv"
	"strings"
)

func getInput() []string {
	i := utils.Inputs("day2.txt")
	return strings.Split(i, "")
}

func PartOne() string {
	input := getInput()
	waypoint := []string{"r", "o", "y", "g", "b", "v"}
	var distance int
	for _, v := range input {
		c := distance
		for {
			if waypoint[(c+1)%len(waypoint)] == v {
				distance = c + 1
				fmt.Printf("Distance: %d\n", c+1)
				break
			}

			c += 1
		}
	}

	return strconv.Itoa(distance)
}

func PartTwo() string {
	input := getInput()
	waypoint := []string{"r", "o", "y", "g", "b", "v"}

	frequency := make(map[string]int)

	for _, v := range input {
		frequency[v]++
	}

	distance := 0
	remaining := len(input)

	for remaining > 0 {
		s := len(waypoint)
		for offset := s; offset > 0; offset-- {
			index := (distance + offset) % s
			target := waypoint[index]
			if frequency[target] > 0 { // There's a found target
				frequency[target]--
				distance += offset
				remaining--
				break
			}
		}
	}

	return strconv.Itoa(distance)
}
