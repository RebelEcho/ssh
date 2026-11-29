// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build nocommunity

package workbench

import "motty/internal/workbench/icons"

// A -tags nocommunity build never paints the community or project cards, nor
// the window bar's GitHub link, so the QQ/WeChat/Discord/GitHub marks are
// replaced with Lucide's neutral link glyph. The indices in paint.go's table
// stay valid while the brand marks go unreferenced and drop out of the binary;
// the icons package and its NOTICE are unchanged for the plain build.
var (
	communityQQMark      = icons.Link
	communityWeChatMark  = icons.Link
	communityDiscordMark = icons.Link
	communityGitHubMark  = icons.Link
)
