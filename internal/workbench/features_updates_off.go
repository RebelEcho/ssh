// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build noupdates

// A -tags noupdates build removes the updater from the interface and stops the
// automatic check. The update packages stay in the binary (the version string
// and dialog code are still referenced), but nothing reaches the network on its
// own and no update control reaches the user. See features_updates_on.go for
// the plain build.

package workbench

const updatesDisabled = true

// updateSearchHint is the search hint for the update row; a noupdates build
// carries no feed keyword.
const updateSearchHint = ""
