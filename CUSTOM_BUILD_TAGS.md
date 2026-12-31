# Motty 定制构建标签骨架

在源码快照 `C:\Users\Admin\Desktop\motty-main` 上增加的两个编译期特性开关。
**默认构建（不带任何 tag）行为完全不变**；只有显式传入 tag 时才裁剪功能。
所有改动均为"加门 + 加条件"，没有删除/重写上游实现，因此以后 rebase 上游
代码时冲突面最小。

## 上游同步（2026-12-31）

本 fork 已合并上游 **v0.5.22**（`5b7db07c`，v0.5.22-6）到 `main`。

- Viva 钉随上游 tests.yml 同步到 `a36caca6`。
- 上游把更新管理从「关于」页拆成独立的「更新」设置分类（更新源、自动检查、自动下载、
  更新日志）。`noupdates` 构建把整个分类从导航、搜索和绘制里去掉；内嵌的
  `docs/releases/*.md` 由 `docs/releases/releases_off.go`（`//go:build noupdates`）换成空
  文件系统，否则历史发布说明里的 “Check for Updates / 检查更新” 会进入定制二进制。
- 搜索索引里的 `GitHub Releases dl.motty.page` 搜索词挪到 `updateSearchHint`
  （`features_updates_on.go` / `_off.go`）。
- 上游新增俄语 catalog，已同步门控更新/社区文案并补上 fork 的关于页字段；俄语里
  `Report a problem` 与上游 `Report an issue` 用了不同措辞以免搜索索引重复。
- 上游原生压缩传输（`sftpCompressFolders` 与压缩上传/下载菜单）与 fork 的
  「文件夹传输自动压缩打包」管线并存，各自默认关闭；两条都开时 fork 的设置优先。
- 关于页只剩版本信息 / 社区 / 项目三组加 fork 自己的事实与链接；`noupdates` 不再需要
  关于页的更新门。
- 环境备注：Go 1.27.4 的链接器在本机构建 `viva-cli` 时 panic（`bad alignment value`），
  用 `GOTOOLCHAIN=go1.26.12` 构建 `viva-cli` 与 `motty.exe` 即可。

## 上游同步（2026-12-18）

本 fork 已 rebase 到上游 **0.4.91**（tag `v0.4.91`，`a4603b30`；7 个定制提交全部重放）。

- Viva 钉随上游 tests.yml 同步到 `0e902ec8`。
- 上游 `1bec2a0e` 裁掉了 tray/launch/settings_about/window_bar_layout 等一批
  测试文件；定制门测试（`features_gates_test.go`、`chrome_test.go`）不受影响，
  自带托盘桩 `gateTrayWindow`。上游同时删掉了 `ai_mcp_level_test.go`，
  之前为 Windows 补的 `ai_hub_stub_windows_test.go` 桩已移除。
- 上游 Files 设置页改用 `demoToggleRow` 演示行，"传输"组挪到独立分组；
  「文件夹传输自动压缩打包」开关跟随放在 `FilesClearCompleted` 之后。
- 工具栏 SFTP 组新增 locate-from-terminal 按钮，GitHub 按钮的 nocommunity 门保持有效。

## 上游同步（2026-12-10）

本 fork 已 rebase 到上游 **0.4.72**（upstream/main，base `1b9497bc` 起的
8 个定制提交全部重放）。注意：

- Viva 钉到上游当前配对提交 `96a6e96b`（tests.yml 里的 `314cc117` 已滞后，
  缺 `MenuItems.Align` 等新 API；motty main 与 viva main 同步演进）。
- 上游把 `FilesClearUploads` 重命名/扩展为 `FilesClearCompleted`
  （清除上传+下载记录），`sftp_clear_uploads` JSON 键保持兼容；定制管线
  的 `sftp_transfer_archive` 设置键不变。
- `compressCommand` 签名变为 `(directory, []string, destination)`，
  管线调用已同步。
- 上游在窗口工具栏新增 terminal-only / app-navigation 按钮，GitHub 按钮
  的 nocommunity 门保持有效。

## 两个 tag

| tag | 作用 |
| --- | --- |
| `noupdates` | 关闭启动自动更新检查；从 About 页移除"更新"组、工具栏更新按钮、托盘"检查更新…"、设置搜索索引里的更新行；诊断报告如实标注关闭 |
| `nocommunity` | 从 About 页移除"加入交流"和"项目"两组卡片及其设置搜索索引；从窗口工具栏移除 GitHub 链接按钮；QQ/微信/Discord/GitHub 品牌图标不编译进定制二进制（改为中性 link 图标占位，索引不变） |

## 构建

Viva 以 `replace ../viva` 引用，必须与本仓库同级（CI 钉在 commit
`b036c884fa0720f708c6cf3c22cc3ce6712fa728`）。Go ≥ 1.26.11。

```bash
# 定制版：两个特性都裁剪
make TAGS=noupdates,nocommunity check
go build -tags 'noupdates,nocommunity' -o motty-custom ./cmd/motty

# 只关更新，保留社区卡片
make TAGS=noupdates run

# 上游原版（不带 TAGS）
make check
```

`Makefile` 把 `TAGS` 透传到 `go vet` / `go test` / `go run(appaudit)` /
`go build(head)` / 所有 race 分片。`head` 目标会把 TAGS 追加到它固有的
`vivahead,dev` 之后；`dev` 测试目标同理。`TAGS` 为空时所有命令与改动前一致。

## 仓库与在线编译

代码已推送到 **https://github.com/RebelEcho/ssh**（分支 `main`）。
`.github/workflows/online-build.yml` 在每次 push / PR 上自动编译并验证：

- 三个平台矩阵：Linux amd64 / Windows amd64 / macOS arm64
- 每个平台按 CI 钉的 `VIVA_REF` 把 Viva checkout 到 `../viva`（与 `go.mod` 的 replace 对应）
- `gofmt` 检查 → `go vet`（plain + custom）→ 分别构建两种二进制 → 跑门测试 → 上传产物

在线编译结果：https://github.com/RebelEcho/ssh/actions/runs/46210909346（3/3 平台通过）。
仓库里的 `tests.yml` 是上游全量分片测试套件，也会随 push 触发；其中若干
workbench 分片会因本机/CI runner 的字体度量与文件系统差异出现个别失败，
与本 tag 改动无关（plain 构建同样失败，见下）。

## 门（gate）机制

`internal/workbench/features_*.go` 是四个小文件，每个用 `//go:build` 定义同一个
编译期常量：

- `features_updates_on.go` / `features_updates_off.go` → `updatesDisabled`
- `features_community_on.go` / `features_community_off.go` → `communityDisabled`

常量是 `const`，Go 编译器会做死代码消除：被门住的路径在定制构建里不产生
运行时开销，也不改变函数签名（不需要 stub 函数、不需要重复 200 行更新逻辑）。

调用点（全部是最小 diff 的 `if !gate` 包裹或常量短路）：

| 文件 | 改动 |
| --- | --- |
| `sftp_extra.go` | 恢复保存状态时 `updateAtStart = !updatesDisabled && …`，即使旧配置写着"on"也不启用 |
| `connection.go` | 启动调度块加 `!updatesDisabled` |
| `settings_about.go` | 用 `!updatesDisabled` 包住更新组，用 `!communityDisabled` 包住社区/项目组 |
| `settings_search.go` | 搜索索引与页面声明同步裁剪（否则会跳向页面上不存在的锚点） |
| `toolbar_dock.go` | 工具栏更新按钮不再入列 |
| `tray.go` | 托盘菜单不再追加 "check-updates" 项 |
| `launch.go` | 未改：手动触发的底层逻辑 `checkForUpdatesWithClient` 保留（更新对话框/安装测试仍通过 ID 驱动它）。上述 6 个 UI 入口被门住后，定制构建里没有任何路径会主动调用它 |
| `diagnostics.go` | 诊断报告按 `!updatesDisabled` 如实反映 |

`internal/update` / `internal/selfupdate` / `internal/updatesign` 等底层包**保留**：
`update.Current` 被 About 页当版本号用，对话框代码与 State 交织，删包连带面大、
收益小。定制版二进制里留少量死代码，但**没有任何路径会主动访问更新 feed**。

## 测试

- `features_gates_test.go`：新测试，在**两种构建下都跑**，真实驱动 State 并绘制
  页面，断言"该出现的出现 / 该消失的消失"；纯构建验证门确实生效，而非仅能编译。
- `features_test_helpers_test.go`：托盘测试用的 `updateMenuItemCount()` 小工具。
- `launch_test.go` / `tray_test.go` / `settings_about_test.go`：把受影响的断言改成
  跟随同一个门常量；6 个"断言可见更新控件 / 自动间隔检查"的测试
  （`TestCheckingForUpdatesOffersTheDownloadOfANewerVersion`、
  `TestASkippedVersionStaysQuietAtStartupButNotWhenAsked`、
  `TestAnAvailableUpdateStaysInTheBarUntilThereIsNone`、
  `TestTheAutoCheckIsOnByDefault…`、`TestTheAutoCheckAsksAgainAfterItsInterval`、
  `TestUpdateCheckOffersDirectRetryWhenProxyUnavailable`）以及托盘的
  `TestChoosingCheckForUpdates…` 在定制构建里通过 `skipWithoutUpdateUI(t)`
  跳过。更新对话框与安装的 ~20 个测试仍照常运行（它们按 ID 驱动，与 UI 是否
  绘制无关）。上游测试代码主体保留，定制构建不会因子虚乌有的控件而失败。

## 已验证（Windows，Go 1.27.4 + Viva 钉死 commit）

见本任务末尾的实测输出。核心结论：

- `go build ./cmd/motty`（plain）与 `go build -tags noupdates,nocommunity ./cmd/motty`（custom）均通过
- `go vet -tags … ./...`、`go vet -tags dev,… ./internal/workbench`、headless head 构建均通过
- 新门测试在**两种构建下都 PASS**（真实绘制页面，证明控件确实被隐藏）
- 95 个更新/托盘/关于相关测试在 custom 下全部 PASS（6 个 UI 断言测试按设计 Skip）
- `./...`（除 `tools/releaseprep`）在 custom 下 PASS
- `gofmt -l` 对所有改动文件为空

**全量 `internal/workbench` 套件在这台 Windows 机器上跑不到干净的全绿**，但与本改动无关：

- **6 个测试**在**隔离运行**下于 plain 与 custom 构建中**逐字同样失败**：
  `TestAIScrollbarKeyboardAndAccessibleValue`、`TestRemoteToolsManageContainers`、
  `TestRemoteNativeWindowDoesNotBlockTheWorkbenchAndKeepsItsServer`、
  `TestRemoteNativeWindowDialogsArePageControls`、
  `TestLocalListShowsApplicationBundlesWithTheirSystemIcon`（找 `.app` bundle）、
  `TestLocalSFTPSpecialFileHasNoEditorAction`（本地特殊文件）。它们不引用任何被门控的
  符号；plain 构建里所有门都折叠成 no-op（`!false && X` ≡ `X`），非测试行为与上游
  逐字等价，故失败源于本机渲染/字体度量与 POSIX 文件系统假设等环境差异。
- 即使**单独运行一个**全量套件（无并发、内存 9 GB）仍会
  `fatal error: out of memory`（Windows `VirtualAlloc ... errno=1455`，提交内存上限），
  约 692 秒后崩溃。这与上游 CI 的**分片**策略（`make race-workbench` 按测试名 hash
  切片）一致：整包一次跑完本就不是本机构建支持的方式。

`tools/releaseprep` 的失败同样与 tag 无关：该测试要求干净 git 工作树，而本快照无
`.git` 且带未跟踪的 `docs/releases/0.1.7.md`；plain 构建下同样失败（已复核）。

## 后续步骤的落实情况（本轮）

原"尚未做"清单逐条处理，**图标与名称按用户要求保留不动**：

1. **白标与合规**：`viva.toml` 的 `[app].name`/`id` 与应用图标**保留**；
   LICENSE 第 4 条通过根目录 `NOTICE` 的 fork 修改声明 + README 顶部的
   Fork notice 落实；README（三语）、`docs/`、`website/` 中指向上游仓库
   （t8y2/motty）、官网（motty.page）、社区群（QQ/微信/Discord/LinuxDo）、
   上游包管理器 tap 的链接已改指向本 fork 或删除；`docs/release.md` 加注
   上游镜像设施不属于本 fork。第 6 条（"Motty"名称/logo 不在授权内）为
   上游许可条款本身，fork 注明归属、不作主张。
2. **彻底删除更新入口**：`cmd/motty` 新增 `selfUpdateGate` 门
   （`updates_gate_on/off.go`），`noupdates` 构建不再分发
   `apply-update`/`install-deb` 子命令、不装配 `updater()`（返回 nil，
   更新对话框按 ID 驱动的测试不受影响，它们注入自己的 Updater）。
   图标声明未删：品牌图标在 plain 构建中仍在使用，`icons/NOTICE` 保持
   为真；定制构建经 `paint_community_{on,off}.go` 把四个品牌图标映射换成
   Lucide 的中性 link 图标，品牌 SVG 随之不被引用、不进定制二进制。
3. i18n 字符串**维持故意保留**（UI 不渲染即可；删字段要动 struct + 三份
   catalog + 重新生成，rebase 冲突面大、收益为零）。
4. **传输自动压缩打包/解压已实现**（运行时设置，默认关闭，两种构建都有）：
   见下节。

## 文件夹传输打包管线（sftp_transfer_archive.go）

设置 → 文件 → "文件夹传输自动压缩打包"（`sftp_transfer_archive`，默认关）：

- **上传**（文件夹、非 Windows 主机）：本地用 Go 标准库打包成单个
  `tar.gz`（隐藏名 `.motty-transfer.<名>.<序号>.tar.gz`）→ 走普通单文件
  上传 → 完成后在服务器执行 `tar -xzf` 解包并删除归档（带工具/目标存在
  检查，复用压缩命令的原子发布与错误前缀）。
- **下载**（文件夹、非 Windows 主机）：服务器端用原压缩命令产归档 →
  下载到本地临时目录 → 完成后本地解包到目标目录并删除归档
  （解包拒绝 `..`/绝对路径逃逸）。
- 单文件、符号链接、Windows 主机保持原路径；失败/取消会尽力清理两侧
  的临时归档。注意：一次只跟踪一个管线流（与压缩对话框同单通道设计）；
  中断的归档传输由 worker 恢复后不再自动解包（已废弃的清理路径）。
- 每阶段经序号防串台，命令走面板自己的 SSH 连接，30 分钟超时。

## 新增/修改文件清单

新增：
- `internal/workbench/sftp_transfer_archive.go`（打包管线）与 `sftp_transfer_archive_test.go`
- `internal/workbench/paint_community_on.go` / `paint_community_off.go`（品牌图标门）
- `cmd/motty/updates_gate_on.go` / `updates_gate_off.go`（更新入口门）
- `internal/workbench/features_updates_on.go`
- `internal/workbench/features_updates_off.go`
- `internal/workbench/features_community_on.go`
- `internal/workbench/features_community_off.go`
- `internal/workbench/features_gates_test.go`
- `internal/workbench/features_test_helpers_test.go`

修改（最小 diff）：
`Makefile`、`sftp_extra.go`、`connection.go`、`settings_about.go`、
`settings_search.go`、`toolbar_dock.go`、`tray.go`、`diagnostics.go`、
`launch_test.go`、`tray_test.go`、`settings_about_test.go`；本轮另改
`toolbar_settings.go`（工具栏目录门）、`workbench.go`（点击门 + 新设置）、
`transfer_center.go`（完成钩子）、`sftp.go`（队列钩子/泵/视图字段）、
`paint.go`（图标映射）、`persist.go`（设置持久化）、`chrome_test.go`、
`window_bar_layout_test.go`、`cmd/motty/main.go`、i18n 三份 catalog 与
`terminal_tools.go`、`NOTICE`、`README*.md`、`docs/`、`website/` 链接清理
