package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
)

//go:embed input.txt
var data string

func main() {

	var nums []int
	for _, line := range strings.Fields(data) {
		var n int
		if _, err := fmt.Sscanf(line, "%d", &n); err != nil {
			log.Fatal(err)
		}
		nums = append(nums, n)
	}

	fmt.Println("part 1: ", part1(nums))
	fmt.Println("part 2: ", part2(nums))
}

func part1(nums []int) int {

	frequencies := make(map[int]int)
	for _, num := range nums {
		if _, ok := frequencies[num]; !ok {
			frequencies[num] = 1
		} else {
			frequencies[num] += 1
		}
	}

	largestID, secondLargestID, thirdLargestID := nums[0], nums[1], nums[2]
	for _, num := range nums {
		if num == largestID || num == secondLargestID || num == thirdLargestID {
			continue
		}
		if frequencies[num] > frequencies[largestID] {
			thirdLargestID = secondLargestID
			secondLargestID = largestID
			largestID = num
		} else if frequencies[num] > frequencies[secondLargestID] {
			thirdLargestID = secondLargestID
			secondLargestID = num
		} else if frequencies[num] > frequencies[thirdLargestID] {
			thirdLargestID = num
		}
	}

	return largestID * secondLargestID * thirdLargestID
}

func part2(nums []int) int {

	frequencies := make(map[int]int)
	for _, num := range nums {
		if _, ok := frequencies[num]; !ok {
			frequencies[num] = 1
		} else {
			frequencies[num] += 1
		}
	}

	lowestID, secondLowestID, thirdLowestID := nums[0], nums[1], nums[2]
	for _, num := range nums {
		if num == lowestID || num == secondLowestID || num == thirdLowestID {
			continue
		}

		if frequencies[num] < frequencies[lowestID] {
			thirdLowestID = secondLowestID
			secondLowestID = lowestID
			lowestID = num
		} else if frequencies[num] < frequencies[secondLowestID] {
			thirdLowestID = secondLowestID
			secondLowestID = num
		} else if frequencies[num] < frequencies[thirdLowestID] {
			thirdLowestID = num
		}
	}

	return lowestID * secondLowestID * thirdLowestID
}
