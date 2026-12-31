// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build !noupdates

// Build-feature gate. The plain build keeps every upstream feature; see
// features_updates_off.go for the -tags noupdates variant. The constant is
// folded by the compiler, so a disabled path costs nothing at run time.

package workbench

// updatesDisabled reports whether this build hides the updater: its startup
// check, the About rows, the toolbar indicator and the tray menu item.
const updatesDisabled = false

// updateSearchHint is the search hint for the update row; a noupdates build
// carries no feed keyword.
const updateSearchHint = "GitHub Releases dl.motty.page"
