type DSU struct {
	parent []int 
	rank []int 
}

func NewDSU(n int) DSU {
	parent := make([]int, n)
	rank := make([]int, n)

	for i := 0; i < n; i ++ {
		parent[i] = i 
		rank[i] = 1
	}

	return DSU{
		parent: parent,
		rank: rank,
	}
}

func (dsu *DSU) find(x int) int {
	if dsu.parent[x] != x {
		dsu.parent[x] = dsu.find(dsu.parent[x])
	}

	return dsu.parent[x]
}

func (dsu *DSU) union(x, y int) bool {
	rootX := dsu.find(x)
	rootY := dsu.find(y)

	if rootX == rootY {
		return false
	}

	if dsu.rank[rootX] > dsu.rank[rootY] {
		dsu.parent[rootY] = rootX
	} else if dsu.rank[rootX] < dsu.rank[rootY] {
		dsu.parent[rootX] = rootY
	} else {
		dsu.parent[rootY] = rootX
		dsu.rank[rootX]++
	}

	return true
}

func findCriticalAndPseudoCriticalEdges(n int, edges [][]int) [][]int {
	for i := range edges {
		edges[i] = append(edges[i], i)
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i][2] < edges[j][2]
	})

	critical := []int{}
	pseudoCritical := []int{}

	mstWeight := kruskal(n, edges, -1, -1)
	for i := range edges {
		// 1. remove an edge to check crtical edge
		w := kruskal(n, edges, i, -1)
		if w == -1 || w > mstWeight { 
			critical = append(critical, edges[i][3])
			continue
		}

		// 2. if the edge is not critical, check pseudo-crtical
		w = kruskal(n, edges, -1, i)
		if w == mstWeight {
			pseudoCritical = append(pseudoCritical, edges[i][3])
		}
	}

	return [][]int{critical, pseudoCritical}
}

func kruskal(n int, edges [][]int, skipEdge int, forceEdge int) int {
	dsu := NewDSU(n)

	mstWeight, usedEdges := 0, 0 

	if forceEdge != -1 {
		edge := edges[forceEdge]

		if !dsu.union(edge[0], edge[1]) {
			return -1
		}

		mstWeight += edge[2]
		usedEdges++
	}

	for i, edge := range edges {
		if usedEdges == n-1 {
			break
		}

		if i == skipEdge || i == forceEdge {
			continue
		}

		if dsu.union(edge[0], edge[1]) {
			mstWeight += edge[2]
			usedEdges++
		}
	}

	if usedEdges != n-1 {
		return -1
	}

	return mstWeight
}
