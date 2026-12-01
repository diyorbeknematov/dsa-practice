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

    queue := []*Node{node}
    copies := make(map[*Node]*Node)

    root := &Node{Val: node.Val}
    copies[node] = root

    for len(queue) > 0 {
        vert := queue[0]
        queue = queue[1:]

        for _, n := range vert.Neighbors {
            if _, ok := copies[n]; !ok {
                v := &Node{Val: n.Val}
                copies[n] = v
                queue = append(queue, n)
            }

            copies[vert].Neighbors = append(
                copies[vert].Neighbors,
                copies[n],
            )
        }
    }

    return root
}


