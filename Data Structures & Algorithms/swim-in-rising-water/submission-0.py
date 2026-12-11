from heapq import heappop, heappush

class Solution:
    def swimInWater(self, grid: List[List[int]]) -> int:
        if len(grid) == 0:
            return 0 
        
        n = len(grid)
        dist = [[n*n] * n for _ in range(n)]
        dist[0][0] = grid[0][0]

        directions = [
            (0, 1),   # right
            (0, -1),  # left
            (1, 0),   # down
            (-1, 0)   # up
        ]

        pq = [[grid[0][0], 0, 0]]
        visited = set()

        while len(pq) > 0:
            node = heappop(pq)
            if node[1] == n - 1 and node[2] == n - 1:
                return node[0]

            if node[0] > dist[node[1]][node[2]]:
                continue
            
            visited.add((node[1], node[2]))

            for dx, dy in directions:
                nr, nc = node[1]+dx, node[2]+dy

                if (nr < 0 or nr >= n or 
                    nc < 0 or nc >= n or 
                    (nr, nc) in visited):
                    continue

                new_time = max(node[0], grid[nr][nc])

                if new_time < dist[nr][nc]:
                    dist[nr][nc] = new_time
                    heappush(pq, [new_time, nr, nc])

        return pq[0]
                

            