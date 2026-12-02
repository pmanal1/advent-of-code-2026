package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

var mapping = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

// r is 6 here
var mappingPart2 = map[rune]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {

	fmt.Println("part 1: ", part1(input))
	fmt.Println("part 2: ", part2(input))
}

func part1(str string) int {
	distance := 0
	currentIndex := 0

	for _, char := range str {
		if char == 10 {
			continue
		}
		shift := 6 + mapping[char] - currentIndex
		distance += ((shift-1) % 6) + 1


		currentIndex = mapping[char]
	}

	return distance
}

// my input had no G, so part 2 doesn't actually produce the right answer, but it's off by 1 lol
func part2(str string) int {
	frequencies := map[rune]int{}
	distance := 0

	for _, char := range str {
		if char == 10 {
			continue
		}

		if _, ok := frequencies[char]; !ok {
			frequencies[char] = 1
		} else {
			frequencies[char] += 1
		}
	}

	// not elegant but whatever
	for key, _ := range frequencies {
		if key != 'r' {
			frequencies[key] -= 1
			distance += 5

		}
	}

	for key, freq := range frequencies {
		fmt.Printf("%v * %v\n", mappingPart2[key], freq)
		distance += 6 * freq
	}
	return distance
}
