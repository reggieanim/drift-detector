package drift

import (
	"reflect"
	"sort"
	"strings"
)

type Change struct {
	Attribute string `json:"attribute"`
	Expected  any    `json:"expected"`
	Actual    any    `json:"actual"`
}

// Compare compares expected vs actual on a set of attribute paths.
// Attribute path supports dot notation (e.g., "tags.Name").
func Compare(expected, actual map[string]any, attrs []string) []Change {
	changes := make([]Change, 0)
	for _, a := range attrs {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		e, eok := getPath(expected, a)
		av, aok := getPath(actual, a)

		// If either side is missing, treat as drift.
		if !eok || !aok {
			if eok || aok {
				changes = append(changes, Change{Attribute: a, Expected: e, Actual: av})
			}
			continue
		}

		if !equalNormalized(e, av, a) {
			changes = append(changes, Change{Attribute: a, Expected: e, Actual: av})
		}
	}
	return changes
}

func getPath(m map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var cur any = m
	for _, p := range parts {
		if p == "" {
			return nil, false
		}
		switch typed := cur.(type) {
		case map[string]any:
			v, ok := typed[p]
			if !ok {
				return nil, false
			}
			cur = v
		case map[string]string:
			v, ok := typed[p]
			if !ok {
				return nil, false
			}
			cur = v
		default:
			return nil, false
		}
	}
	return cur, true
}

func equalNormalized(expected, actual any, attr string) bool {
	// For common unordered list fields, compare as sets.
	if strings.HasSuffix(attr, "vpc_security_group_ids") {
		es, eok := toStringSliceAny(expected)
		as, aok := toStringSliceAny(actual)
		if eok && aok {
			return stringSetEqual(es, as)
		}
	}

	es, eok := toStringSliceAny(expected)
	as, aok := toStringSliceAny(actual)
	if eok && aok {
		return reflect.DeepEqual(normalizeStringSlice(es), normalizeStringSlice(as))
	}

	return reflect.DeepEqual(expected, actual)
}

func toStringSliceAny(v any) ([]string, bool) {
	switch t := v.(type) {
	case []string:
		return append([]string(nil), t...), true
	case []any:
		out := make([]string, 0, len(t))
		for _, x := range t {
			s, ok := x.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	default:
		return nil, false
	}
}

func normalizeStringSlice(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func stringSetEqual(a, b []string) bool {
	na := normalizeStringSlice(a)
	nb := normalizeStringSlice(b)
	return reflect.DeepEqual(na, nb)
}
