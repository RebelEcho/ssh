//go:build noupdates

package releases

import "embed"

// The custom build hides the Updates page and carries none of the published
// release notes, so its copies are empty and no release-note copy reaches the
// binary.
var Notes embed.FS

var Dates string
