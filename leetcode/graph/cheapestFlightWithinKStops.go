/*
*

  - 787. Cheapest Flights Within K Stops

    There are n cities connected by some number of flights.
    You are given an array flights where flights[i] = [fromi, toi, pricei] indicates that
    there is a flight from city fromi to city toi with cost pricei.

You are also given three integers src, dst, and k,
return the cheapest price from src to dst with at most k stops.
If there is no such route, return -1.

Ex 1.
Input: n = 4, flights = [[0,1,100],[1,2,100],[2,0,100],[1,3,600],[2,3,200]], src = 0, dst = 3, k = 1
Output: 700
Explanation:
The graph is shown above.
The optimal path with at most 1 stop from city 0 to 3 is marked in red and has cost 100 + 600 = 700.
Note that the path through cities [0,1,2,3] is cheaper but is invalid because it uses 2 stops.

Ex 2.
Input: n = 3, flights = [[0,1,100],[1,2,100],[0,2,500]], src = 0, dst = 2, k = 1
Output: 200
Explanation:
The graph is shown above.
The optimal path with at most 1 stop from city 0 to 2 is marked in red and has cost 100 + 100 = 200.

Ex 3.
Input: n = 3, flights = [[0,1,100],[1,2,100],[0,2,500]], src = 0, dst = 2, k = 0
Output: 500
Explanation:
The graph is shown above.
The optimal path with no stops from city 0 to 2 is marked in red and has cost 500.

Constraints:

2 <= n <= 100
0 <= flights.length <= (n * (n - 1) / 2)
flights[i].length == 3
0 <= fromi, toi < n
fromi != toi
1 <= pricei <= 104
There will not be any multiple flights between two cities.
0 <= src, dst, k < n
src != dst

	*
*/
package graph

import "math"

// This is my implementation -->
func findCheapestPriceBFS(n int, flights [][]int, src int, dst int, k int) int {
    type flightInfo struct {
        destId int;
        price int
    }

    var newFlightInfo func(int, int) flightInfo
    newFlightInfo = func(destId, price int) flightInfo {
        return flightInfo{
            destId: destId,
            price: price,
        }
    }

    flightInfos := make([][]flightInfo, n)
    for i := range n {
        flightInfos[i] = []flightInfo{}
    }

    for _, flight := range flights {
        from,to,price := flight[0], flight[1], flight[2]
        flightInfos[from] = append(flightInfos[from], newFlightInfo(to, price))
    }

    dist := make([]int, n)
    for i := range n {
        dist[i] = math.MaxInt
    }
    dist[src] = 0
    queue := Queue[flightInfo]{}
    queue.Enqueue(newFlightInfo(src, 0))
    nstop := 0
    for nstop <= k && !queue.IsEmpty() {
        sz := queue.Size()
        for sz > 0 {
            curr, _ := queue.Dequeue()
            currCity := curr.destId
            currPrice := curr.price

            for _, nei := range flightInfos[currCity] {
                neiCity := nei.destId
                neiPrice := nei.price
                if currPrice + neiPrice < dist[neiCity] {
                    dist[neiCity] = currPrice + neiPrice
                    queue.Enqueue(newFlightInfo(neiCity, dist[neiCity]))
                }
            }
            sz--
        }
        nstop++
    }
    if dist[dst] == math.MaxInt {
        return -1
    }
    return dist[dst]
}

// This one is same as above, but with clean code (golang)
func findCheapestPriceBFSI(n int, flights [][]int, src int, dst int, k int) int {
	type flightInfo struct {
        city int
        price int
    }

    adj := make([][]flightInfo, n)
    for _,f := range flights {
        from, to, price := f[0], f[1], f[2]
        adj[from] = append(adj[from], flightInfo{city: to, price: price})
    }

    dist := make([]int, n)
    for i := range dist {
        dist[i] = math.MaxInt
    }
    dist[src] = 0

    queue := []flightInfo{{city: src, price: 0}}
    nstops := 0

    for nstops <= k && len(queue) > 0 {
        levelSize := len(queue)
        for i := 0; i < levelSize; i++ {
            curr := queue[0]
            queue = queue[1:]

            for _, next := range adj[curr.city] {
                newPrice := curr.price + next.price
                if newPrice < dist[next.city] {
                    dist[next.city] = newPrice
                    queue = append(queue, flightInfo{city: next.city, price: newPrice})
                }
            }
        }
        nstops++
    }

    if dist[dst] == math.MaxInt {
        return -1
    }
    return dist[dst]
}