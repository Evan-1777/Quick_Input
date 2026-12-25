# Quick Input

Windows 11 个人桌面预设文本效率工具。通过全局快捷键唤出悬浮命令面板，按分组与标签快速检索、填写模板变量，并直接粘贴到原输入位置。

## 功能概览

- **命令面板**：全局快捷键唤出（默认 `Alt+Space`），单焦点搜索、`[` / `]`（或全角 `【` / `】`）循环切换分组、`↑` / `↓` 选择、`Enter` 粘贴。
- **变量系统**：
  - 内置动态变量：`{{date}}`（`YYYY-MM-DD`）、`{{time}}`（`HH:mm`）、`{{datetime}}`（`YYYY-MM-DD HH:mm`），粘贴时自动替换。
  - 自定义变量：`{{变量名}}`，选中后在命令面板内切换为填写表单，支持同名去重、实时预览与未填项高亮提醒（留空项以空字符串粘贴）。
  - 语法说明：编辑页与填写面板右上角均提供 `!` 图标，悬停查看说明。
- **三栏管理工作台**：左栏导航、分组（支持拖拽排序）与标签树；中栏高密度搜索与拖拽排序列表；右栏常驻详情、实时预览、无弹窗编辑器与多选批量操作面板。
- **剪贴板安全恢复**：键入前记录前台窗口并备份文本剪贴板，粘贴后 150ms 内仅在剪贴板序列号未变时还原。
- **明暗双主题**：跟随系统外观自动切换中性灰阶浅色与深色主题。

## 安装与升级（Windows 11 x64）

### PowerShell 一键安装（推荐）

自动下载最新 Release、校验 SHA-256、安装至 `%LOCALAPPDATA%\Programs\QuickInput` 并创建开始菜单快捷方式：

```powershell
irm https://raw.githubusercontent.com/Evan-1777/Quick_Input/main/scripts/install.ps1 | iex
```

如需指定版本或添加桌面/开机启动快捷方式，可下载脚本后执行：

```powershell
.\scripts\install.ps1 -Version v0.3.0 -Desktop -Startup
```

卸载（默认保留 `%APPDATA%\QuickInput` 下的个人数据库）：

```powershell
.\scripts\install.ps1 -Uninstall
```

### 手动下载

在 [GitHub Releases](https://github.com/Evan-1777/Quick_Input/releases) 下载：
- `QuickInput-vX.Y.Z-windows-amd64.exe`：单文件便携版，双击即用。
- `QuickInput-vX.Y.Z-windows-amd64.zip`：包含主程序、说明文档与安装脚本。
- `SHA256SUMS.txt`：可用 `Get-FileHash <文件> -Algorithm SHA256` 校验。

## 常用快捷键

| 场景 | 快捷键 | 作用 |
|---|---|---|
| 全局 | `Alt+Space`（可在设置页修改） | 唤出或收起命令面板 |
| 命令面板 | `[` / `]` 或 `【` / `】` | 向后 / 向前循环切换分组 |
| 命令面板 | `↑` / `↓`、`Enter` | 选择预设并粘贴或进入填写 |
| 命令面板 | `Esc` | 依次清空搜索词、重置筛选、关闭面板 |
| 变量填写 | `Tab` / `Shift+Tab` | 在输入框之间切换 |
| 变量填写 | `Enter` / `Ctrl+Enter` | 跳至下一项，末项或 `Ctrl+Enter` 直接粘贴 |
| 管理窗口 | `Ctrl+N` / `Ctrl+F` / `Ctrl+E` / `Ctrl+B` | 新建 / 聚焦搜索 / 编辑当前项 / 收起或展开侧栏 |
| 编辑器 | `Ctrl+S` / `Esc` | 保存 / 关闭编辑 |

## 本地开发与验证

依赖 Go 1.27+，纯 Go 无 CGO 构建：

```bash
go test -race ./...
go vet ./...
go tool mygo vet
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
```

Windows 发布产物与 GitHub Release 由 `.github/workflows/build.yml` 在推送 `v*` 标签时自动构建并发布。
