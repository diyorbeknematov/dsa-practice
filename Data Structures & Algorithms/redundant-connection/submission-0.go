type DSU struct {
	parent []int
	rank []int 
}

func NewDSU(n int) DSU {
	parent := make([]int, n+1)
	for i := 1; i <= n; i ++ {
		parent[i] = i
	}

	return DSU{
		parent: parent,
		rank: make([]int, n+1),
	}
}

func (dsu *DSU) find(x int) int {
	if dsu.parent[x] != x {
		dsu.parent[x] = dsu.find(dsu.parent[x])
	}

	return dsu.parent[x]
}

func (dsu *DSU) union(a, b int) {
	rootA := dsu.find(a)
	rootB := dsu.find(b)

	if rootA == rootB {
		return
	}

	if dsu.rank[rootA] > dsu.rank[rootB] {
		dsu.parent[rootB] = rootA
	} else if dsu.rank[rootA] < dsu.rank[rootB] {
		dsu.parent[rootA] = rootB
	} else {
		dsu.parent[rootA] = rootB
		dsu.rank[rootA]++
	}
}

func findRedundantConnection(edges [][]int) []int {
	if len(edges) == 0 {
		return []int{}
	}
	
	n := len(edges)
	dsu := NewDSU(n)
	res := []int{}

	for _, edge := range edges {
		a, b := edge[0], edge[1]

        rootA := dsu.find(a)
        rootB := dsu.find(b)

		if rootA == rootB {
			res = edge
			break
		}

		dsu.union(a, b)
	}

	return res
}

