package utils

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

func ReadBuffer(size uint, fileHandler *os.File) func() ([]uint, error) {
	scanner := bufio.NewScanner(fileHandler)

	return func() ([]uint, error) {
		buffer := make([]uint, size)

		for i := range size {
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					return nil, err
				}

				if i == 0 {
					return nil, io.EOF
				}

				return buffer[:i], nil
			}

			value, err := strconv.ParseUint(scanner.Text(), 10, 64)

			if err != nil {
				return nil, fmt.Errorf("error to read integer: %w", err)
			}

			buffer[i] = uint(value)
		}

		return buffer, nil
	}

}
