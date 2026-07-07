package graph

import (
	"sort"
	"strings"
)

// DetectCycles returns every dependency cycle in the graph as data, one per
// strongly-connected tangle, so a lint pass can report them all at once. Each
// cycle is a closed path (its first node repeated at the end) started at the
// tangle's lexicographically smallest node, and the cycles are sorted for a
// deterministic order.
func (g *Graph) DetectCycles() [][]string {
	var cycles [][]string
	for _, component := range g.stronglyConnected() {
		if cycle := g.representativeCycle(component); cycle != nil {
			cycles = append(cycles, cycle)
		}
	}
	sort.Slice(cycles, func(i, j int) bool {
		return strings.Join(cycles[i], "\x00") < strings.Join(cycles[j], "\x00")
	})
	return cycles
}

// stronglyConnected returns the strongly-connected components of the graph via
// Tarjan's algorithm, visiting nodes and edges in their sorted, stable order so
// the result is deterministic. A component with more than one node, or a single
// node with a self-edge, holds at least one cycle.
func (g *Graph) stronglyConnected() [][]string {
	state := &tarjan{
		index:    map[string]int{},
		lowlink:  map[string]int{},
		onStack:  map[string]bool{},
		edges:    g.edges,
		selfEdge: map[string]bool{},
	}
	for _, node := range g.nodes {
		for _, dep := range g.edges[node] {
			if dep == node {
				state.selfEdge[node] = true
			}
		}
	}
	for _, node := range g.nodes {
		if _, seen := state.index[node]; !seen {
			state.visit(node)
		}
	}
	return state.components
}

// tarjan carries the mutable bookkeeping of Tarjan's strongly-connected-
// components search.
type tarjan struct {
	counter    int
	index      map[string]int
	lowlink    map[string]int
	stack      []string
	onStack    map[string]bool
	edges      map[string][]string
	selfEdge   map[string]bool
	components [][]string
}

func (s *tarjan) visit(node string) {
	s.index[node] = s.counter
	s.lowlink[node] = s.counter
	s.counter++
	s.stack = append(s.stack, node)
	s.onStack[node] = true

	for _, dep := range s.edges[node] {
		if !s.visited(dep) {
			s.visit(dep)
			s.lowlink[node] = min(s.lowlink[node], s.lowlink[dep])
		} else if s.onStack[dep] {
			s.lowlink[node] = min(s.lowlink[node], s.index[dep])
		}
	}

	if s.lowlink[node] != s.index[node] {
		return
	}
	var component []string
	for {
		popped := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		s.onStack[popped] = false
		component = append(component, popped)
		if popped == node {
			break
		}
	}
	if len(component) > 1 || s.selfEdge[node] {
		s.components = append(s.components, component)
	}
}

// visited reports whether the node has been assigned an index. A separate map
// avoids confusing the zero index with an unvisited node.
func (s *tarjan) visited(node string) bool {
	_, ok := s.index[node]
	return ok
}

// representativeCycle returns one closed cycle within the strongly-connected
// component, started at its smallest node. It returns nil for a single node with
// no self-edge, which is not a cycle.
func (g *Graph) representativeCycle(component []string) []string {
	inComponent := make(map[string]bool, len(component))
	for _, name := range component {
		inComponent[name] = true
	}

	start := component[0]
	for _, name := range component {
		if name < start {
			start = name
		}
	}
	return g.shortestCycleFrom(start, inComponent)
}

// shortestCycleFrom finds the shortest path from start back to start, following
// only edges within inComponent, and returns it in closed form. It returns nil
// when no such cycle exists.
func (g *Graph) shortestCycleFrom(start string, inComponent map[string]bool) []string {
	previous := map[string]string{}
	visited := map[string]bool{start: true}
	queue := []string{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, dep := range g.edges[node] {
			if !inComponent[dep] {
				continue
			}
			if dep == start {
				return closeCycle(start, node, previous)
			}
			if !visited[dep] {
				visited[dep] = true
				previous[dep] = node
				queue = append(queue, dep)
			}
		}
	}
	return nil
}

// closeCycle rebuilds the cycle start -> ... -> last -> start by walking the
// predecessor chain back from last to start.
func closeCycle(start, last string, previous map[string]string) []string {
	path := []string{}
	for node := last; node != start; node = previous[node] {
		path = append([]string{node}, path...)
	}
	cycle := append([]string{start}, path...)
	return append(cycle, start)
}
