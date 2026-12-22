package traderoutes

import (
	"github.com/chof64/eve-wingman/features/sde"
)

// Graph routes ships through the stargate network. Every jump costs the
// same, so shortest paths come from breadth-first search.
type Graph struct {
	edges map[int][]int
	cache map[int]map[int]int
}

// NewGraph builds the jump graph, optionally keeping high security systems
// only. Systems missing from the security index are treated as unreachable
// in high security mode.
func NewGraph(data *sde.Data, highSecOnly bool) *Graph {
	security := make(map[int]float64, len(data.Systems))
	for _, system := range data.Systems {
		security[system.ID] = system.Security
	}

	allowed := func(id int) bool {
		if !highSecOnly {
			return true
		}
		sec, ok := security[id]
		return ok && sec >= HighSecThreshold
	}

	edges := make(map[int][]int)
	for _, jump := range data.Jumps {
		if !allowed(jump.FromSystemID) || !allowed(jump.ToSystemID) {
			continue
		}
		edges[jump.FromSystemID] = append(edges[jump.FromSystemID], jump.ToSystemID)
	}

	return &Graph{edges: edges, cache: make(map[int]map[int]int)}
}

// FindRoute returns the system IDs to fly from start to end, excluding
// start and including end. It returns an empty slice for same-system
// trade and nil when the destination cannot be reached.
func (g *Graph) FindRoute(start, end int) []int {
	if start == end {
		return []int{}
	}

	parents, ok := g.cache[start]
	if !ok {
		parents = g.trace(start)
		g.cache[start] = parents
	}

	if _, ok := parents[end]; !ok {
		return nil
	}

	var route []int
	for at := end; at != start; at = parents[at] {
		route = append([]int{at}, route...)
	}

	return route
}

func (g *Graph) trace(start int) map[int]int {
	parents := map[int]int{start: start}
	queue := []int{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, next := range g.edges[current] {
			if _, seen := parents[next]; seen {
				continue
			}
			parents[next] = current
			queue = append(queue, next)
		}
	}

	return parents
}
