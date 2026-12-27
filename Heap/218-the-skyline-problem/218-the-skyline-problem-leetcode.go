
import (
	"container/heap"
	"sort"
)

type Building struct {
	height int
	right  int
}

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

func getSkyline(buildings [][]int) [][]int {

	type Event struct {
		x      int
		height int
		right  int
	}

	events := make([]Event, 0, len(buildings)*2)

	for _, building := range buildings {

		left := building[0]
		right := building[1]
		height := building[2]

		events = append(events, Event{left, -height, right})
		events = append(events, Event{right, 0, 0})
	}

	sort.Slice(events, func(i, j int) bool {

		if events[i].x != events[j].x {
			return events[i].x < events[j].x
		}

		return events[i].height < events[j].height
	})

	pq := &MaxHeap{
		{height: 0, right: int(^uint(0) >> 1)},
	}

	heap.Init(pq)

	result := make([][]int, 0)

	for _, event := range events {

		x := event.x
		height := event.height
		right := event.right

		if height < 0 {
			heap.Push(pq, Building{
				height: -height,
				right:  right,
			})
		}

		for pq.Len() > 0 && (*pq)[0].right <= x {
			heap.Pop(pq)
		}

		currentHeight := (*pq)[0].height

		if len(result) == 0 ||
			result[len(result)-1][1] != currentHeight {

			result = append(result, []int{x, currentHeight})
		}
	}

	return result
}
