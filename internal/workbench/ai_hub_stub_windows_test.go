// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

//go:build windows

package workbench

import "testing"

// hubFixture is the POSIX shell fixture of ai_hub_test.go, which a Windows
// build does not compile. Upstream's ai_mcp_level_test.go (windows || darwin
// || linux) names it anyway, so until the fixture is split per platform a
// Windows build skips those tests here rather than failing to build the
// package.
func hubFixture(t *testing.T, mode string) (*State, *AIHub, string, string) {
	t.Helper()
	t.Skip("the MCP level tests drive the POSIX shell fixture")
	return nil, nil, "", ""
}
