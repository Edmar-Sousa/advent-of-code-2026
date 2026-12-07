package main

import (
	"advant-of-code/utils"
	"fmt"
	"os"
)

type Entry struct {
	Value uint
	Count uint
}

func findThreeHaveLargeAndSmallFrequency(frequency *map[uint]uint) ([3]Entry, [3]Entry) {
	var large [3]Entry
	var small [3]Entry

	for value, count := range *frequency {

		if count > large[0].Count {
			large[2] = large[1]
			large[1] = large[0]
			large[0] = Entry{Value: value, Count: count}
		} else if count > large[1].Count {
			large[2] = large[1]
			large[1] = Entry{Value: value, Count: count}
		} else if count > large[2].Count {
			large[2] = Entry{Value: value, Count: count}
		}

		if small[0] == (Entry{}) {
			small[0] = Entry{Value: value, Count: count}
			small[1] = Entry{Value: value, Count: count}
			small[2] = Entry{Value: value, Count: count}
		}

		if count < small[0].Count {
			small[2] = small[1]
			small[1] = small[0]
			small[0] = Entry{Value: value, Count: count}
		} else if count < small[1].Count {
			small[2] = small[1]
			small[1] = Entry{Value: value, Count: count}
		} else if count < small[2].Count {
			small[2] = Entry{Value: value, Count: count}
		}
	}

	return large, small
}

func main() {
	var filePath string = "inputs/day-one.txt"

	fileHandler, err := os.Open(filePath)

	if err != nil {
		fmt.Println("Error to open file")
		return
	}

	defer fileHandler.Close()

	next := utils.ReadBuffer(1024, fileHandler)
	frequency := make(map[uint]uint)

	for {
		buffer, err := next()

		if err != nil {
			fmt.Println(err)
			break
		}

		for i := range buffer {
			frequency[buffer[i]] += 1
		}

	}

	threeLargeFrequency, threeSmallFrequency := findThreeHaveLargeAndSmallFrequency(&frequency)

	fmt.Printf("Part One: %d\n", threeLargeFrequency[0].Value*threeLargeFrequency[1].Value*threeLargeFrequency[2].Value)
	fmt.Printf("Part Two: %d\n", threeSmallFrequency[0].Value*threeSmallFrequency[1].Value*threeSmallFrequency[2].Value)

}
