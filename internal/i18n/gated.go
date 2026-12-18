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
	"About.NewVersion":                      true,
	"About.UpdateTitle":                     true,
	"Tools.GeneralUpdate":                   true,
	"Tools.GeneralUpdateCheck":              true,
	"Tools.GeneralUpdateDescription":        true,
	"Tools.GeneralUpdateDirectRetry":        true,
	"Tools.GeneralUpdateDirectRetryNote":    true,
	"Tools.GeneralUpdateDownload":           true,
	"Tools.GeneralUpdateInstall":            true,
	"Tools.GeneralUpdateSource":             true,
	"Tools.GeneralUpdateSourceCNB":          true,
	"Tools.GeneralUpdateSourceDescription":  true,
	"Tools.GeneralUpdateSourceOfficial":     true,
	"Tools.GeneralUpdateStartup":            true,
	"Tools.GeneralUpdateStartupDescription": true,
	"Tools.UpdateAvailableFmt":              true,
	"Tools.UpdateBlockedBySystem":           true,
	"Tools.UpdateChecking":                  true,
	"Tools.UpdateConfirmDescriptionFmt":     true,
	"Tools.UpdateConfirmSubmit":             true,
	"Tools.UpdateConfirmTitle":              true,
	"Tools.UpdateDebDescriptionFmt":         true,
	"Tools.UpdateDialogDescriptionFmt":      true,
	"Tools.UpdateDialogTitleFmt":            true,
	"Tools.UpdateDownloadInterrupted":       true,
	"Tools.UpdateDownloadingTitleFmt":       true,
	"Tools.UpdateFailedBodyFmt":             true,
	"Tools.UpdateFailedFmt":                 true,
	"Tools.UpdateFailedTitle":               true,
	"Tools.UpdateInstall":                   true,
	"Tools.UpdateInstallDescriptionFmt":     true,
	"Tools.UpdateInstalling":                true,
	"Tools.UpdateInstallingTitleFmt":        true,
	"Tools.UpdateLater":                     true,
	"Tools.UpdateLatestFmt":                 true,
	"Tools.UpdateNoReleaseText":             true,
	"Tools.UpdateNotesEmpty":                true,
	"Tools.UpdateNotesLabel":                true,
	"Tools.UpdateNoticeAction":              true,
	"Tools.UpdateNoticeDetail":              true,
	"Tools.UpdateOpenPage":                  true,
	"Tools.UpdateRestarting":                true,
	"Tools.UpdateSkip":                      true,
	"Tools.UpdateVerifying":                 true,
	"Tools.UpdateWhyNoPackage":              true,
	"Tools.UpdateWhyNoPolkit":               true,
	"Tools.UpdateWhyNotUserInstall":         true,
	"Tools.UpdateWhyNotWritable":            true,
	"Tools.UpdateWhyPackageUnknown":         true,
	"Tools.UpdateWhySystemInstall":          true,
	"Tools.UpdateWhyTranslocated":           true,
	"Tools.UpdateWhyUnsigned":               true,
	"TrayCheckUpdates":                      true,
}

var communityGatedPaths = map[string]bool{
	"About.CommunityTitle":    true,
	"About.Discord":           true,
	"About.Docs":              true,
	"About.Issues":            true,
	"About.Join":              true,
	"About.ProjectTitle":      true,
	"About.QQ":                true,
	"About.QQDescription":     true,
	"About.Repo":              true,
	"About.Viva":              true,
	"About.WeChat":            true,
	"About.WeChatDescription": true,
}
