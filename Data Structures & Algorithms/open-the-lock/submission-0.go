type State struct {
    code  string
    steps int
}

func openLock(deadends []string, target string) int {
	dead := make(map[string]bool)
    for _, d := range deadends {
        dead[d] = true
    }

	if dead["0000"] {
        return -1
    }

    if target == "0000" {
        return 0
    }

	queue := []State{{"0000", 0}}
    visited := map[string]bool{"0000": true}
	var st string 

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for i := 0; i < 4; i++ {
			next := []byte(cur.code)
			// +1
			next[i] = (next[i] - '0' + 1) % 10 + '0'
			st = string(next)
			
			if !dead[st] && !visited[st] {
				if st == target {
					return cur.steps + 1
				}

				visited[st] = true
				queue = append(queue, State{st, cur.steps+1})
			}

			next = []byte(cur.code)
			// -1
			next[i] = (next[i] - '0' + 9) % 10 + '0'
			st = string(next)
			
			if !dead[st] && !visited[st] {
				if st == target {
					return cur.steps + 1
				}
				visited[st] = true
				queue = append(queue, State{st, cur.steps+1})
			}
		}
	}

	return -1
}

