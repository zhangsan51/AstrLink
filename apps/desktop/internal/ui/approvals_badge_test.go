package ui

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/QuantumNous/astrlink/desktop/internal/control"
	desktopcore "github.com/QuantumNous/astrlink/desktop/internal/core"
	"github.com/QuantumNous/astrlink/desktop/internal/credentialbroker"
	"github.com/QuantumNous/astrlink/desktop/internal/prefs"
	"github.com/QuantumNous/astrlink/desktop/internal/shell"
)

func TestUninitializedAppHasNoNativeSideEffects(t *testing.T) {
	var a App
	a.start()
	a.ShowMain()
	a.badges.setRaw(1)
	a.badges.setRaw(0)
}

func TestApprovalBadgesAggregateAndClear(t *testing.T) {
	var counts []int
	b := newApprovalBadges(func(n int) { counts = append(counts, n) })
	b.setRaw(0)
	b.setPlugin(1)
	b.setRaw(2)
	b.setCredential(1)
	b.setPlugin(1)
	if b.total() != 7 {
		t.Fatal(b.total())
	}
	b.setPlugin(0)
	b.setRaw(0)
	b.setCredential(0)
	b.setCredential(0)
	if !slices.Equal(counts, []int{0, 1, 3, 6, 7, 4, 3, 1, 0}) {
		t.Fatal(counts)
	}
}

type recordedCalls []control.Request

func (calls *recordedCalls) Call(_ context.Context, req control.Request) (control.Response, error) {
	*calls = append(*calls, req)
	return control.Response{Status: http.StatusOK}, nil
}

func TestRawAndPluginNotificationsClearIndependently(t *testing.T) {
	f := newPluginFixture(t, true)
	m, a, run := f.m, f.a, f.run
	id := f.hold(t, "notes")
	m.WaitUntil(time.Second, func() bool { return len(m.Notifications) == 1 && m.Badge == 1 })
	n := m.Notifications[0]
	if n.ID != pluginNotificationID(id) || n.Title != prefs.T(a.locale(), "host.pluginApproval.notificationTitle") ||
		n.Body != prefs.T(a.locale(), "host.pluginApproval.notificationBody") || len(n.Actions) != 1 || n.Actions[0].ID != "open" {
		t.Fatal(n)
	}
	var watcher coreWatcher
	update := func(view desktopcore.View) {
		step := watcher.observe(view)
		run(func() { a.updateRawApprovals(t.Context(), watcher.pendingRaws, watcher.generation, step) })
		m.Settle()
	}
	view := readyView()
	view.PendingRawAccess = 2
	update(view)
	m.WaitUntil(time.Second, func() bool { return len(m.Notifications) == 2 })
	if m.Badge != 3 || len(m.Notifications) != 2 {
		t.Fatal(m.Badge, m.Notifications)
	}
	view.Phase = desktopcore.PhaseStopping
	update(view)
	if m.Badge != 1 || len(m.Notifications) != 1 || m.Notifications[0].ID != pluginNotificationID(id) {
		t.Fatal(m.Badge, m.Notifications)
	}
	m.Surface("id:plugin.root").Press("id:plugin.deny")
	f.checkFinished(t, id, "notes", false, false)
	m.Settle()
	if m.Badge != 0 || len(m.Notifications) != 0 {
		t.Fatal(m.Badge, m.Notifications)
	}
}

func TestApprovalResolutionDoesNotWaitForNativeDelivery(t *testing.T) {
	for _, source := range []string{"raw", "plugin", "credential"} {
		t.Run(source, func(t *testing.T) {
			f := newPluginFixture(t, true)
			m, a, run := f.m, f.a, f.run
			started := make(chan context.Context, 1)
			release := make(chan struct{})
			delivered := make(chan error, 1)
			a.notifyApproval = func(ctx context.Context, o shell.NotificationOptions) error {
				started <- ctx
				select {
				case <-release:
				case <-t.Context().Done():
					return t.Context().Err()
				}
				// Model a native submission that completes despite cancellation.
				err := shell.Notify(t.Context(), o)
				delivered <- err
				return err
			}
			review, dismiss := context.WithCancel(t.Context())
			defer dismiss()
			var watcher coreWatcher
			view := readyView()
			update := func(pending bool) {
				switch source {
				case "credential":
					if pending {
						shell.Enqueue(func() {
							a.presentCredentialApproval(review, credentialRequest("late"), credentialbroker.Review{Dismiss: dismiss}, false)
						})
					} else {
						dismiss()
					}
				case "raw":
					view.PendingRawAccess = 0
					if pending {
						view.PendingRawAccess = 1
					}
					step := watcher.observe(view)
					a.updateRawApprovals(t.Context(), watcher.pendingRaws, watcher.generation, step)
				}
			}
			var pluginID string
			if source == "plugin" {
				pluginID = f.hold(t, "notes")
			} else {
				run(func() { update(true) })
			}
			m.WaitUntil(time.Second, func() bool { return len(started) == 1 && m.Badge == 1 })
			ctx := <-started
			if source == "plugin" {
				m.Surface("id:plugin.root").Press("id:plugin.deny")
				f.checkFinished(t, pluginID, "notes", false, false)
			} else {
				run(func() { update(false) })
				m.WaitUntil(time.Second, func() bool { return m.Badge == 0 })
			}
			m.Settle()
			if ctx.Err() == nil || m.Badge != 0 || a.badges.total() != 0 {
				t.Fatal("pending prompt blocked resolution or was not canceled")
			}
			close(release)
			m.WaitUntil(time.Second, func() bool { return len(delivered) == 1 && len(m.Notifications) == 0 })
			if err := <-delivered; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPluginReviewPreservesChoicesAndOldDecisionLeavesReplacement(t *testing.T) {
	f := newPluginFixture(t, true)
	m, a, run := f.m, f.a, f.run
	first := f.hold(t, "first")
	m.WaitUntil(time.Second, func() bool {
		return len(m.Notifications) == 1 && m.Notifications[0].ID == pluginNotificationID(first)
	})
	w := m.Surface("id:plugin.root")
	w.Press("id:plugin.cap.0")
	run(func() { a.notificationPressed(pluginNotificationID(first)) })
	m.Settle()
	if !ordered(w) || w.Find("id:plugin.cap.0").Props.Checked {
		t.Fatal("review reset choices or failed to focus")
	}
	run(func() { windowByLabel(control.PluginApprovalLabel).Hide() })
	second := f.hold(t, "second")
	m.WaitUntil(time.Second, func() bool {
		return len(m.Notifications) == 1 && m.Notifications[0].ID == pluginNotificationID(second)
	})
	if !w.Find("id:plugin.cap.0").Props.Checked || len(m.Opened) != 1 {
		t.Fatal("replacement did not reset the existing window")
	}
	run(func() { a.PluginApprovalWindow().Decided(control.PluginApprovalFinished{ID: first}) })
	m.Settle()
	if m.Badge != 1 || len(m.Surfaces()) != 1 || len(m.Notifications) != 1 || m.Notifications[0].ID != pluginNotificationID(second) {
		t.Fatal("earlier decision cleared replacement")
	}
	if len(f.router.finished) != 1 || (<-f.router.finished).ID != first {
		t.Fatal("missing earlier completion")
	}
	f.review(t)
	w.Press("id:plugin.deny")
	f.checkFinished(t, second, "second", false, false)
	m.WaitUntil(time.Second, func() bool { return len(m.Surfaces()) == 0 && m.Badge == 0 && len(m.Notifications) == 0 })
}

func TestPluginStaleReviewOpensNothing(t *testing.T) {
	f := newPluginFixture(t, false)
	m, a, run := f.m, f.a, f.run
	a.badges.setPlugin(1)
	id := pluginNotificationID("old")
	run(func() {
		if err := shell.Notify(t.Context(), shell.NotificationOptions{ID: id, Title: "old"}); err != nil {
			t.Error(err)
		}
		a.notificationPressed(id)
		a.notificationPressed(control.PluginApprovalLabel)
	})
	m.Settle()
	if len(m.Opened) != 0 || len(m.Notifications) != 0 || m.Badge != 0 {
		t.Fatal("stale review reopened a confirmation")
	}
}

func TestCoreReadyDismissesPreviousRunApprovals(t *testing.T) {
	m, a, run := windowModel(t, core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})
	run(func() {
		for _, id := range []string{ApprovalLabel, control.PluginApprovalLabel} {
			if err := shell.Notify(t.Context(), shell.NotificationOptions{ID: id, Title: "old"}); err != nil {
				t.Error(err)
			}
		}
		var watcher coreWatcher
		a.updateRawApprovals(t.Context(), 0, watcher.generation, watcher.observe(readyView()))
	})
	m.Settle()
	if len(m.Notifications) != 0 {
		t.Fatal("stale approval notices survived startup")
	}
}
