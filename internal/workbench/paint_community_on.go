// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build !nocommunity

package workbench

import "motty/internal/workbench/icons"

// The community marks, as a plain build paints them: the QQ/WeChat/Discord and
// GitHub logos from the generated icon set. A -tags nocommunity build replaces
// them (see paint_community_off.go), which leaves the brand marks unreferenced
// and dropped from that binary; the icons' NOTICE stays true for this build.
var (
	communityQQMark      = icons.Qq
	communityWeChatMark  = icons.Wechat
	communityDiscordMark = icons.Discord
	communityGitHubMark  = icons.Github
)
