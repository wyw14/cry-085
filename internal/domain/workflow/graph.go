package workflow

import (
	"errors"
	"sort"
	"strings"
)

var ErrGraph = errors.New("workflow graph is invalid")

// Graph is the explicit state graph exposed to the UI and compliance reports.
// Keeping actions in the domain prevents handlers from inventing transitions.
type Graph struct {
	Name  string
	Edges map[string][]string
}

func NewGraph(name string, edges map[string][]string) (Graph, error) {
	if strings.TrimSpace(name) == "" || len(edges) == 0 {
		return Graph{}, ErrGraph
	}
	copyEdges := make(map[string][]string, len(edges))
	for from, to := range edges {
		if strings.TrimSpace(from) == "" || len(to) == 0 {
			return Graph{}, ErrGraph
		}
		seen := make(map[string]struct{}, len(to))
		for _, target := range to {
			if strings.TrimSpace(target) == "" {
				return Graph{}, ErrGraph
			}
			if _, ok := seen[target]; ok {
				return Graph{}, ErrGraph
			}
			seen[target] = struct{}{}
		}
		copyEdges[from] = append([]string(nil), to...)
	}
	return Graph{Name: strings.TrimSpace(name), Edges: copyEdges}, nil
}

func (g Graph) Allows(from, to string) bool {
	for _, candidate := range g.Edges[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

func (g Graph) Actions(from string) []string {
	values := append([]string(nil), g.Edges[from]...)
	sort.Strings(values)
	return values
}

func (g Graph) States() []string {
	seen := make(map[string]struct{}, len(g.Edges))
	for from, to := range g.Edges {
		seen[from] = struct{}{}
		for _, state := range to {
			seen[state] = struct{}{}
		}
	}
	states := make([]string, 0, len(seen))
	for state := range seen {
		states = append(states, state)
	}
	sort.Strings(states)
	return states
}

func (g Graph) ValidatePath(path []string) error {
	if len(path) < 2 {
		return ErrGraph
	}
	for i := 1; i < len(path); i++ {
		if !g.Allows(path[i-1], path[i]) {
			return ErrInvalidTransition
		}
	}
	return nil
}
