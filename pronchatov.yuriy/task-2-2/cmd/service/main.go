package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
)

type ratingHeap []int

func (h *ratingHeap) Len() int           { return len(*h) }
func (h *ratingHeap) Less(i, j int) bool { return (*h)[i] > (*h)[j] }
func (h *ratingHeap) Swap(i, j int)      { (*h)[i], (*h)[j] = (*h)[j], (*h)[i] }

func (h *ratingHeap) Push(value any) {
	rating, ok := value.(int)
	if !ok {
		panic("rating must be an integer")
	}

	*h = append(*h, rating)
}

func (h *ratingHeap) Pop() any {
	last := len(*h) - 1
	rating := (*h)[last]
	*h = (*h)[:last]

	return rating
}

func main() {
	input := bufio.NewReader(os.Stdin)

	var count int
	if _, err := fmt.Fscan(input, &count); err != nil || count < 1 {
		return
	}

	ratings := make(ratingHeap, count)
	for i := range ratings {
		if _, err := fmt.Fscan(input, &ratings[i]); err != nil {
			return
		}
	}

	var rank int
	if _, err := fmt.Fscan(input, &rank); err != nil || rank < 1 || rank > count {
		return
	}

	heap.Init(&ratings)

	for place := 1; place < rank; place++ {
		heap.Pop(&ratings)
	}

	fmt.Println(ratings[0])
}
