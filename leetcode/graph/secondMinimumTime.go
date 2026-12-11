/*
*

  - 2045. Second Minimum Time to Reach Destination

    A city is represented as a bi-directional connected graph with n vertices
    where each vertex is labeled from 1 to n (inclusive). The edges in the graph
    are represented as a 2D integer array edges, where each edges[i] = [ui, vi]
    denotes a bi-directional edge between vertex ui and vertex vi. Every vertex pair
    is connected by at most one edge, and no vertex has an edge to itself.
    The time taken to traverse any edge is time minutes.

Each vertex has a traffic signal which changes its color from green to red and
vice versa every change minutes. All signals change at the same time. You can
enter a vertex at any time, but can leave a vertex only when the signal is green.
You cannot wait at a vertex if the signal is green.

The second minimum value is defined as the smallest value strictly larger than the minimum value.

For example the second minimum value of [2, 3, 4] is 3, and the second minimum value of [2, 2, 4] is 4.
Given n, edges, time, and change, return the second minimum time it will take to go from vertex 1 to vertex n.

Notes:

You can go through any vertex any number of times, including 1 and n.
You can assume that when the journey starts, all signals have just turned green.
*/
package graph

import (
	"container/heap"
	"math"
)

// Item represents a state in the priority queue:{node, timeTaken}
type Item struct {
    node int
    timeTaken int
}

// MinHeap implements heap.Interface for Item, ordered by timeTaken ascending
type MinHeap []Item
func (h MinHeap) Len() int {
    return len(h)
}
func (h MinHeap) Less(i, j int) bool {
    return h[i].timeTaken < h[j].timeTaken
}
func (h MinHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}
func (h *MinHeap) Push(x any) {
    *h = append(*h, x.(Item))
}
func (h *MinHeap) Pop() any {
    old := *h
    n := len(old)
    item := old[n - 1]
    *h = old[:n-1]
    return item
}

func secondMinimum(n int, edges [][]int, time int, change int) int {
    // 1. Build adjacency list using slices of slices
    adj := make([][]int, n + 1)
    for _, edge := range edges {
        a, b := edge[0], edge[1]
        adj[a] = append(adj[a], b)
        adj[b] = append(adj[b], a)
    }

    // 2. Initialize distance and frequency slices
    dist1 := make([]int, n + 1)
    dist2 := make([]int, n + 1)
    freq := make([]int, n + 1)
    for i := 1; i <= n; i++ {
        dist1[i] = math.MaxInt
        dist2[i] = math.MaxInt
    }

    // 3. Initialize Min-Heap priority queue
    pq := &MinHeap{{node: 1, timeTaken: 0}}
    heap.Init(pq)
    dist1[1] = 0

    for pq.Len() > 0 {
        curr := heap.Pop(pq).(Item)
        node := curr.node
        timeTaken := curr.timeTaken
        freq[node]++

        // Second time reaching destination n gives the second minimum time
        if freq[node] == 2 && node == n {
            return timeTaken
        }

        // Wait if the current signal is red
        if (timeTaken / change) % 2 == 1 {
            timeTaken = change * (timeTaken/change + 1) + time
        } else {
            timeTaken += time
        }

        for _, neighbor := range adj[node] {
            if freq[neighbor] == 2 {
                continue
            }
            if dist1[neighbor] > timeTaken {
                dist2[neighbor] = dist1[neighbor]
                dist1[neighbor] = timeTaken
                heap.Push(pq, Item{node: neighbor, timeTaken: timeTaken})
            } else if dist2[neighbor] > timeTaken && dist1[neighbor] != timeTaken {
                dist2[neighbor] = timeTaken
                heap.Push(pq, Item{node: neighbor, timeTaken: timeTaken})
            }
        }
    }
    return 0
}