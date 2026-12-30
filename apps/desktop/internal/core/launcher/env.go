// Package launcher separates the desktop's native runtime from its children.
package launcher

import (
	"os"
	"slices"
	"strings"
)

// ChildEnv returns a fresh environment for Core, its workers and external tools.
func ChildEnv() []string {
	// A program in a newly opened terminal does not own the supervisor's pipe.
	return slices.DeleteFunc(os.Environ(), func(item string) bool {
		name, _, _ := strings.Cut(item, "=")
		return strings.EqualFold(name, "ASTRLINK_DEV_SHUTDOWN_STDIN")
	})
}
