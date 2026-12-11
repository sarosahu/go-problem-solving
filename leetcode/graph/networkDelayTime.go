package graph

import (
	"container/heap"
	"math"
)

type NodeInfo struct {
    id int
    time int
}

// PriorityQueue holds fixed-size arrays of 3 integers.
type PriorityQueue []NodeInfo

func (pq PriorityQueue) Len() int { return len(pq) }

// Less defines the priority condition.
// Here, the array with the smaller 3rd element (index 2) gets higher priority.
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].time < pq[j].time
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

// Push adds an element to the heap (uses pointer receiver).
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(NodeInfo))
}

// Pop removes and returns the highest-priority element (uses pointer receiver).
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

/* Let V be the number of nodes (n) and E be the number of directed edges (len(times)).
 * Time : ElogV, Space: O(V+E)
 *
 * 
 */

func networkDelayTime(times [][]int, n int, k int) int {
    adj := make([][]NodeInfo, n)
    for _, info := range times {
        from, to, time := info[0], info[1], info[2]
        adj[from - 1] = append(adj[from - 1], NodeInfo{id: to - 1, time: time,})
    }

	pq := &PriorityQueue{
		{
			id: k - 1,
			time: 0,
		},
	}
	heap.Init(pq)
	distArr := make([]int, n)
	for i := range n {
		distArr[i] = math.MaxInt
	}
	distArr[k - 1] = 0
	for pq.Len() > 0 {
		curr := heap.Pop(pq).(NodeInfo)
		currId := curr.id
        if curr.time > distArr[currId] {
            continue
        }
		for _, edge := range adj[currId] {
			edgeId, edgeWeight := edge.id, edge.time
            newTimeDist := curr.time + edgeWeight

			if newTimeDist < distArr[edgeId] {
				distArr[edgeId] = newTimeDist
				heap.Push(pq, NodeInfo{
                    id: edgeId,
                    time: newTimeDist,
                })
			}
		}
	}
	minTime := -1
	for i := range n {
		minTime = max(minTime, distArr[i])
		if minTime == math.MaxInt {
			return -1
		}
	}
	return minTime
}
