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

	var top [3]Entry

	for value, count := range frequency {
		if count > top[0].Count {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = Entry{Value: value, Count: count}
		} else if count > top[1].Count {
			top[2] = top[1]
			top[1] = Entry{Value: value, Count: count}
		} else if count > top[2].Count {
			top[2] = Entry{Value: value, Count: count}
		}
	}

	fmt.Printf("%d\n", top[0].Value*top[1].Value*top[2].Value)

}
