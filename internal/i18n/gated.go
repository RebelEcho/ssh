// gated.go lists the message fields the custom build tags strip from the binary,
// so the catalog test does not ask the custom build for them.

package i18n

import "strings"

// gatedMessage reports whether path names a message the active build tags leave
// empty. The test names a field by its language first ("zh-TW.About.Docs") or
// with a leading dot (".Tools.GeneralUpdate"); the gated sets know only the
// section and the field.
func gatedMessage(path string) bool {
	for _, candidate := range []string{path, strings.TrimPrefix(path, "."), path[strings.IndexByte(path, '.')+1:]} {
		if updateStringsGated && updateGatedPaths[candidate] {
			return true
		}
		if communityStringsGated && communityGatedPaths[candidate] {
			return true
		}
	}
	return false
}

var updateGatedPaths = map[string]bool{
	"TrayCheckUpdates":                           true,
	"About.NewVersion":                           true,
	"Tools.GeneralUpdate":                        true,
	"Tools.GeneralUpdateCheck":                   true,
	"Tools.GeneralUpdateDirectRetry":             true,
	"Tools.GeneralUpdateDirectRetryNote":         true,
	"Tools.GeneralUpdateDownload":                true,
	"Tools.GeneralUpdateSource":                  true,
	"Tools.GeneralUpdateSourceOfficial":          true,
	"Tools.GeneralUpdateSourceCNB":               true,
	"Tools.GeneralUpdateStartup":                 true,
	"Tools.GeneralUpdateStartupDescription":      true,
	"Tools.GeneralUpdateAutoDownload":            true,
	"Tools.GeneralUpdateAutoDownloadDescription": true,
	"Tools.UpdateChecking":                       true,
	"Tools.UpdateLatestFmt":                      true,
	"Tools.UpdateAvailableFmt":                   true,
	"Tools.UpdateDialogTitleFmt":                 true,
	"Tools.UpdateDialogDescriptionFmt":           true,
	"Tools.UpdateDownloadDescriptionFmt":         true,
	"Tools.UpdateNotesEmpty":                     true,
	"Tools.UpdateNotesLabel":                     true,
	"Tools.ChangelogTitle":                       true,
	"Tools.ChangelogLoadMore":                    true,
	"Tools.ChangelogWebsite":                     true,
	"Tools.ChangelogPublishedOn":                 true,
	"Tools.ChangelogNew":                         true,
	"Tools.ChangelogImprovements":                true,
	"Tools.ChangelogFixes":                       true,
	"Tools.UpdateLater":                          true,
	"Tools.UpdateSkip":                           true,
	"Tools.UpdateInstall":                        true,
	"Tools.UpdateInstallDescriptionFmt":          true,
	"Tools.UpdateDebDescriptionFmt":              true,
	"Tools.UpdateRPMDescriptionFmt":              true,
	"Tools.UpdateWhyNotUserInstall":              true,
	"Tools.UpdateWhyNotWritable":                 true,
	"Tools.UpdateWhyTranslocated":                true,
	"Tools.UpdateWhySystemInstall":               true,
	"Tools.UpdateWhyNoPolkit":                    true,
	"Tools.UpdateWhyAppImage":                    true,
	"Tools.UpdateWhyNoPackage":                   true,
	"Tools.UpdateWhyPackageUnknown":              true,
	"Tools.UpdateWhyUnsigned":                    true,
	"Tools.GeneralUpdateInstall":                 true,
	"Tools.UpdateNoticeDetail":                   true,
	"Tools.UpdateNoticeAction":                   true,
	"Tools.UpdateConfirmTitle":                   true,
	"Tools.UpdateConfirmDescriptionFmt":          true,
	"Tools.UpdateConfirmSubmit":                  true,
	"Tools.UpdateDownloadingTitleFmt":            true,
	"Tools.UpdateBackgroundDescriptionFmt":       true,
	"Tools.UpdateBackgroundProgressFmt":          true,
	"Tools.UpdateBackgroundDownloading":          true,
	"Tools.UpdateDownloadingStatusFmt":           true,
	"Tools.UpdateReadyStatusFmt":                 true,
	"Tools.UpdateReadyDetail":                    true,
	"Tools.UpdateCancelDownload":                 true,
	"Tools.UpdateVerifying":                      true,
	"Tools.UpdateDownloadedTitleFmt":             true,
	"Tools.UpdateDownloadedBodyFmt":              true,
	"Tools.UpdateInstallingTitleFmt":             true,
	"Tools.UpdateInstalling":                     true,
	"Tools.UpdateRestarting":                     true,
	"Tools.UpdateFailedTitle":                    true,
	"Tools.UpdateFailedBodyFmt":                  true,
	"Tools.UpdateDownloadFailedTitle":            true,
	"Tools.UpdateDownloadFailedBodyFmt":          true,
	"Tools.UpdateBlockedBySystem":                true,
	"Tools.UpdateDownloadInterrupted":            true,
	"Tools.UpdateOpenPage":                       true,
	"Tools.UpdateNoReleaseText":                  true,
	"Tools.CatUpdates":                           true,
	"Tools.UpdateFailedFmt":                      true,
}

var communityGatedPaths = map[string]bool{
	"About.CommunityTitle":    true,
	"About.QQ":                true,
	"About.QQDescription":     true,
	"About.WeChat":            true,
	"About.WeChatDescription": true,
	"About.Discord":           true,
	"About.Issues":            true,
	"About.ProjectTitle":      true,
	"About.Repo":              true,
	"About.Docs":              true,
	"About.Viva":              true,
	"About.Join":              true,
}
