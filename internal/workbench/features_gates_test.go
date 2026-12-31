// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

package workbench

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// gateTrayWindow is the minimal window the tray registers against; upstream's
// own tray tests were pruned, so the gate test carries its own copy.
type gateTrayWindow struct{ hidden bool }

func (window *gateTrayWindow) Show()        { window.hidden = false }
func (window *gateTrayWindow) Hidden() bool { return window.hidden }

// TestFeatureGatesHideWhatTheCustomBuildPromises drives the real State and
// paints the real pages, so the build tags are proven to remove the controls
// rather than merely compiling. It runs in both builds: the plain build asserts
// the controls are present, the custom build asserts they are gone.
func TestFeatureGatesHideWhatTheCustomBuildPromises(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.Click(hitSettings)
	state.selectSettingsCategory(settingsAbout)
	var canvas gfx.Canvas
	state.Paint(&canvas, gfx.Size{Width: 1400, Height: 1600})
	texts := map[string]bool{}
	for _, text := range canvas.Texts() {
		texts[text.Value] = true
	}
	m, about := state.messages, state.messages.About
	tools := m.Tools

	// The build facts and the copy button are kept in every build.
	if !texts[about.InfoTitle] {
		t.Error("the build facts disappeared")
	}
	if _, ok := hitByID(&canvas, hitAboutCopyInfo); !ok {
		t.Error("the copy-info button disappeared")
	}

	// The Updates category and its rows follow noupdates. Upstream moved the
	// update controls out of About into their own settings category.
	navHasUpdates := false
	for _, group := range settingsNavGroups {
		for _, category := range group {
			if category == settingsUpdates {
				navHasUpdates = true
			}
		}
	}
	if navHasUpdates == updatesDisabled {
		t.Errorf("nav offers the Updates category=%v, updatesDisabled=%v", navHasUpdates, updatesDisabled)
	}
	if selected := state.selectSettingsCategory(settingsUpdates); selected == updatesDisabled {
		t.Errorf("selectSettingsCategory(settingsUpdates)=%v, updatesDisabled=%v", selected, updatesDisabled)
	}
	var updatesCanvas gfx.Canvas
	state.Paint(&updatesCanvas, gfx.Size{Width: 1400, Height: 1600})
	if _, ok := hitByID(&updatesCanvas, hitSettingsUpdateCheck); ok == updatesDisabled {
		t.Errorf("update check button present=%v, updatesDisabled=%v", ok, updatesDisabled)
	}
	if texts[tools.CatUpdates] == updatesDisabled || (state.settingsCategory == settingsUpdates) != !updatesDisabled {
		t.Errorf("Updates page painted=%v, updatesDisabled=%v", state.settingsCategory == settingsUpdates, updatesDisabled)
	}
	// The saved state in a fresh test has no "off" marker, so a plain build
	// would turn the automatic check on; a noupdates build must not.
	if state.updateAtStart == updatesDisabled {
		t.Errorf("updateAtStart=%v, updatesDisabled=%v", state.updateAtStart, updatesDisabled)
	}
	if updatesDisabled && state.updateAutoDownload {
		t.Error("updateAutoDownload is on in a noupdates build")
	}
	// The plain toolbar carries the update indicator only when a version is
	// available; the custom build must never name it.
	if updatesDisabled && state.updateIndicatorVisible() {
		t.Error("the update indicator is visible in a noupdates build")
	}
	tray := NewTray(nil)
	tray.Add(state, &gateTrayWindow{})
	trayHasUpdates := false
	for _, item := range tray.Menu() {
		if item.ID == "check-updates" {
			trayHasUpdates = true
		}
	}
	if trayHasUpdates == updatesDisabled {
		t.Errorf("tray offers check-updates=%v, updatesDisabled=%v", trayHasUpdates, updatesDisabled)
	}

	// Community/project cards follow nocommunity. Paint the About page again
	// in case the Updates attempt changed the shown category.
	state.selectSettingsCategory(settingsAbout)
	paintAt(state, gfx.Size{Width: 1400, Height: 1600})
	if texts[about.CommunityTitle] == communityDisabled {
		t.Errorf("community title painted=%v, communityDisabled=%v", texts[about.CommunityTitle], communityDisabled)
	}
	if texts[about.ProjectTitle] == communityDisabled {
		t.Errorf("project title painted=%v, communityDisabled=%v", texts[about.ProjectTitle], communityDisabled)
	}
	if _, ok := hitByID(&canvas, hitAboutQQ); ok != !communityDisabled {
		t.Errorf("community link present=%v, want %v", ok, !communityDisabled)
	}

	// The fork's own facts and links are painted in every build.
	for _, label := range []string{about.Maintainer, about.BuildKind, about.ForkTitle, about.MaintainerPage, about.ForkSource, about.ForkIssues} {
		if !texts[label] {
			t.Errorf("the fork's %q is not painted", label)
		}
	}
	for _, id := range []gfx.ID{hitAboutForkMaintainer, hitAboutForkRepo, hitAboutForkIssues} {
		if _, ok := hitByID(&canvas, id); !ok {
			t.Errorf("the fork's link %v is not painted", id)
		}
	}
	if facts := aboutFacts(); !strings.Contains(facts.copyText, "maintainer: "+aboutMaintainerName) || !strings.Contains(facts.copyText, aboutForkRepoURL) {
		t.Errorf("the copied facts do not name the fork: %q", facts.copyText)
	}

	// The window bar's GitHub link follows nocommunity too.
	{
		var bar gfx.Canvas
		state.Paint(&bar, gfx.Size{Width: 1400, Height: 900})
		if _, ok := hitByID(&bar, hitGitHub); ok != !communityDisabled {
			t.Errorf("window bar GitHub link present=%v, want %v", ok, !communityDisabled)
		}
	}

	// The search index must never point at a hidden row.
	var entries []settingsEntry
	state.eachSettingsEntry(func(entry settingsEntry) { entries = append(entries, entry) })
	searchHasUpdates := false
	for _, entry := range entries {
		if entry.category == settingsUpdates {
			searchHasUpdates = true
		}
		if updatesDisabled && entry.label == tools.GeneralUpdate {
			t.Errorf("search still indexes %q", entry.label)
		}
		if communityDisabled && (entry.label == about.QQ || entry.label == about.Repo) {
			t.Errorf("search still indexes %q", entry.label)
		}
	}
	if searchHasUpdates == updatesDisabled {
		t.Errorf("search indexes the Updates category=%v, updatesDisabled=%v", searchHasUpdates, updatesDisabled)
	}
}
