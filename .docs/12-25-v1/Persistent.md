# Persistent：Quick Input v0.3.0（变量系统、Linear 三栏重构、性能调优、现代 CI/Release）

- **状态**：DONE
- **Branch**：`feat/v0.3.0`（已 squash 合入 `main`：`6bfc050`，已删除本地分支）
- **Worktree**：无
- **CI Mode**：`github-actions`
- **开始时间**：2026-12-25 13:41 +0800
- **最近更新**：2026-12-25 14:22 +0800
- **用户时长与截止时间**：13:41~14:30（49 分钟，至少利用 90% 即 ≥14:25 后收尾，不得晚于 14:30）
- **最近时间提醒**：14:22 +0800，命令行 `date`
- **当前轮次与阶段**：DONE（v0.3.0 已合入、推送、CI 全绿并发布 GitHub Release）
- **本次登记的临时产物**：`temp/snapshots/`（已清理）

## 1. Goal

- **原始目标**：
  1. 支持变量系统：预设中的 `{{...}}` 输入前填写，支持 `{{date}}` / `{{time}}` / `{{datetime}}` 内置变量，以及 `!` 标志鼠标悬浮提示信息。
  2. 优化性能与大规模调优项目性能和消耗。
  3. 持续优化日常使用体验。
  4. 参考 Linear UI 质感标准，彻底重构前端信息架构与视觉质感（明暗双主题跟随系统，中性灰阶 + 1px 细边框 + 单一克制强调色）。
  5. 在不影响核心功能的前提下清除死代码、重构低质架构、减少重复代码。
  6. 提交并推送代码（含原有 `.docs/Project.example.md` 与 `chore(workflow)` 提交），优化 CI 性能与耗时，现代化调整 Release 发布流程与安装部署方式，发布为 `v0.3.0`。
- **明确约束与范围**：
  - 本机 WSL Linux x86_64，无 Windows 运行环境；Windows 产物由 GitHub Actions 构建与发布。
  - 纯 Go + MyGo v0.7.4 原生 UI，`CGO_ENABLED=0`，不得引入新依赖或升级已锁定 SDK/依赖。
  - 保留核心业务能力：分组/标签、手动拖动排序、未分组显示开关、批量操作、全局快捷键切换、剪贴板备份恢复、单实例唤醒。
  - Commit 描述使用中文，标准英文 Conventional Commits 类型前缀。

## 2. 全局认知

- **已确认事实**：
  - `.docs/Project.example.md` 已提交于 `main`（`08b1094`）。
  - 本机 Go 1.27.3 + MyGo v0.7.4，`gh` 已登录 `Evan-1777`。
  - 经 `pprof` 验证，`store.ListSnippets` 与 `varBadge`/`countText` 是真实 CPU/分配热点，已全部修复。
  - MyGo `ui.Context.SetTheme` 直接持有指针不修改字段，缓存明暗双主题安全无副作用。
  - MyGo `ui.List` 内部包裹行点击事件，业务行内不得调用 `row.Clicked()` 否则拦截选择。
  - MyGo `Handle.Focus(c)` 在多窗口/测试器重建场景必须显式传入 `*ui.Context`。
- **关键决策**：
  - 变量引擎置于 `internal/app/vars.go`，零正则单遍解析，预分词线性渲染。
  - `store.hydrateTags` 改为先读标签映射再纯整数扫描 `snippet_tags`（并在 `<32` 行过滤时使用 `IN (...)`）。
  - 管理窗口采用 `ui.Split` 三栏工作台（`204px` / `316px` / 弹性右栏），默认 `1040×660`、最小 `820×500`。
  - 发布产物改为 `.exe` + `.zip` + `SHA256SUMS.txt`，配合 `scripts/install.ps1` 与 `CHANGELOG.md` 自动提取说明。

## 3. 当前进度

| 交付标准 | 当前结果与证据 | 尚缺什么或受何阻碍 |
|---|---|---|
| 变量系统与 `!` 悬停提示 | 已实现并通过全部单测与 UI 测试（含 `{{{name}}}`、中文标点、`Shift+Tab`、`Ctrl+Enter`、`Esc`、实时预览） | 无 |
| Linear 三栏 + 命令面板重构 | 已按新安装的 `.ui-design` (`ui-design-mono` v0.4.0) 全面重构：OKLCH 精确 Hex 色板、12/8/6/9999 圆角、1.75 图标描边、等宽计数、40px 齐平顶栏、围合圆角工作区、可收起侧栏（`Ctrl+B`）、胶囊分组切换器、浅色轻投影/深色无投影；全部 14 张 light/dark/edge PNG 截图已复核 | 无 |
| 性能调优与基准测试 | `ListSnippets(200)` 3.78ms→0.34ms（11.2×，分配 8,232→941，内存 -67.3%）；`ListSnippets(1000)` 3.20ms→1.58ms（2.0×，分配 27,289→6,387，内存 -43.4%）；`BatchMoveGroup(50)` 367µs→98µs（分配 512→15）；`ReorderSnippets(200)` 911µs→121µs（7.5×）；`Filter(200)` 55µs→8.1µs（缓存命中 8.4ns / 0 alloc）；`OverlayFrame200` 121µs / 9 allocs；`ManagerFrame200` 263µs / 79 allocs；`parseTemplate` 1.07µs，`resolveTemplate` 313ns | 无 |
| 死代码清理与架构重构 | 删除 `filteredSnippets`/`resolveTemplate`（移至测试）、`groupedOnly`、`App.insert`、无用 JSON 标签、`fillState.valueMap`、`snippetIDsOf`、零引用 `Group.CreatedAt`/`Tag.CreatedAt`/`Snippet.UpdatedAt` 与 `palette.InfoSoft`/`InfoBorder`；`store` 消除 `scanSnippet` 闭包与 `hydrateTags` 冗余 `JOIN`，`ListSnippets` 去掉 `LEFT JOIN` 共享组名引用；抽出 `tagPillToggle` 与 `snippetMatches`/`hasFilterMatchIndexed`；`internal/` 硬编码色值归零 | 无 |
| 日常体验修复 | 修复底部「设置」整行可点击、读屏去重、复制 1.5s 自动恢复、详情页复制保留未填自定义占位符、未保存草稿关闭/切换与中栏误点切行高亮保护、已有标签输入自动绑定、中栏已选标签一键清除条、选中行 `varBadge` 独立底色边框、编辑器底栏 `44px` 齐平、820px 最小窗徽章截断与编辑区折行、确认按钮明确标注操作对象 | 无 |
| 现代 CI/Release 与部署 | `.github/workflows/build.yml`、`scripts/install.ps1`、`CHANGELOG.md`、`README.md`、`mygo.json`（`0.3.0`）已合入并实测通过 | 无 |
| v0.3.0 发布 | GitHub Actions `51738446327`（`check` 2m05s / `windows` 2m14s / `release` 22s）与 `main` CI `51738439212` 全绿；Release `v0.3.0` 已发布 3 个产物 | 无 |

## 4. 迭代历史

| 轮次 | 成果与验证证据 | 复盘结论及后续决策 |
|---|---|---|
| R1 | 完成基线基准与 `store.go` N+1 修复/WAL/索引/批量更新，实现 `vars.go` + `vars_test.go` | `ListSnippets(200)` 提速 5.4×；修复旧库迁移顺序与 `\r\n` 判断 |
| R2 | 完成 Linear 缓存主题、图标、`infoTip`、过滤缓存、三栏管理台与命令面板 | 修复 `ui.List` 行点击吞选与 `ui.Field` 焦点绑定 |
| R3 | 生成明暗双主题 10 张 PNG 截图并补充变量/提示测试 | 修复设置页重复空 `ui.Column`、暗色提示卡低对比度、`{{datetime}}` 换行、`Handle.Focus(c)` 多窗 panic |
| R4 | 清理死代码，合并 `sidebarInput`，新增管理台快捷键（`Ctrl+N/F/E/S`）、未保存状态与跨分组空态跳转，优化 Windows 轮询 10ms→4ms | `-race` 全绿 |
| R5 | 升级 `mygo.json` 为 `0.3.0`，改造并行 CI/Release、编写 `scripts/install.ps1`、`CHANGELOG.md`、`README.md` | YAML 校验通过 |
| R6 | 增加 `ListSnippets1000`、`OverlayFrame200`、`ManagerFrame200` 基准及边缘截图（批量/最小窗/跨组跳转） | 消除重复“取消选择”、优化默认分栏比例与空态按钮层次 |
| R7 | `pprof` CPU/内存分析驱动 `hydrateTags` 纯整数扫描 + 预格式化 `badgeLabel`/`strconv.Itoa` | `ListSnippets(200)` 再提速至 559µs，`OverlayFrame200` 降至 9 allocs/帧 |
| R8 | 合并 `sidebarNavRow` 与 `menuBtn`，修复 `{{{name}}}`，补齐边界测试 | `internal/app` 覆盖 83.4%，`internal/store` 82.1%，全检查通过 |
| R9 | 结构化瘦身 `store.go`、`vars.go`、`filter.go`、`app.go`、`widgets.go`、`view_*.go`；改用下标渲染消除 `valueMap()`、`chooseSnippet` 走内存索引、编辑器模板缓存、修复「设置」整行点击/未保存保护/复制恢复/已有标签绑定/已选标签条 | 覆盖率提升至 `app` 84.3%、`store` 82.6%；`OverlayFrame200` 降至 120µs |
| R10 | 读取新安装的 `.ui-design` (`ui-design-mono` v0.4.0)，精确转换 OKLCH 语义色板与圆角/密度/描边/投影规范，重构围合圆角工作区、胶囊分组切换器、托盘与标识、`tnum` 等宽计数、`Ctrl+B` 可收起侧栏、具体删除确认按钮；补齐 `install.ps1` TLS 1.2 与严格校验 | 全部 14 张 PNG 截图审阅修复 820×500 徽章截断、编辑区一屏布局、820px 分组/标签折行与读屏重名 |
| R11 | `pprof` 定位并消除 `store.hydrateTags` 逐条切片扩容与 `scanSnippet` 逐行 `int64` 堆分配，改用连续标签池与 `GroupID` 指针池 | `ListSnippets(200)` 再降 582 allocs（8,232→2,725）；`ListSnippets(1000)` 再降 2,976 allocs；`app` 覆盖 84.5% |
| R12 | 再次 `pprof` 发现并消除 `scanSnippet` 方法值闭包、`hydrateTags` 冗余 SQL `JOIN`/`ORDER BY`、`ListSnippets` 冗余 `LEFT JOIN groups` 与零引用 `CreatedAt`/`UpdatedAt` 字段；修复详情页复制清空自定义占位符、选中行 `varBadge` 融底与编辑器底栏 `48px→44px` 未齐平 | `ListSnippets(200)` 再降至 `338.6µs / 941 allocs`（11.2×，-88.6% 分配）；`ListSnippets(1000)` 降至 `1.58ms / 6,387 allocs`；截图复核确认视觉修复 |
| R13 | 修复脏草稿误点中栏其他行导致高亮与编辑对象不一致的缺陷；静态扫描清理零引用 `palette.InfoSoft`/`InfoBorder`、抽出共用 `tagPillToggle`、将纯测试函数移至 `*_test.go`、补 `store_test.go` 的 `GroupName` 与 `COLLATE NOCASE` 标签顺序断言 | 覆盖率 `app` 84.4%、`store` 83.7%；`go vet` / `mygo vet` / `-race` / Windows 交叉编译 / `git diff --check` 全绿 |

## 5. 恢复上下文

- **工作现场**：全部代码与配置改动已通过 squash merge 合入 `main`（`6bfc050`）并推送标签 `v0.3.0`，本地分支 `feat/v0.3.0` 已清理。
- **待处理事项**：无（待用户在 Windows 11 实机核对热键、托盘与剪贴板粘贴链路）。
- **恢复第一步**：已归档，勿重启。

## 6. 交付记录

- **实际成果**：发布 Quick Input `v0.3.0`（`https://github.com/Evan-1777/Quick_Input/releases/tag/v0.3.0`），含 `QuickInput-v0.3.0-windows-amd64.exe`、`QuickInput-v0.3.0-windows-amd64.zip` 与 `SHA256SUMS.txt`；完成变量系统、`ui-design-mono` v0.4.0 三栏工作台与命令面板重构、死代码与无用字段清理、`pprof` 深度优化（200 条读取提速 11.2×、分配 -88.6%）、并行 CI 与 PowerShell 一键安装脚本。
- **回归测试结论**：本地 `gofmt` / `go vet` / `go tool mygo vet` / `go test -race -cover -count=1 ./...`（`app` 84.4%、`store` 83.7%）/ `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...` 全绿；云端 `51738446327`（`v0.3.0`）与 `51738439212`（`main`）全部 success。
- **遗留问题**：Linux 开发机无法实机验收 Windows 11 全局热键、托盘、混合 DPI 定位与剪贴板粘贴链路（待用户实机核对）；GitHub Actions 存在 `actions/checkout@v4` 等 Node.js 20 弃用提示，后续可升级至 Node 24 版 actions。
- **完成日期**：2026-12-25
