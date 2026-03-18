package agent

import "strings"

// mergeEnv merges override env vars into a base environment.
// Overrides replace existing vars with the same key (case-insensitive on
// Windows, but strings.EqualFold covers both platforms safely).
func mergeEnv(base, overrides []string) []string {
	// Index overrides by key for quick lookup.
	overrideKeys := make(map[string]string, len(overrides))
	for _, e := range overrides {
		if k, _, ok := strings.Cut(e, "="); ok {
			overrideKeys[strings.ToUpper(k)] = e
		}
	}

	// Copy base, replacing any keys that appear in overrides.
	result := make([]string, 0, len(base)+len(overrides))
	seen := make(map[string]bool, len(overrides))
	for _, e := range base {
		if k, _, ok := strings.Cut(e, "="); ok {
			upper := strings.ToUpper(k)
			if replacement, exists := overrideKeys[upper]; exists {
				result = append(result, replacement)
				seen[upper] = true
				continue
			}
		}
		result = append(result, e)
	}

	// Append any overrides that weren't already in base.
	for _, e := range overrides {
		if k, _, ok := strings.Cut(e, "="); ok {
			if !seen[strings.ToUpper(k)] {
				result = append(result, e)
			}
		}
	}

	return result
}
