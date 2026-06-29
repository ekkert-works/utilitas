package version

import "github.com/ekkert/utilitas/internal/graph"

// CascadeBumps turns each project's direct bump into an effective bump: a
// project's effective bump is the larger of its own and the highest effective
// bump of its dependencies. A dependency's bump therefore cascades to every
// project that depends on it.
func CascadeBumps(g *graph.Graph, direct map[string]Bump) map[string]Bump {
	effective := make(map[string]Bump, len(direct))
	// Topological order guarantees dependencies are resolved before dependents.
	for _, name := range g.TopologicalOrder() {
		bump := direct[name]
		for _, dep := range g.Dependencies(name) {
			if effective[dep] > bump {
				bump = effective[dep]
			}
		}
		effective[name] = bump
	}
	return effective
}
