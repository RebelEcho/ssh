//go:build !noupdates

package update

// Feed is the GitHub release the project publishes its builds to.
const Feed = "https://api.github.com/repos/t8y2/motty/releases/latest"

// MirrorFeed is the copy of the newest release on the download host. Unlike
// Feed it names every file with its size and SHA-256, which is what a download
// is checked against.
const MirrorFeed = "https://dl.motty.page/latest.json"

// VivaFeed is the signed Ed25519 feed an installed copy moves to: the same
// release data as MirrorFeed, in the format github.com/vivaui/viva/update
// reads, with a patch per asset. It is published beside MirrorFeed while old
// versions still read that one; see the update ADR.
const VivaFeed = "https://dl.motty.page/viva/latest.json"

// releaseTagURL is the human page for a version on the project's GitHub.
func releaseTagURL(version string) string {
	return "https://github.com/t8y2/motty/releases/tag/v" + version
}

// releaseNotesURL is the GitHub API entry whose body carries release notes.
func releaseNotesURL(version string) string {
	return "https://api.github.com/repos/t8y2/motty/releases/tags/v" + version
}
