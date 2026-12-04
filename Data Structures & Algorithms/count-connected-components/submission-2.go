// UNION FIND 
type DSU struct {
	parent []int 
	rank []int 
}

func NewDSU(n int) DSU {
	parent := make([]int, n)
	rank := make([]int, n)

	for i := 0;  i < n; i ++ {
		parent[i] = i
	}

	return DSU{
		parent: parent,
		rank: rank,
	}
}

func (d *DSU) Find(x int) int {
    if d.parent[x] != x {
        d.parent[x] = d.Find(d.parent[x])
    }

    return d.parent[x]
}

func (d *DSU) Union(a, b int) {
	rootA := d.parent[a]
	rootB := d.parent[b]

	if rootA == rootB {
        return
    }

	if d.rank[rootA] > d.rank[rootB] {
		d.parent[rootA] = rootB
	} else if d.rank[rootA] < d.rank[rootB] {
		d.parent[rootB] = rootA
	} else {
		d.parent[rootB] = rootA
        d.rank[rootA]++
	}
}

func countComponents(n int, edges [][]int) int {
    dsu := NewDSU(n)
	count := n 

	for _, edge := range edges {
		a, b := edge[0], edge[1]

        rootA := dsu.Find(a)
        rootB := dsu.Find(b)

        if rootA != rootB {
            dsu.Union(rootA, rootB)
            count--
        }
	}

	return count
}
