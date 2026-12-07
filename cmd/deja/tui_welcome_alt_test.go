package main

import (
	"testing"

	"github.com/vshulcz/deja-vu/internal/tui"
)

func TestWelcomeIgnoresAltKeys(t *testing.T) {
	t.Run("before earlyReady Alt+q and Alt+key do not quit or show status", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)

		a := newTestTUI(t, t.TempDir())
		a.view = viewWelcome
		a.welcome.done = false
		a.toast = ""

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'q', Alt: true})
		if a.quit || a.view != viewWelcome || a.toast != "" {
			t.Fatalf("Alt+q unexpectedly changed state: quit=%v view=%v toast=%q", a.quit, a.view, a.toast)
		}

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'x', Alt: true})
		if a.quit || a.view != viewWelcome || a.welcome.early || a.toast != "" {
			t.Fatalf("Alt+x before earlyReady unexpectedly changed state: quit=%v view=%v early=%v toast=%q", a.quit, a.view, a.welcome.early, a.toast)
		}
	})

	t.Run("after earlyReady Alt+q and Alt+key do not quit or dismiss welcome", func(t *testing.T) {
		dir, _ := tuiStore(t)
		a := newTestTUI(t, dir)
		a.view = viewWelcome
		a.welcome.done = false
		if !a.earlyReady() {
			t.Fatalf("expected earlyReady() to be true when store manifest exists")
		}

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'q', Alt: true})
		if a.quit || a.view != viewWelcome || a.welcome.early {
			t.Fatalf("Alt+q after earlyReady changed state: quit=%v view=%v early=%v", a.quit, a.view, a.welcome.early)
		}

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'x', Alt: true})
		if a.quit || a.view != viewWelcome || a.welcome.early || len(a.query) != 0 {
			t.Fatalf("Alt+x after earlyReady changed state: quit=%v view=%v early=%v query=%q", a.quit, a.view, a.welcome.early, string(a.query))
		}

		// Plain key still enters early and forwards typed query.
		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'x'})
		if !a.welcome.early || a.view != viewList || string(a.query) != "x" {
			t.Fatalf("plain x did not enter list: early=%v view=%v query=%q", a.welcome.early, a.view, string(a.query))
		}
	})

	t.Run("when done Alt+key does not quit or dismiss welcome", func(t *testing.T) {
		dir, _ := tuiStore(t)
		a := newTestTUI(t, dir)
		a.view = viewWelcome
		a.welcome.done = true

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'q', Alt: true})
		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'x', Alt: true})
		if a.quit || a.view != viewWelcome {
			t.Fatalf("Alt keys when done modified welcome state: quit=%v view=%v", a.quit, a.view)
		}

		a.handleWelcome(tui.Event{Kind: tui.EvKey, Key: tui.KeyRune, Rune: 'q'})
		if !a.quit {
			t.Fatalf("plain q did not set quit=true")
		}
	})
}
