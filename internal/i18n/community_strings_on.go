//go:build !nocommunity

package i18n

const communityStringsGated = false

// init restores upstream update/community copy that the custom build omits.
func init() {
	englishAbout.CommunityTitle = "Community"
	englishAbout.QQ = "QQ group"
	englishAbout.QQDescription = "Group 1131573299: questions, feedback and chat."
	englishAbout.WeChat = "WeChat group"
	englishAbout.WeChatDescription = "Open the Tencent Doc and scan the QR code to join."
	englishAbout.Discord = "Discord group"
	englishAbout.Issues = "Report an issue"
	englishAbout.ProjectTitle = "Project"
	englishAbout.Repo = "Source repository"
	englishAbout.Docs = "Website and docs"
	englishAbout.Viva = "Viva"
	englishAbout.Join = "Join"
	chineseAbout.CommunityTitle = "加入交流"
	chineseAbout.QQ = "QQ 群"
	chineseAbout.QQDescription = "群号 1131573299：提问、反馈和闲聊。"
	chineseAbout.WeChat = "微信群"
	chineseAbout.WeChatDescription = "点开腾讯文档，扫码加入。"
	chineseAbout.Discord = "Discord 交流群"
	chineseAbout.Issues = "问题反馈"
	chineseAbout.ProjectTitle = "项目"
	chineseAbout.Repo = "开源仓库"
	chineseAbout.Docs = "官网与文档"
	chineseAbout.Viva = "Viva"
	chineseAbout.Join = "加入"
	traditionalAbout.CommunityTitle = "加入交流"
	traditionalAbout.QQ = "QQ 群"
	traditionalAbout.QQDescription = "群號 1131573299：提問、回饋和閒聊。"
	traditionalAbout.WeChat = "微信群"
	traditionalAbout.WeChatDescription = "點開騰訊文件，掃碼加入。"
	traditionalAbout.Discord = "Discord 交流群"
	traditionalAbout.Issues = "問題回饋"
	traditionalAbout.ProjectTitle = "專案"
	traditionalAbout.Repo = "開源倉庫"
	traditionalAbout.Docs = "官網與文件"
	traditionalAbout.Viva = "Viva"
	traditionalAbout.Join = "加入"
}
