package graph

import (
	"fmt"
	"reflect"
	"testing"
)

// TestFindOrder uses table-driven tests to validate various course scheduling scenarios.
func TestFindOrder(t *testing.T) {
	tests := []struct {
		name          string
		numCourses    int
		prerequisites [][]int
		// Since topological sorts can have multiple valid answers,
		// we use a slice of valid options or a custom validation function.
		wantValid     [][]int 
		wantEmpty     bool
	}{
		{
			name:          "Simple linear dependency",
			numCourses:    2,
			prerequisites: [][]int{{1, 0}}, // Course 1 depends on 0
			wantValid:     [][]int{{0, 1}},
			wantEmpty:     false,
		},
		{
			name:          "Multiple valid topological orders",
			numCourses:    4,
			prerequisites: [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}},
			wantValid:     [][]int{{0, 1, 2, 3}, {0, 2, 1, 3}},
			wantEmpty:     false,
		},
		{
			name:          "Impossible schedule due to a cyclic dependency",
			numCourses:    2,
			prerequisites: [][]int{{1, 0}, {0, 1}}, // 1 depends on 0, 0 depends on 1
			wantValid:     nil,
			wantEmpty:     true,
		},
		{
			name:          "Single course with no prerequisites",
			numCourses:    1,
			prerequisites: [][]int{},
			wantValid:     [][]int{{0}},
			wantEmpty:     false,
		},
		{
			name:          "Multiple independent courses",
			numCourses:    3,
			prerequisites: [][]int{},
			// Any permutation of [0, 1, 2] is technically valid.
			wantValid:     [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}},
			wantEmpty:     false,
		},
		{
			name:          "Complex cycle within a subset of courses",
			numCourses:    4,
			prerequisites: [][]int{{1, 0}, {2, 1}, {3, 2}, {1, 3}}, // Cycle: 1 -> 2 -> 3 -> 1
			wantValid:     nil,
			wantEmpty:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findOrderTopologicalOrderKahn(tt.numCourses, tt.prerequisites)

			if tt.wantEmpty {
				if len(got) != 0 {
					t.Errorf("findOrder() = %v; want empty slice due to cycle", got)
				}
				return
			}

			// Verify the output matches one of the acceptable valid orders
			isValid := false
			for _, validOrder := range tt.wantValid {
				if reflect.DeepEqual(got, validOrder) {
					isValid = true
					break
				}
			}

			if !isValid {
				t.Errorf("findOrder() = %v; is not a valid topological sort. Expected one of: %v", got, tt.wantValid)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findOrderTopologicalOrderR(tt.numCourses, tt.prerequisites)

			if tt.wantEmpty {
				if len(got) != 0 {
					t.Errorf("findOrder() = %v; want empty slice due to cycle", got)
				}
				return
			}

			// Verify the output matches one of the acceptable valid orders
			isValid := false
			for _, validOrder := range tt.wantValid {
				if reflect.DeepEqual(got, validOrder) {
					isValid = true
					break
				}
			}

			if !isValid {
				t.Errorf("findOrder() = %v; is not a valid topological sort. Expected one of: %v", got, tt.wantValid)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findOrderR(tt.numCourses, tt.prerequisites)

			if tt.wantEmpty {
				if len(got) != 0 {
					t.Errorf("findOrder() = %v; want empty slice due to cycle", got)
				}
				return
			}

			// Verify the output matches one of the acceptable valid orders
			isValid := false
			for _, validOrder := range tt.wantValid {
				if reflect.DeepEqual(got, validOrder) {
					isValid = true
					break
				}
			}

			if !isValid {
				t.Errorf("findOrder() = %v; is not a valid topological sort. Expected one of: %v", got, tt.wantValid)
			}
		})
	}
}

// TestQueue Unit tests your custom queue implementation to ensure components behave properly.
func TestQueue(t *testing.T) {
	q := Queue[int]{}

	if !q.IsEmpty() {
		t.Error("New queue should be empty")
	}

	q.Enqueue(10)
	q.Enqueue(20)

	if q.Size() != 2 {
		t.Errorf("Expected queue size 2, got %d", q.Size())
	}

	val, ok := q.Peek()
	if !ok || val != 10 {
		t.Errorf("Peek structural failure: got %d, %t", val, ok)
	}

	val, ok = q.Dequeue()
	if !ok || val != 10 {
		t.Errorf("First dequeue failed: got %d", val)
	}

	val, ok = q.Dequeue()
	if !ok || val != 20 {
		t.Errorf("Second dequeue failed: got %d", val)
	}

	if !q.IsEmpty() {
		t.Error("Queue should be empty after dequeuing all elements")
	}
}

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name         string
		numCourses   int
		prerequisites [][]int
		want         bool
	}{
		{
			name:         "Simple Valid Path",
			numCourses:   2,
			prerequisites: [][]int{{1, 0}}, // To take course 1, you must finish 0 first.
			want:         true,
		},
		{
			name:         "Simple Direct Cycle",
			numCourses:   2,
			prerequisites: [][]int{{1, 0}, {0, 1}}, // 0 depends on 1, and 1 depends on 0.
			want:         false,
		},
		{
			name:         "No Prerequisites (Independent Courses)",
			numCourses:   3,
			prerequisites: [][]int{},
			want:         true,
		},
		{
			name:         "Long Valid Chain",
			numCourses:   4,
			prerequisites: [][]int{{1, 0}, {2, 1}, {3, 2}}, // 0 -> 1 -> 2 -> 3
			want:         true,
		},
		{
			name:         "Indirect Long Cycle",
			numCourses:   4,
			prerequisites: [][]int{{1, 0}, {2, 1}, {3, 2}, {0, 3}}, // 0 -> 1 -> 2 -> 3 -> 0
			want:         false,
		},
		{
			name:         "Disconnected Valid Subgraphs",
			numCourses:   5,
			prerequisites: [][]int{{1, 0}, {3, 2}}, // Two distinct independent pairs, plus course 4 completely alone
			want:         true,
		},
		{
			name:         "Self Cycle Loop",
			numCourses:   1,
			prerequisites: [][]int{{0, 0}}, // Course depends on itself
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canFinish(tt.numCourses, tt.prerequisites)
			if got != tt.want {
				t.Errorf("canFinish() = %v, want %v for prerequisites %v", got, tt.want, tt.prerequisites)
			}
		})
	}
}

func TestValidTree(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		expected bool
	}{
		{
			name:     "Standard Valid Tree",
			n:        5,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}},
			expected: true,
		},
		{
			name:     "Graph with Cycle",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}},
			expected: false,
		},
		{
			name:     "Disconnected Components (Correct Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}, {0, 1}}, // Contains a duplicate edge / multi-graph cycle
			expected: false,
		},
		{
			name:     "Disconnected Forest (Wrong Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}},
			expected: false,
		},
		{
			name:     "Single Node (Trivial Tree)",
			n:        1,
			edges:    [][]int{},
			expected: true,
		},
		{
			name:     "Two Disconnected Nodes",
			n:        2,
			edges:    [][]int{},
			expected: false,
		},
		{
			name:     "Linear Path (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}},
			expected: true,
		},
		{
			name:     "Star Graph (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}},
			expected: true,
		},
	}
	fmt.Print("Testing validTree() --> \n")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := validTree(tt.n, tt.edges)
			if actual != tt.expected {
				t.Errorf("validTree(%d, %v) = %v; want %v", tt.n, tt.edges, actual, tt.expected)
			}
		})
	}
	fmt.Print("<--DONE\n")
}

func TestValidTreeUsingStack(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		expected bool
	}{
		{
			name:     "Standard Valid Tree",
			n:        5,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}},
			expected: true,
		},
		{
			name:     "Graph with Cycle",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}},
			expected: false,
		},
		{
			name:     "Disconnected Components (Correct Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}, {0, 1}}, // Contains a duplicate edge / multi-graph cycle
			expected: false,
		},
		{
			name:     "Disconnected Forest (Wrong Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}},
			expected: false,
		},
		{
			name:     "Single Node (Trivial Tree)",
			n:        1,
			edges:    [][]int{},
			expected: true,
		},
		{
			name:     "Two Disconnected Nodes",
			n:        2,
			edges:    [][]int{},
			expected: false,
		},
		{
			name:     "Linear Path (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}},
			expected: true,
		},
		{
			name:     "Star Graph (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}},
			expected: true,
		},
	}

	fmt.Print("Testing validTreeUsingStack() --> \n")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := validTreeUsingStack(tt.n, tt.edges)
			if actual != tt.expected {
				t.Errorf("validTree(%d, %v) = %v; want %v", tt.n, tt.edges, actual, tt.expected)
			}
		})
	}
	fmt.Print("<--DONE\n")
}

func TestValidTreeBfs(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		expected bool
	}{
		{
			name:     "Standard Valid Tree",
			n:        5,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}},
			expected: true,
		},
		{
			name:     "Graph with Cycle",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}},
			expected: false,
		},
		{
			name:     "Disconnected Components (Correct Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}, {0, 1}}, // Contains a duplicate edge / multi-graph cycle
			expected: false,
		},
		{
			name:     "Disconnected Forest (Wrong Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}},
			expected: false,
		},
		{
			name:     "Single Node (Trivial Tree)",
			n:        1,
			edges:    [][]int{},
			expected: true,
		},
		{
			name:     "Two Disconnected Nodes",
			n:        2,
			edges:    [][]int{},
			expected: false,
		},
		{
			name:     "Linear Path (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}},
			expected: true,
		},
		{
			name:     "Star Graph (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}},
			expected: true,
		},
	}

	fmt.Print("Testing validTreeUsingStack() --> \n")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := validTreeBfs(tt.n, tt.edges)
			if actual != tt.expected {
				t.Errorf("validTree(%d, %v) = %v; want %v", tt.n, tt.edges, actual, tt.expected)
			}
		})
	}
	fmt.Print("<--DONE\n")
}

func TestValidTreeUsingDisjointSet(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		expected bool
	}{
		{
			name:     "Standard Valid Tree",
			n:        5,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}},
			expected: true,
		},
		{
			name:     "Graph with Cycle",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}},
			expected: false,
		},
		{
			name:     "Disconnected Components (Correct Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}, {0, 1}}, // Contains a duplicate edge / multi-graph cycle
			expected: false,
		},
		{
			name:     "Disconnected Forest (Wrong Edge Count)",
			n:        4,
			edges:    [][]int{{0, 1}, {2, 3}},
			expected: false,
		},
		{
			name:     "Single Node (Trivial Tree)",
			n:        1,
			edges:    [][]int{},
			expected: true,
		},
		{
			name:     "Two Disconnected Nodes",
			n:        2,
			edges:    [][]int{},
			expected: false,
		},
		{
			name:     "Linear Path (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}},
			expected: true,
		},
		{
			name:     "Star Graph (Valid Tree)",
			n:        4,
			edges:    [][]int{{0, 1}, {0, 2}, {0, 3}},
			expected: true,
		},
	}

	fmt.Print("Testing validTreeUsingStack() --> \n")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := validTreeDS(tt.n, tt.edges)
			if actual != tt.expected {
				t.Errorf("validTree(%d, %v) = %v; want %v", tt.n, tt.edges, actual, tt.expected)
			}
		})
	}
	fmt.Print("<--DONE\n")
}

func TestCountComponents(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		expected int
	}{
		{
			name:     "Standard two components",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {3, 4}},
			expected: 2,
		},
		{
			name:     "Single fully connected component",
			n:        5,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}},
			expected: 1,
		},
		{
			name:     "No edges (all isolated nodes)",
			n:        4,
			edges:    [][]int{},
			expected: 4,
		},
		{
			name:     "Single node graph",
			n:        1,
			edges:    [][]int{},
			expected: 1,
		},
		{
			name:     "Empty graph (0 nodes)",
			n:        0,
			edges:    [][]int{},
			expected: 0,
		},
		{
			name:     "Graph with cycles and self-loops",
			n:        4,
			edges:    [][]int{{0, 1}, {1, 2}, {2, 0}, {3, 3}},
			expected: 2,
		},
	}

	/*
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countComponentsDfs(tt.n, tt.edges)
			if got != tt.expected {
				t.Errorf("countComponentsDfs(%d, %v) = %d; want %d",
					tt.n, tt.edges, got, tt.expected)
			}
		})
	}
	*/
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countComponentsDfs2(tt.n, tt.edges)
			if got != tt.expected {
				t.Errorf("countComponentsDfs2(%d, %v) = %d; want %d",
					tt.n, tt.edges, got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countComponentsBfs(tt.n, tt.edges)
			if got != tt.expected {
				t.Errorf("countComponentsBfs(%d, %v) = %d; want %d",
					tt.n, tt.edges, got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countComponentsDisjointSet(tt.n, tt.edges)
			if got != tt.expected {
				t.Errorf("countComponentsDisjointSet(%d, %v) = %d; want %d",
					tt.n, tt.edges, got, tt.expected)
			}
		})
	}
}

func TestFindCheapestPrice(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		flights [][]int
		src     int
		dst     int
		k       int
		want    int
	}{
		{
			name:    "LeetCode Example 1 - Cheaper path with 1 stop",
			n:       4,
			flights: [][]int{{0, 1, 100}, {1, 2, 100}, {2, 0, 100}, {1, 3, 600}, {2, 3, 200}},
			src:     0,
			dst:     3,
			k:       1,
			want:    700, // 0 -> 1 -> 3 costs 700; 0 -> 1 -> 2 -> 3 costs 400 but takes 2 stops
		},
		{
			name:    "LeetCode Example 2 - Direct vs 1 stop",
			n:       3,
			flights: [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}},
			src:     0,
			dst:     2,
			k:       1,
			want:    200, // 0 -> 1 -> 2 costs 200 (1 stop <= k)
		},
		{
			name:    "LeetCode Example 3 - Direct flight only (k=0)",
			n:       3,
			flights: [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}},
			src:     0,
			dst:     2,
			k:       0,
			want:    500, // Must take direct flight 0 -> 2
		},
		{
			name:    "Unreachable destination",
			n:       4,
			flights: [][]int{{0, 1, 100}, {1, 2, 100}},
			src:     0,
			dst:     3,
			k:       2,
			want:    -1,
		},
		{
			name:    "Reachable but exceeds k stops",
			n:       4,
			flights: [][]int{{0, 1, 100}, {1, 2, 100}, {2, 3, 100}},
			src:     0,
			dst:     3,
			k:       1,
			want:    -1, // Requires 2 stops, only 1 allowed
		},
		{
			name:    "Dijkstra trap - Cheaper initial hop leads to dead end / expensive path",
			n:       4,
			flights: [][]int{{0, 1, 1}, {0, 2, 5}, {1, 2, 1}, {2, 3, 1}},
			src:     0,
			dst:     3,
			k:       1,
			want:    6, // 0 -> 1 -> 2 -> 3 is cheaper (3) but takes 2 stops; 0 -> 2 -> 3 takes 1 stop (6)
		},
		{
			name:    "Graph with cycle",
			n:       3,
			flights: [][]int{{0, 1, 100}, {1, 0, 100}, {1, 2, 200}},
			src:     0,
			dst:     2,
			k:       3,
			want:    300,
		},
		{
			name:    "No flights available",
			n:       3,
			flights: [][]int{},
			src:     0,
			dst:     2,
			k:       1,
			want:    -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findCheapestPriceBFS(tt.n, tt.flights, tt.src, tt.dst, tt.k)
			if got != tt.want {
				t.Errorf("findCheapestPrice() = %d, want %d", got, tt.want)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findCheapestPriceBFSI(tt.n, tt.flights, tt.src, tt.dst, tt.k)
			if got != tt.want {
				t.Errorf("findCheapestPrice() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNetworkDelayTime(t *testing.T) {
	tests := []struct {
		name     string
		times    [][]int
		n        int
		k        int
		expected int
	}{
		{
			name:     "LeetCode Example 1 - Standard Directed Graph",
			times:    [][]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}},
			n:        4,
			k:        2,
			expected: 2,
		},
		{
			name:     "LeetCode Example 2 - Simple Two Nodes",
			times:    [][]int{{1, 2, 1}},
			n:        2,
			k:        1,
			expected: 1,
		},
		{
			name:     "LeetCode Example 3 - Unreachable Node",
			times:    [][]int{{1, 2, 1}},
			n:        2,
			k:        2,
			expected: -1,
		},
		{
			name:     "Single Node Network",
			times:    [][]int{},
			n:        1,
			k:        1,
			expected: 0,
		},
		{
			name:     "Shorter Path Has More Hops (Tests Dijkstra Relaxation)",
			times:    [][]int{{1, 2, 10}, {1, 3, 2}, {3, 2, 3}},
			n:        3,
			k:        1,
			expected: 5, // Path 1->3->2 (cost 5) beats direct 1->2 (cost 10)
		},
		{
			name:     "Graph with Cycle",
			times:    [][]int{{1, 2, 1}, {2, 3, 2}, {3, 1, 1}, {3, 4, 3}},
			n:        4,
			k:        1,
			expected: 6,
		},
		{
			name:     "Zero Weight Edges",
			times:    [][]int{{1, 2, 0}, {2, 3, 0}, {3, 4, 5}},
			n:        4,
			k:        1,
			expected: 5,
		},
		{
			name:     "Disconnected Component",
			times:    [][]int{{1, 2, 1}, {3, 4, 1}},
			n:        4,
			k:        1,
			expected: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := networkDelayTime(tt.times, tt.n, tt.k)
			if actual != tt.expected {
				t.Errorf("networkDelayTime(%v, %d, %d) = %d; expected %d",
					tt.times, tt.n, tt.k, actual, tt.expected)
			}
		})
	}
}

func TestSecondMinimum(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		edges    [][]int
		time     int
		change   int
		expected int
	}{
		{
			name:     "LeetCode Example 1: Graph with red light wait",
			n:        5,
			edges:    [][]int{{1, 2}, {1, 3}, {1, 4}, {3, 4}, {4, 5}},
			time:     3,
			change:   5,
			expected: 13,
		},
		{
			name:     "LeetCode Example 2: Single edge back-and-forth",
			n:        2,
			edges:    [][]int{{1, 2}},
			time:     3,
			change:   2,
			expected: 11,
		},
		{
			name:     "Two nodes without hitting red light",
			n:        2,
			edges:    [][]int{{1, 2}},
			time:     1,
			change:   10,
			expected: 3, // 1 -> 2 (1m), 2 -> 1 (2m), 1 -> 2 (3m)
		},
		{
			name:     "Exact signal transition boundary (arrive right as it turns red)",
			n:        3,
			edges:    [][]int{{1, 2}, {2, 3}},
			time:     5,
			change:   5,
			expected: 35, // Fastest: 1->2 (5m, wait 5m) -> 3 (15m). Second: bounce 2->3->2->3 (30m)
		},
		{
			name:     "Diamond graph with equal shortest paths",
			n:        4,
			edges:    [][]int{{1, 2}, {1, 3}, {2, 4}, {3, 4}},
			time:     2,
			change:   5,
			expected: 12, // Both 1-2-4 and 1-3-4 take 4m; second min requires 4 edges -> 12m
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := secondMinimum(tc.n, tc.edges, tc.time, tc.change)
			if got != tc.expected {
				t.Errorf("secondMinimum(%d, %v, %d, %d) = %d; want %d",
					tc.n, tc.edges, tc.time, tc.change, got, tc.expected)
			}
		})
	}
}
