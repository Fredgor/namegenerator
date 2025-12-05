package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
)

func main() {
	f, err := os.Open("names.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	names := make([]string, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		names = append(names, line)
	}

	n := rand.IntN(len(names) - 1)
	m := rand.IntN(len(names) - 1)

	for {
		if n != m {
			break
		}
		m = rand.IntN(len(names) - 1)
	}

	fmt.Printf("%s_%s\n", names[n], names[m])
}
