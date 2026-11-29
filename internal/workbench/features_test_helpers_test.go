// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

package workbench

import "testing"

// skipWithoutUpdateUI skips a test that asserts the update rows, the toolbar
// indicator or the automatic check. A -tags noupdates build removes those
// controls and never arms the timer, so the test has nothing to drive. The
// update dialog and install logic are still reachable by ID in that build and
// keep their own tests; only the visible-control tests are skipped here.
func skipWithoutUpdateUI(t *testing.T) {
	t.Helper()
	if updatesDisabled {
		t.Skip("update controls are compiled out")
	}
}

// updateMenuItemCount is how many trailing menu entries the -tags noupdates
// build drops. The tray tests use it to keep their expected footer in step with
// the MenuItems the build actually offers.
func updateMenuItemCount() int {
	if updatesDisabled {
		return 1
	}
	return 0
}
