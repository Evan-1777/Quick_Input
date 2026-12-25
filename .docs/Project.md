# Project

> 项目的单一事实来源，供 Agent 动手前建立全局认知。定位与设计原则见 `SCOPE.md`，工作流规则见 `AGENTS.md`。

## 概述

- **定位**：Windows 11 个人桌面效率工具，全局快捷键唤出悬浮命令面板，按分组与标签检索预设文本、填写模板变量并直接粘贴到原输入位置，常驻系统托盘并提供三栏管理工作台。
- **阶段**：v0.3.0（2026-12-25），完成变量系统（内置 `{{date}}`/`{{time}}`/`{{datetime}}` + 自定义 `{{变量名}}` 内联填写 + `!` 语法悬停卡）、`ui-design-mono` v0.4.0 三栏工作台与命令面板重构、死代码与无用字段清理、`pprof` 驱动的性能调优，以及并行 GitHub Actions + `SHA256SUMS.txt` + `scripts/install.ps1` 发布与安装链路，待 Windows 11 实机验收
- **非目标**：跨平台发行、多用户同步、富文本或图片剪贴板备份、云存储（详见 `SCOPE.md`）

## 环境与运行

- **开发平台**：WSL Linux x86_64；产物目标 Windows 11 x64
- **工具链**：Go 1.27.3、MyGo v0.7.4（`go.mod` 的 `tool` 指令提供 `go tool mygo`）；无 Node.js / Wails / CGO 依赖
- **依赖**：`github.com/egoist/mygo v0.7.4`、`modernc.org/sqlite v1.60.1`、`golang.org/x/sys v0.48.0`（见 `go.mod`）
- **本地验证**：
  - `go test -race -cover -count=1 ./...`
  - `go vet ./...`
  - `go tool mygo vet`（无包参数，在项目根执行）
  - `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...`
  - 基准测试：`go test -run='^$' -bench=. -benchmem ./internal/store ./internal/app`
  - `go run .` 可在本机 GTK3 下启动；无 GPU 时 MyGo 自动退回 CPU 渲染
- **产物构建**：仅由 `.github/workflows/build.yml` 在 `windows-latest` 执行 `go tool mygo build -platform windows/amd64 -skip-installer`，输出单文件 `.exe`、便携 `.zip` 与 `SHA256SUMS.txt`；本机不生成发布产物
- **安装部署**：Windows 11 可通过 `scripts/install.ps1` 一键下载 Release 压缩包、执行 SHA-256 校验（启用 TLS 1.2）并安装至 `%LOCALAPPDATA%\Programs\QuickInput`
- ★ 本机 Wayland 会话下全局热键依赖桌面 portal 与已安装的桌面条目、托盘依赖 `libayatana-appindicator3`，二者不作为本地验收项，以 Windows 实机为准
- ★ `mygo.json` 固定应用名、标识符、版本（`0.3.0`）、图标与输出目录；图标源为 `build/appicon.png`
- ★ 数据库默认路径 `%APPDATA%\QuickInput\quick_input.db`；单元测试使用 `:memory:`，不触碰真实数据
- ★ 托盘图标由 `main.go` 在运行时绘制 32×32 PNG（`mono` 石墨色 `#20242C` / `#FBFCFD`），与应用标识同源，不引入额外位图资源

## 结构

```
quick-input/
├─ main.go                      # MyGo 生命周期、双窗口（580×420 / 1040×660 min 820×500）、托盘、热键回退与托盘图标
├─ mygo.json                    # MyGo 构建配置（名称/标识/版本 0.3.0/图标/输出）
├─ build/appicon.png            # 应用图标源文件
├─ scripts/install.ps1          # Windows PowerShell 一键安装/升级/卸载脚本（TLS 1.2 + SHA-256 校验）
├─ CHANGELOG.md                 # 版本更新日志（Release 自动提取）
├─ README.md                    # 项目说明、安装方式与快捷键参考
├─ internal/
│  ├─ store/store.go            # SQLite WAL/NORMAL/索引、建表与迁移、CRUD、连续标签池与共享 GroupName 回填、批量事务与设置
│  ├─ platform/
│  │  ├─ platform.go            # Paster 接口与剪贴板恢复判定
│  │  ├─ paste_windows.go       # Win32 前台快照、剪贴板替换与 Ctrl+V 合成
│  │  ├─ paste_win32.go         # Win32 声明与助手（4ms 轮询，仅 windows）
│  │  └─ paste_stub.go          # 非 Windows 空实现
│  └─ app/
│     ├─ app.go                 # 应用状态、数据版本索引、窗口编排、CRUD、快捷键切换与粘贴链路
│     ├─ vars.go                # 零正则单遍模板解析与下标切片渲染（date/time/datetime + 自定义变量）
│     ├─ filter.go              # 纯函数：预计算搜索元数据、过滤缓存、零分配匹配、分组循环与方括号解析
│     ├─ theme.go               # ui-design-mono v0.4.0 OKLCH 精确 Hex 明暗色板、圆角 token 与缓存主题指针
│     ├─ icons.go               # 1.75 描边内联 SVG 图标与 mono 石墨色应用标识
│     ├─ widgets.go             # 28px 图标/动作按钮、胶囊/键帽、标签胶囊开关、infoTip 悬浮卡与 tnum 计数
│     ├─ view_overlay.go        # 580×420 圆角命令面板（搜索态 / 内联变量填写态）
│     ├─ view_manager.go        # 围合三栏管理工作台、可收起侧栏（Ctrl+B）、列表、已选标签条与确认框
│     ├─ view_editor.go         # 右栏常驻详情/实时预览、编辑器（缓存模板、脏草稿保护）与批量操作面板
│     └─ view_settings.go       # 设置子页、快捷键切换与面板未分组开关
└─ .github/workflows/build.yml  # 并行 check（Linux）/ windows（构建打包）/ release（发布校验）工作流
```

- **数据流**：热键/托盘 → MyGo 回调 → `App.ShowOverlay` / `App.ShowManager` → 原生视图；写入路径为视图 → `App` 数据方法 → `store` → SQLite → `Reload` 重建 `meta`/`metaByID`/计数与递增 `dataRev`；粘贴路径为 `App.chooseSnippet`（优先读内存索引）→ 无自定义变量时解析内置变量并隐藏粘贴，有自定义变量时切换至面板内联填写态（实时预览、`Tab`/`Shift+Tab`/`Enter`/`Ctrl+Enter`/`Esc`）。
- **无 IPC**：原生视图直接读取 `App` 的内存快照，无 Wails 绑定或前端事件通道。
- **设置数据流**：设置页点击组合 → `App.SetHotkey` 先注册新组合 → 写 `settings` 表 → 注销旧组合；任一步失败保留原组合并在错误行展示中文错误。`overlay_show_ungrouped`（`1`/`0`）保存面板是否展示未分组，缺失视为关闭。
- **依赖方向**：`main → app → store / platform`；`store` 与 `platform` 互不依赖，`platform` 不感知业务模型；视图与状态同在 `app` 包。

## 约定

- **命名**：Go 导出类型 PascalCase，内部函数 camelCase；视图方法 `OverlayView` / `ManagerView`
- **语言**：界面文案、错误信息与提交信息用中文；代码标识符与 Conventional Commits 前缀用英文
- **单一数据源**：视图只读取 `App` 的内存快照，写操作完成后 `Reload` 刷新快照与索引；仅 `ui.Handle`、`ui.ListState`、`ui.Selection` 与普通草稿字段跨帧保存，禁止在 `App` 中保存 `ui.Element`
- **纯函数**：过滤、零分配匹配、分组循环、方括号解析、循环索引与多选切换集中在 `filter.go`；模板解析与渲染集中在 `vars.go`
- **主题与规范**：遵循 `.ui-design/`（`ui-design-mono` v0.4.0），色值只出现在 `theme.go`；圆角 `12 / 8 / 6 / 9999`，图标描边 `1.75`，数值计数使用 `.FontFeatures("tnum")`，浅色悬浮卡用轻投影、深色无投影，单屏实心主操作按钮 0–1 个
- **图标与无障碍**：界面图标全部为内联 SVG，纯图标按钮提供 `Label` 与 `Tooltip`；确认对话框的确认按钮明确标注操作对象（`删除预设` / `删除分组` / `删除标签`）
- **排序**：预设文本与分组均按 `position` 升序、同值时按 `id` 升序；新建预设文本置顶、新建分组追加末尾；标签按名称（`COLLATE NOCASE`）排序，不参与拖动
- **变量语义**：`{{date}}` / `{{time}}` / `{{datetime}}` 大小写不敏感自动填充；自定义 `{{变量名}}` 同名去重；`{{{name}}}` 外层花括号保留字面量；空值/多行/未闭合保持原样；命令面板留空项高亮提醒并按空串粘贴，详情页直接「复制」时解析内置变量并保留未填写自定义占位符
- **破坏性操作与脏草稿**：删除预设文本、分组、标签前必须经 `ui.AlertDialog` 二次确认；编辑态有未保存改动时，取消/关闭/`Esc`/`Ctrl+N`/切设置/误点中栏其他行均回滚高亮并弹出放弃确认

## 约束与决策

- 2026-11-05 双窗口：`Panel: true` 的无边框悬浮面板 + 系统标题栏管理窗口
- 2026-11-05 生命周期固定为 `RequestSingleInstanceLock → SetName → SetActivationPolicy → WhenReady{建窗口/Attach/注册热键/托盘} → App.Run`
- 2026-11-05 退出用 `quitting` 标志：托盘退出置位后 `App.Quit`；两个窗口的 `OnClose` 仅在未退出时 `PreventDefault + Hide`
- 2026-11-05 面板定位取光标所在显示器工作区：水平居中、纵向 1/3；混合 DPI 由用户实机验收
- 2026-11-05 键入：唤出时 `CaptureTarget` → 隐藏面板 → 恢复目标焦点 → 等待修饰键释放 → 剪贴板备份/替换 → 合成 Ctrl+V → 150ms 后序列号未变才还原；只恢复 `CF_UNICODETEXT`
- 2026-12-25 `ui-design-mono` v0.4.0 视觉规范：替换原有 MD3 色板，精确映射 OKLCH→Hex 语义色（石墨主色 `#20242C` / `#E6E8EC`，零 Indigo），管理窗采用 `8px` 画布沟槽分隔的圆角围合工作区，顶栏统一 `40px`、底栏统一 `44px`
- 2026-12-25 变量引擎与内存渲染：`vars.go` 零正则单遍解析，预分词 `[]string` 下标渲染避免每帧 map 分配；`editorState` 缓存已解析模板
- 2026-12-25 `store` 性能与精简：启用 WAL/NORMAL/MEMORY pragma 与 4 个索引（在 `ensurePosition` 迁移后创建）；`ListSnippets` 移除 `LEFT JOIN` 与零引用 `CreatedAt`/`UpdatedAt` 读取，直接通过 `ListGroups` 共享 `GroupName` 字符串与单切片 `GroupID` 指针池；`hydrateTags` 去掉 SQL `JOIN`/排序改为 Go 原位插入排序 + 单切片连续标签池；`BatchMoveGroup` 单条 SQL 更新；`reorder` 仅写位置变化行；200 条读取 `3.78ms / 8,232 allocs` → `0.34ms / 941 allocs`（11.2× 提速，-88.6% 分配）
- 2026-12-25 并行 CI/Release：`check`（Linux 竞态测试、静态检查、交叉编译、tag 与 `mygo.json` 版本校验）与 `windows`（平台测试与 `-skip-installer` 便携构建打包）并行执行；`release` 汇聚校验 `SHA256SUMS.txt` 并提取 `CHANGELOG.md` 说明发布
- 2026-12-25 MyGo v0.7.4 陷阱：缓存明暗主题指针安全无副作用；`ui.List` 内不得调用 `row.Clicked()` 否则拦截选择；`Handle.Focus(c)` 需显式传 `*ui.Context`；`ui.List` 下使用 `Selection` 需在脏编辑切行时同步回滚高亮
- 2026-12-25 已知限制：启动时持久化组合被占用则回退并仍显示保存值；UIPI 下无法向管理员窗口键入；方括号（`[]` / `【】`）不能作为搜索字符；WSL Linux 开发机无法实机验收 Windows 全局热键、托盘与剪贴板链路

## 外部集成

- **GitHub Actions**：公开仓库 `Evan-1777/Quick_Input`；`main` 推送与 PR 并行执行 `check` / `windows`，`v*` 标签额外执行 `release` 生成 GitHub Release（`QuickInput-vX.Y.Z-windows-amd64.exe`、`QuickInput-vX.Y.Z-windows-amd64.zip`、`SHA256SUMS.txt`）；无运行时外部服务

## 术语

- **预设文本（snippet）**：可被检索并粘贴的一段文本，支持 `{{date}}` / `{{time}}` / `{{datetime}}` 与自定义 `{{变量名}}`，归属至多一个分组、可绑定多个标签
- **命令面板（overlay）**：快捷键唤出的 `580×420` 悬浮面板，含搜索态与内联变量填写态，失焦自动收起
- **管理工作台（manager）**：`1040×660`（最小 `820×500`）围合三栏窗口，含可收起侧栏、搜索列表与常驻详情/编辑/批量操作右栏
- **设置页**：管理窗口内的二级子页面，承载唤出快捷键与面板未分组开关
- **唤出快捷键**：从任意应用唤出命令面板的全局组合键，可在设置页切换并持久化
- **目标窗口**：唤出面板前快照记录的前台窗口句柄，粘贴前恢复其焦点
- **未分组**：`group_id IS NULL` 的预设文本
- **手动顺序**：由 `position` 升序决定的预设文本与分组展示顺序，可通过管理窗口拖动调整

## 维护

| 变更 | 同步章节 |
|---|---|
| 运行、测试方式或环境前提变化 | 环境与运行 |
| 依赖增删或升级 | 环境与运行；属关键选型时同步「约束与决策」 |
| 模块增删、重构，依赖方向变化 | 结构 |
| 命名、语言、日志规范调整 | 约定 |
| 新坑、新约束、选型定型 | 约束与决策 |
| 外部服务接入或下线 | 外部集成 |
| 新增项目特有名词 | 术语 |
