package updates

import (
	"slices"
	"testing"
)

func TestRelaunchArgs(t *testing.T) {
	args := []string{
		"--nsgo-launched-at-login", "--profile", "my profile", "-nsgo-launched-at-login",
		"--autostart", "--mygo-opened-at-login", "-psn_0_1234", "astrlink://open?token=old",
		"astrlink-isolated://settings", "ASTRLINK://open", "", "--autostart-delay=2",
		"astrlink:open", "ASTRLINK-ISOLATED:settings",
		"--arg=astrlink://example", "https://example.com", "astrlink-other://open", "file name",
	}
	original := slices.Clone(args)
	want := []string{"--profile", "my profile", "", "--autostart-delay=2", "--arg=astrlink://example", "https://example.com", "astrlink-other://open", "file name"}
	if got := relaunchArgs(args); !slices.Equal(got, want) || !slices.Equal(args, original) {
		t.Fatalf("relaunchArgs(%q) = %q, want %q", args, got, want)
	}
	if got := relaunchArgs([]string{"-psn_1", "astrlink://", "--autostart"}); len(got) != 0 {
		t.Fatalf("launch-only arguments retained: %q", got)
	}
}

func TestDetachedArchiveQuitsWithoutRelaunching(t *testing.T) {
	quits := 0
	m := Manager{cfg: Config{
		Quit:     func() { quits++ },
		Relaunch: func() { t.Error("detached helper already restarts the app") },
	}}
	m.restart(&archiveInstaller{detached: true})
	if quits != 1 {
		t.Fatalf("got %d quit requests, want 1", quits)
	}
}
