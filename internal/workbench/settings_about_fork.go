package workbench

import "github.com/vivaui/viva/gfx"

// The fork's own identity, shown on the About page in every build. The page
// paints it unconditionally: the nocommunity gate hides the upstream project's
// places, not this build's.
const (
	aboutMaintainerName = "RebelEcho"
	aboutMaintainerURL  = "https://github.com/RebelEcho"
	aboutForkRepoURL    = "https://github.com/RebelEcho/ssh"
	aboutForkIssuesURL  = "https://github.com/RebelEcho/ssh/issues"
)

var (
	hitAboutForkMaintainer = tree.ID(settingsHits, "settings-about-fork-maintainer")
	hitAboutForkRepo       = tree.ID(settingsHits, "settings-about-fork-repo")
	hitAboutForkIssues     = tree.ID(settingsHits, "settings-about-fork-issues")
)

// paintForkFacts adds the maintainer and the build type to the build facts.
func (page *settingsPage) paintForkFacts() {
	m := page.state.messages
	page.pair(func() {
		page.factTile(iconStar, m.About.Maintainer, aboutMaintainerName, "")
	}, func() {
		page.factTile(iconShield, m.About.BuildKind, m.About.BuildKindValue, "")
	})
}

// paintForkLinks paints the custom build's own places to go.
func (page *settingsPage) paintForkLinks() {
	m := page.state.messages
	page.group(m.About.ForkTitle, func() {
		page.tileBox(func() {
			page.pair(func() {
				page.linkCard(hitAboutForkMaintainer, aboutRepoMark, m.About.MaintainerPage, aboutMaintainerName)
			}, func() {
				page.linkCard(hitAboutForkRepo, aboutRepoMark, m.About.ForkSource, aboutForkRepoURL)
			})
			page.pair(func() {
				page.linkCard(hitAboutForkIssues, aboutIssuesMark, m.About.ForkIssues, "")
			}, func() {})
		})
	})
}

// clickForkLink opens one of the custom build's places. It reports whether the
// identity was one of them.
func (state *State) clickForkLink(id gfx.ID) bool {
	switch id {
	case hitAboutForkMaintainer:
		state.openExternal(aboutMaintainerURL)
	case hitAboutForkRepo:
		state.openExternal(aboutForkRepoURL)
	case hitAboutForkIssues:
		state.openExternal(aboutForkIssuesURL)
	default:
		return false
	}
	return true
}

// forkCopyLines are appended to the copied build facts so a report says which
// fork it came from.
func forkCopyLines() string {
	return "maintainer: " + aboutMaintainerName + "\nfork: " + aboutForkRepoURL + "\n"
}
