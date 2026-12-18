//go:build noupdates

package update

// The noupdates build never reaches the network, so it carries no feed URLs.
const (
	Feed       = ""
	MirrorFeed = ""
	VivaFeed   = ""
)

func releaseTagURL(string) string   { return "" }
func releaseNotesURL(string) string { return "" }
