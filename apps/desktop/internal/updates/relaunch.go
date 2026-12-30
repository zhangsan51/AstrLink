package updates

import (
	"os/exec"
	"strings"
)

// A manual update starts a new session. Don't replay the login, Finder
// launch or URL that originally opened the old session.
func relaunchArgs(args []string) []string {
	var clean []string
	for _, arg := range args {
		switch arg {
		case "--nsgo-launched-at-login", "-nsgo-launched-at-login", "--autostart", "--mygo-opened-at-login":
			continue
		}
		if strings.HasPrefix(arg, "-psn_") {
			continue
		}
		if scheme, _, ok := strings.Cut(arg, ":"); ok && (strings.EqualFold(scheme, "astrlink") || strings.EqualFold(scheme, "astrlink-isolated")) {
			continue
		}
		clean = append(clean, arg)
	}
	return clean
}

func detach(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}
