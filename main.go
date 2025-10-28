package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {

	file, error := os.Open("text.txt")
	if error != nil {
		fmt.Print("Failed to open the file")
		return
	}

	defer file.Close()

	byteArr := make([]byte, 8)

	currLine := ""

	for {
		n1, err := file.Read(byteArr)
		if err == io.EOF {
			break
		}
		part := string(byteArr[:n1])

		currLine = currLine + part

		parts := strings.Split(currLine, "\n")

		for _, p := range parts[:len(parts)-1] {
			fmt.Printf("read: %s\n", p)
		}
		currLine = parts[len(parts)-1]
	}
}
