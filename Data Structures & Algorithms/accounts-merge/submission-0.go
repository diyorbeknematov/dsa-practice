type DSU struct {
	parent []int
	rank []int 
}

func NewDSU(n int) DSU {
	parent := make([]int, n)
	rank := make([]int, n)

	for i := 0; i < n; i ++ {
		parent[i] = i 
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
}

func accountsMerge(accounts [][]string) [][]string {
	if len(accounts) == 0 {
		return [][]string{}
	}

	n := len(accounts)
	dsu := NewDSU(n)
	emailToID := make(map[string]int)

	for idx, account := range accounts {
		for i := 1; i < len(account); i ++ {
			if prevID, ok := emailToID[account[i]]; ok {
				dsu.union(idx, prevID)
			} else {
				emailToID[account[i]] = idx
			}
		}
	}

	merged := make(map[int][]string)

	for email, id := range emailToID {
		root := dsu.find(id)
		merged[root] = append(merged[root], email)
	}

	res := [][]string{}

	for id, emails := range merged {
		sort.Strings(emails)

		account := append([]string{accounts[id][0]}, emails...)
		res = append(res, account)
	}

	return res
}
