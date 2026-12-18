package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

// windowKeyRoutes and its pointer and wheel peers deliver an event the way the
// window's Config does: the page's own elements first, then the application's
// handlers.
func windowKeyRoutes(state *State, event gfx.KeyEvent) gfx.EventResult {
	return state.WindowConfig(app.Config{OnKey: state.Key}).OnKey(event)
}

func windowPointerRoutes(state *State, event gfx.PointerEvent) gfx.EventResult {
	return state.WindowConfig(app.Config{OnPointer: state.Pointer}).OnPointer(event)
}

func windowScrollRoutes(state *State, event gfx.ScrollEvent) gfx.EventResult {
	return state.WindowConfig(app.Config{OnScroll: state.Scroll}).OnScroll(event)
}

// hitByID finds the control painted with id. A form field's title is a hit with
// the control's identity too, so the control comes before its label.
func hitByID(canvas *gfx.Canvas, id gfx.ID) (gfx.Hit, bool) {
	if rowLabel, ok := menuRowLabel(id); ok {
		for _, hit := range canvas.Hits() {
			if hit.Role == gfx.RoleMenuItem && hit.Label == rowLabel {
				return hit, true
			}
		}
		return gfx.Hit{}, false
	}
	var label gfx.Hit
	var labelled bool
	for _, hit := range canvas.Hits() {
		if hit.ID != id {
			continue
		}
		if !hit.IsLabel {
			return hit, true
		}
		if !labelled {
			label, labelled = hit, true
		}
	}
	return label, labelled
}

// hitByLabel finds the first painted button with label: a page-owned dialog
// button is named by its place, not by an application identity. The first
// match is the dialog's, because the page declares dialogs before the section
// body is painted; a section can carry a button with the same label.
func hitByLabel(canvas *gfx.Canvas, label string) (gfx.Hit, bool) {
	return hitByLabelSnapshot(canvas.Hits(), label)
}

// hitByLabelSnapshot is hitByLabel over a snapshot's hits.
func hitByLabelSnapshot(hits []gfx.Hit, label string) (gfx.Hit, bool) {
	for _, hit := range hits {
		if hit.Label == label && hit.Role == gfx.RoleButton {
			return hit, true
		}
	}
	return gfx.Hit{}, false
}

// narrowSection paints the state with the assistant panel as wide as it goes,
// which leaves the section beside it the least room it promises: about 345px on
// a 1262-wide window, the narrowest a real window can put a section in.
func narrowSection(t *testing.T, state *State) (*gfx.Canvas, []string) {
	t.Helper()
	state.ai.open = true
	state.ai.panelWidth = 5000
	return paintAt(state, gfx.Size{Width: 1262, Height: 900})
}

// headerHit is the control with id nearest the top: a section paints some of its
// buttons twice, once in its header and once in its empty state.
func headerHit(t *testing.T, canvas *gfx.Canvas, id gfx.ID) gfx.Hit {
	t.Helper()
	var found gfx.Hit
	first := true
	for _, hit := range canvas.Hits() {
		if hit.ID == id && (first || hit.Bounds.Y < found.Bounds.Y) {
			found, first = hit, false
		}
	}
	if first {
		t.Fatalf("hit %d is not painted", id)
	}
	return found
}

func TestChromeHasOnlyTheControlsThatDoSomething(t *testing.T) {
	state := newTestState(t, testOptions(t))
	canvas, texts := paintedTexts(state)

	// "Session Logs" is a real page now, so its sidebar row is expected; a
	// substring check for "Logs" would fail on it, which is why it is gone from
	// this list of controls nothing answers to.
	for _, gone := range []string{"Vaults", "SFTP", "Scripts"} {
		if contains(texts, gone) {
			t.Errorf("%q is still painted", gone)
		}
	}
	// Every painted hit is one the state handles; none is a decoration waiting
	// for a feature.
	wanted := map[gfx.ID]bool{
		hitHosts: true, hitWorkspaces: true, hitKeychain: true, hitProxies: true, hitPortForwarding: true,
		hitKnownHosts: true, hitSnippets: true, hitNotes: true, hitSettings: true, hitWindowSettings: true, hitWindowLocalTerminal: true, hitTerminalOnlyToggle: true, hitSearch: true, hitConnect: true,
		hitAddHost: true, hitAddHostGroup: true, hitHostsLocalTerminal: true, hitHostFilterAll: true, hitImportMenu: true, hitTheme: true, hitHome: true, hitNewTab: true,
	}
	if !communityDisabled {
		wanted[hitGitHub] = true
	}
	// A development build also declares the component gallery.
	for _, id := range devOnlyShellHits() {
		wanted[id] = true
	}
	for _, hit := range canvas.Hits() {
		// The window chrome is what the shell declares itself; everything else
		// (host rows, the palette, the assistant, the menus) is another place's.
		if hit.ID.Scope() != shellHits || hit.Block {
			continue
		}
		if !wanted[hit.ID] {
			t.Errorf("unexpected hit %d (%q)", hit.ID, hit.Label)
		}
		delete(wanted, hit.ID)
	}
	for id := range wanted {
		t.Errorf("hit %d is not painted", id)
	}
}

// The window bar has a GitHub button beside the other icon buttons: it names
// itself like the rest and opens the project's page in the browser.
func TestWindowBarGitHubButtonOpensTheRepository(t *testing.T) {
	skipWithoutCommunityUI(t)
	state := newTestState(t, testOptions(t))
	var opened []string
	state.options.OpenURL = func(url string) error { opened = append(opened, url); return nil }

	canvas, _ := paintedTexts(state)
	hit, ok := hitByID(canvas, hitGitHub)
	if !ok {
		t.Fatal("the window bar does not paint a GitHub button")
	}
	if hit.Label != state.messages.LabelGitHub || hit.Hint != state.messages.LabelGitHub {
		t.Fatalf("the button reads %q with hint %q", hit.Label, hit.Hint)
	}

	state.Click(hitGitHub)
	if len(opened) != 1 || opened[0] != aboutRepoURL {
		t.Fatalf("the button opened %v, want %q", opened, aboutRepoURL)
	}
}
