package mcp

import "sort"

// catalog is every tool the endpoint exposes, keyed by name.
var catalog = buildCatalog()

func buildCatalog() map[string]Tool {
	all := [][]Tool{fleetTools(), jobTools(), deployTools(), connectorTools()}
	out := map[string]Tool{}
	for _, group := range all {
		for _, t := range group {
			out[t.Name] = t
		}
	}
	return out
}

// toolList returns descriptors sorted by name so tools/list is stable.
func toolList() []map[string]any {
	names := make([]string, 0, len(catalog))
	for n := range catalog {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]map[string]any, 0, len(names))
	for _, n := range names {
		out = append(out, catalog[n].descriptor())
	}
	return out
}
