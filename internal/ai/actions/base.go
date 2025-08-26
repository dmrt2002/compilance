package actions

import (
	"strings"
)

func splitLines(s string) []string {
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(ln, "- "))
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
