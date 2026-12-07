type DSU struct {
    parent map[string]string
    weight map[string]float64
    rank   map[string]int
}

func NewDSU(equations [][]string) DSU {
    parent := make(map[string]string)
    weight := make(map[string]float64)
    rank := make(map[string]int)

    for _, eq := range equations {
		a, b := eq[0], eq[1]

		parent[a] = a
		weight[a] = 1.0
		rank[a] = 0

		parent[b] = b
		weight[b] = 1.0
		rank[b] = 0
	}

    return DSU{
        parent: parent,
        weight: weight,
        rank:   rank,
    }
}

func (dsu *DSU) find(node string) string {
	if dsu.parent[node] != node {
		oldParent := dsu.parent[node]
		root := dsu.find(oldParent) 

		dsu.weight[node] *= dsu.weight[oldParent]
		dsu.parent[node] = root
	}

	return dsu.parent[node]
}

func (dsu *DSU) union(a, b string, val float64) {
    rootA := dsu.find(a)
    rootB := dsu.find(b)

    if rootA == rootB {
        return
    }

    weightA := dsu.weight[a] // a / rootA
    weightB := dsu.weight[b] // b / rootB

    if dsu.rank[rootA] > dsu.rank[rootB] {
        dsu.parent[rootB] = rootA
        dsu.weight[rootB] = weightA / (val * weightB)

    } else if dsu.rank[rootA] < dsu.rank[rootB] {
        dsu.parent[rootA] = rootB
        dsu.weight[rootA] = (val * weightB) / weightA

    } else {
        dsu.parent[rootA] = rootB
        dsu.weight[rootA] = (val * weightB) / weightA
        dsu.rank[rootB]++
    }
}

func (dsu *DSU) query(a, b string) float64 {
    if _, ok := dsu.parent[a]; !ok {
        return -1.0
    }

    if _, ok := dsu.parent[b]; !ok {
        return -1.0
    }

    rootA := dsu.find(a)
    rootB := dsu.find(b)

    if rootA != rootB {
        return -1.0
    }

    return dsu.weight[a] / dsu.weight[b]
}

func calcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
	dsu := NewDSU(equations)

    // union 
    for i, eq := range equations {
        dsu.union(eq[0], eq[1], values[i])
    }

    res := make([]float64, len(queries))

    for i, q := range queries {
        res[i] = dsu.query(q[0], q[1])
    }

    return res
}

