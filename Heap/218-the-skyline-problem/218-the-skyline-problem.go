package main

import (
	"container/heap"
	"fmt"
	"reflect"
	"sort"
)

// Building represents an active building in the heap.
type Building struct {
	height int
	right  int
}

// MaxHeap implements a max heap based on building height.
type MaxHeap []Building

func (h MaxHeap) Len() int {
	return len(h)
}

func (h MaxHeap) Less(i, j int) bool {
	if h[i].height == h[j].height {
		return h[i].right > h[j].right
	}

	return h[i].height > h[j].height
}

func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxHeap) Push(value interface{}) {
	*h = append(*h, value.(Building))
}

func (h *MaxHeap) Pop() interface{} {
	old := *h
	n := len(old)

	value := old[n-1]
	*h = old[:n-1]

	return value
}

// getSkyline returns the skyline formed by all buildings.
func getSkyline(buildings [][]int) [][]int {
	// Event: {x, height, right}
	type Event struct {
		x      int
		height int
		right  int
	}

	events := make([]Event, 0, len(buildings)*2)

	// Create building start and end events.
	for _, building := range buildings {

		left := building[0]
		right := building[1]
		height := building[2]

		events = append(events, Event{left, -height, right})
		events = append(events, Event{right, 0, 0})
	}

	// Sort events by x-coordinate and height.
	sort.Slice(events, func(i, j int) bool {
		if events[i].x != events[j].x {
			return events[i].x < events[j].x
		}

		return events[i].height < events[j].height
	})

	// Initialize max heap.
	pq := &MaxHeap{
		{height: 0, right: int(^uint(0) >> 1)},
	}

	heap.Init(pq)

	result := make([][]int, 0)

	// Process all events.
	for _, event := range events {

		x := event.x
		height := event.height
		right := event.right

		// Building starts.
		if height < 0 {
			heap.Push(pq, Building{
				height: -height,
				right:  right,
			})
		}

		// Remove expired buildings.
		for pq.Len() > 0 && (*pq)[0].right <= x {
			heap.Pop(pq)
		}

		// Current maximum height.
		currentHeight := (*pq)[0].height

		// Add key point if height changes.
		if len(result) == 0 ||
			result[len(result)-1][1] != currentHeight {

			result = append(result, []int{x, currentHeight})
		}
	}

	return result
}

func main() {
	// Example 1
	buildings1 := [][]int{
		{2, 9, 10},
		{3, 7, 15},
		{5, 12, 12},
		{15, 20, 10},
		{19, 24, 8},
	}

	expected1 := [][]int{
		{2, 10},
		{3, 15},
		{7, 12},
		{12, 0},
		{15, 10},
		{20, 8},
		{24, 0},
	}

	result1 := getSkyline(buildings1)

	fmt.Println("Example 1:")
	fmt.Println("Output:  ", result1)
	fmt.Println("Expected:", expected1)
	fmt.Println("Status:  ", map[bool]string{
		true:  "PASSED",
		false: "FAILED",
	}[reflect.DeepEqual(result1, expected1)])

	fmt.Println()

	// Example 2
	buildings2 := [][]int{
		{0, 2, 3},
		{2, 5, 3},
	}

	expected2 := [][]int{
		{0, 3},
		{5, 0},
	}

	result2 := getSkyline(buildings2)

	fmt.Println("Example 2:")
	fmt.Println("Output:  ", result2)
	fmt.Println("Expected:", expected2)
	fmt.Println("Status:  ", map[bool]string{
		true:  "PASSED",
		false: "FAILED",
	}[reflect.DeepEqual(result2, expected2)])
}
