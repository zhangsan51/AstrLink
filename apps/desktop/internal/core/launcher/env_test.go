package launcher

import (
	"os"
	"slices"
	"testing"
)

func TestOnlyDesktopOwnsDevShutdownPipe(t *testing.T) {
	t.Setenv("ASTRLINK_DEV_SHUTDOWN_STDIN", "1")
	if slices.Contains(ChildEnv(), "ASTRLINK_DEV_SHUTDOWN_STDIN=1") || os.Getenv("ASTRLINK_DEV_SHUTDOWN_STDIN") != "1" {
		t.Fatal("shutdown pipe marker leaked to a child or was removed from the desktop")
	}
}
