type DSU struct {
	parent []int 
	rank []int 
	count int 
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
		count: n,
	}
}

func (dsu *DSU) find(x int) int {
	if dsu.parent[x] != x {
		dsu.parent[x] = dsu.find(dsu.parent[x])
	}
	return dsu.parent[x]
}

func (dsu *DSU) union(x, y int) {
	rootX := dsu.find(x)
	rootY := dsu.find(y)

	if rootX == rootY {
		return 
	}

	if dsu.rank[rootX] > dsu.rank[rootY] {
		dsu.parent[rootY] = rootX
	} else if dsu.rank[rootX] < dsu.rank[rootY] {
		dsu.parent[rootX] = rootY
	} else {
		dsu.parent[rootY] = rootX
		dsu.rank[rootX]++
	}

	dsu.count--
	return 
}

func canTraverseAllPairs(nums []int) bool {
	n := len(nums)
	dsu := NewDSU(n)

	factorIdx := make(map[int]int)

	for i, n := range nums {
		f := 2

		for f * f <= n {
			if n % f == 0 {
				if val, ok := factorIdx[f]; ok {
					dsu.union(i, val)
				} else {
					factorIdx[f] = i
				}
			}

			for n % f == 0 {
				n = n / f
			}
			f++
		}

		if n > 1 {
			if val, ok := factorIdx[n]; ok {
				dsu.union(i, val)
			} else {
				factorIdx[n] = i
			}
		}
	}

	return dsu.count == 1
}

