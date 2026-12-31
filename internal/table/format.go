// Copyright 2026 The k8shell Authors.
// SPDX-License-Identifier: AGPL-3.0-only

package table

import (
	"fmt"
	"sort"
	"strings"
)

// FmtBool renders a bool field as "true" or "false".
func FmtBool(v any) string {
	if b, ok := v.(bool); ok && b {
		return "true"
	}
	return "false"
}

// FmtAllowed renders a *bool field as a green "✓ true" or red "✗ false", or as
// "-" when it is nil.
// Colors are globally disabled when --no-ansi is set (via color.NoColor).
func FmtAllowed(v any) string {
	b, _ := v.(*bool)
	if b == nil {
		return "-"
	}
	if *b {
		return Green("✓") + " true"
	}
	return Red("✗") + " false"
}

// FmtJoin renders a []string field as a comma-separated string.
func FmtJoin(v any) string {
	ss, _ := v.([]string)
	return strings.Join(ss, ",")
}

// FmtObligations renders a map[string]string field as a comma-separated string
// of "key=value" pairs, sorted by key for stable output.
func FmtObligations(v any) string {
	m, _ := v.(map[string]string)
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%s", k, m[k])
	}
	return strings.Join(parts, ",")
}
