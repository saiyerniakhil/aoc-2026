package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type Node struct {
	Key int64
	Val int64
}

// min and max heaps give us top 3/least 3 easily
type MinHeap []*Node

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i].Val < h[j].Val
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
	item := x.(*Node)
	*h = append(*h, item)
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Val = -1
	*h = old[0 : n-1]
	return item
}

func (h *MinHeap) PopTidy() Node {
	return *heap.Pop(h).(*Node)
}

type MaxHeap []*Node

func (h MaxHeap) Len() int {
	return len(h)
}

func (h MaxHeap) Less(i, j int) bool {
	return h[i].Val > h[j].Val
}

func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxHeap) Push(x any) {
	item := x.(*Node)
	*h = append(*h, item)
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Val = -1
	*h = old[0 : n-1]
	return item
}

func (h *MaxHeap) PopTidy() Node {
	return *heap.Pop(h).(*Node)
}

func readFileToMap(file string) (minh MinHeap, maxh MaxHeap) {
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

	countMinHeap := make(MinHeap, len(counts))
	countMaxHeap := make(MaxHeap, len(counts))
	i := 0
	for key, val := range counts {
		countMinHeap[i] = &Node{
			Key: key,
			Val: val,
		}
		countMaxHeap[i] = &Node{
			Key: key,
			Val: val,
		}
		i++
	}

	heap.Init(&countMinHeap)
	heap.Init(&countMaxHeap)
	return countMinHeap, countMaxHeap
}

func main() {
	files := []string{"sample.txt", "input.txt"}
	for _, i := range files {
		fmt.Printf("\n[%s]\n", i)
		fmt.Println("=======")
		minh, maxh := readFileToMap(i)

		fmt.Println("highest: ", (maxh.PopTidy().Key)*(maxh.PopTidy().Key)*(maxh.PopTidy().Key))

		fmt.Println("least: ", (minh.PopTidy().Key)*(minh.PopTidy().Key)*(minh.PopTidy().Key))
	}

}
