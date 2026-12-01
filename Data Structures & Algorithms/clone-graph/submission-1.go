/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */


func cloneGraph(node *Node) *Node {
    if node == nil {
        return nil
    }

    oldToNew := make(map[*Node]*Node)

	var dfs func(*Node) *Node
	dfs = func(node *Node) *Node {
		if n, ok := oldToNew[node]; ok {
			return n
		}

		cp := &Node{ Val: node.Val }
		oldToNew[node] = cp 

		for _, nei := range node.Neighbors {
			cp.Neighbors = append(cp.Neighbors, dfs(nei))
		}

		return cp 
	}

	return dfs(node)
}


