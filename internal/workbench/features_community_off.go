// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build nocommunity

// A -tags nocommunity build removes the community and project cards from the
// About page. The link URLs, marks and i18n strings stay in the catalogs (Go
// keeps them; deleting fields from three language catalogs would only create
// rebase conflicts), but nothing paints them.

package workbench

const communityDisabled = true
