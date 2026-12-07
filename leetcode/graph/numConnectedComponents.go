/**
 *
 * 323. Number of Connected Components in an Undirected Graph
 *
 * You have a graph of n nodes. You are given an integer n and an array edges
 * where edges[i] = [ai, bi] indicates that there is an edge between ai and bi in the graph.
 *
 * Return the number of connected components in the graph.
 *
 * E.g. 1
 * 0 -- 1     3
 *      |     |
 *      2     4
 *
 * Input: n = 5, edges = [[0,1],[1,2],[3,4]]
 * Output: 2
 *
 * E.g. 2:
 *  * 0 -- 1     3
 *  *      |  /  |
 *  *      2     4
 *
 *  Input: n = 5, edges = [[0,1],[1,2],[2,3],[3,4]]
 * Output: 1
 *
 * Constraints:
 *
 * 1 <= n <= 2000
 * 1 <= edges.length <= 5000
 * edges[i].length == 2
 * 0 <= ai <= bi < n
 * ai != bi
 * There are no repeated edges.
 */
package graph

type ImplementType int
const (
	DFS ImplementType = iota
	BFS
	DISJOINTSET
)

func countComponents(impl ImplementType, n int, edges [][]int) int {
	switch impl {
	case DFS:
		return countComponentsDfs(n, edges)
	case BFS:
		return countComponentsBfs(n, edges)
	case DISJOINTSET:
		return countComponentsDisjointSet(n, edges)
	default:
		return -1
	}
}

// { DFS approach -->
func countComponentsDfs(n int, edges [][]int) int {
	seen := map[int]struct{}{}
	graph := NewGraph(n)
	
	// Iterate the edges
	for _, edge := range edges {
		src, dest := graph.GetNode(edge[0]), graph.GetNode(edge[1])
		src.Edges = append(src.Edges, dest)
		dest.Edges = append(dest.Edges, src)
	}

	nc := 0
	for i := 0; i < n; i++ {
		if _, exist := seen[i]; !exist {
			nc += 1
			dfs(i, seen, graph)
		}
	}
	return nc
}

func dfs(idx int, seen map[int]struct{}, graph *Graph) {
	//panic("unimplemented")
	if _, exist := seen[idx]; exist {
		return
	}
	seen[idx] = struct{}{}
	for _, neighbor := range graph.Nodes[idx].Edges {
		dfs(neighbor.ID, seen, graph)
	}
}
// } <-- DFS approach
// { DFS approach 2 -->
func countComponentsDfs2(n int, edges [][]int) int {
	// 1. Lightweight adjacency list instead of Node structs
	adj := make([][]int, n)
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	// 2. Boolean slices insteam of set
	seen := make([]bool, n)
	var dfs func(node int)
	dfs = func(node int) {
		seen[node] = true
		for _, neighbor := range adj[node] {
			if !seen[neighbor] {
				dfs(neighbor)
			}
		}
	}
	
	nc := 0
	for i := 0; i < n; i++ {
		if !seen[i] {
			nc++
			dfs(i)
		}
	}
	return nc
}
// } <-- DFS approach 2

// BFS approach -->
func countComponentsBfs(n int, edges [][]int) int {
	//panic("unimplemented")
	adj := make([][]int, n)
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	seen := make([]bool, n)
	nc := 0
	queue := Queue[int]{}
	for i := 0; i < n; i++ {
		if seen[i] {
			continue
		}
		seen[i] = true
		nc++
		queue.Enqueue(i)

		for !queue.IsEmpty() {
			curr, _ := queue.Dequeue()
			for _, neighbor := range adj[curr] {
				if !seen[neighbor] {
					seen[neighbor] = true
					queue.Enqueue(neighbor)
				}
			}
		}
	}
	return nc
}
// BFS approach <--

func countComponentsDisjointSet(n int, edges [][]int) int {
	//panic("unimplemented")

	parent := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
	}

	var find func(x int)int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	nc := n
	for _, edge := range edges {
		root1, root2 := find(edge[0]), find(edge[1])
		if root1 != root2 {
			parent[root1] = root2
			nc--
		}
	}
	return nc
}