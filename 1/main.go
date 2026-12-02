package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func readFileToMap(file string) map[int64]int64 {
	counts := make(map[int64]int64)

	f, err := os.Open(file)
	if err != nil {
		fmt.Printf("read file: %w\n", err)
	}
	reader := bufio.NewScanner(f)
	for reader.Scan() {
		text := reader.Text()
		if text != "" {
			line, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				fmt.Printf("convert line %s to int: %w\n", text, err)
			}
			counts[line] = counts[line] + 1
		} else {
			fmt.Printf("invalid char: %s", text)
		}

	}
	return counts
}

func main() {
	files := []string{"sample.txt", "input.txt"}
	for _, i := range files {
		fmt.Println(i)
		fmt.Println("=======")
		counts := readFileToMap(i)
		keys := slices.Collect(maps.Keys(counts))
		slices.SortFunc(keys, func(a, b int64) int {
			// multiply with -1 for descending order
			return -1 * cmp.Compare(counts[a], counts[b])
		})
		top := 3
		highestProduct := 1
		for _, k1 := range keys {
			if top == 0 {
				break
			}
			fmt.Println(top, k1)
			highestProduct = highestProduct * int(k1)
			top--
		}
		fmt.Println("highest: ", highestProduct)
		least := 3
		keys = slices.Collect(maps.Keys(counts))
		slices.SortFunc(keys, func(a, b int64) int {
			return cmp.Compare(counts[a], counts[b])
		})
		leastProduct := 1
		for _, k2 := range keys {
			if least == 0 {
				break
			}
			fmt.Println(least, k2)
			leastProduct = leastProduct * int(k2)
			least--
		}
		fmt.Println("least: ", leastProduct)
	}

}
