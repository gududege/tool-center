# CLI Tool Center

管理并运行 CLI 工具的桌面应用，基于 Wails v3（Go + React）构建。

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)
![TypeScript](https://img.shields.io/badge/TypeScript-5.7+-3178C6?logo=typescript)
![Wails](https://img.shields.io/badge/Wails-3.1+-DF0000?logo=wails)

[English README](./README.md)

---

## 功能

- **插件化架构**：在插件目录中放置插件即可加载，无需重新编译主程序；侧栏刷新按钮可热重载插件列表。
- **JSON Schema 驱动表单**：单个 `plugin.json` 内嵌字段 schema 与布局，自动生成参数配置界面。
- **加载期校验**：每个 `plugin.json` 都按内置的插件 schema 校验；配置有误的插件会被跳过并在角落弹出提示，不影响其它插件。
- **CLI 参数映射**：支持 argument、option、switch、bool-option、dual-switch、option-array 等多种参数类型。
- **任务管理**：支持多任务并发执行，任务与 Tab 解耦。
- **历史参数**：表单校验通过后自动保存到插件目录的 `history.json`，最多保留最近 5 次。
- **命令预览**：工作区顶部 Preview 开关实时展示由当前表单生成的命令行。
- **输出面板**：统一查看 stdout / stderr / system 日志。
- **可调分栏**：侧栏、表单区与输出面板之间使用强调色拖动条，可自由调整比例。
- **设置中心**：General / Plugins / Interpreter / About 四个 Tab：
  - General：18 种强调色、界面字体与等宽字体（来自系统已安装字体）、字号 10–24、字重 300/400/600/700；点击即预览，Save 后落盘。
  - Plugins：插件目录。
  - Interpreter：CMD / BAT / PowerShell / Shell / Python / Node.js 的路径与参数。
  - Reset 只重置当前 Tab 的可见选项并立即保存；Save 为全局保存。
- **国际化**：English / 中文，默认 English；插件可提供 `name_cn` / `description_cn` / `group_cn` 与 `title_cn` 等中文字段。
- **主题**：浅色 / 深色 / 跟随系统，默认跟随系统。
- **单实例运行**：重复启动自动聚焦已有窗口（Wails v3 SingleInstance）。
- **系统托盘**：关闭窗口最小化到托盘，托盘菜单可恢复/退出。

---

## 截图

![主界面截图](docs/screenshot.png)

---

## 设置

通过头部 **Settings** 打开：

| Tab | 内容 |
| --- | --- |
| General | 强调色、界面字体、等宽字体、字号、字重 |
| Plugins | 插件目录（默认 `./plugins`，按进程工作目录解析） |
| Interpreter | 6 种解释器的可执行文件路径与参数 |
| About | 版本号与 GitHub 仓库链接（版本来自 `build/config.yml` 的 `info.version`） |

- 字体下拉通过后端枚举本机已安装字体；等宽字体下拉只列出等宽字体。**新安装的字体需要重启应用后才会出现。**
- 打开设置时若已保存的字体已卸载，会自动回退到默认字体并提示；仍需 Save 才会写盘。
- 关闭设置或按 Esc 会撤销未保存的预览；Reset 需确认，作用范围仅当前 Tab。
- 默认值：主题 `system`、语言 `en`、字体 `Geist` / `Geist Mono`、字号 14、字重 400、插件目录 `./plugins`。已持久化的 `settings.json` 不会被默认值覆盖。

---

## 架构

```
frontend/         ← React 19 + TypeScript + Vite + TailwindCSS + shadcn/ui
  src/features/
    workspace/      ← DynamicForm（RJSF + Shadow DOM）
    sidebar/        ← 插件导航树
    taskPanel/      ← 任务列表
    outputPanel/    ← 日志输出
    settings/       ← 设置中心（四 Tab + 按 Tab Reset）
  src/lib/          ← 外观 token（appearance.ts）、插件本地化
internal/         ← Go 后端
  adapter/wails/    ← Wails API 层（含 FontApi 系统字体枚举）
  application/      ← 应用服务层
  domain/           ← 领域层（Plugin, Task, Output, Settings...）
  infrastructure/   ← 基础设施（文件系统、进程管理、字体扫描）
plugins/          ← 插件目录（按平台分目录）
docs/             ← 插件开发文档
main.go           ← Wails 入口
```

---

## 开发

### 前置依赖

- [Go 1.27+](https://go.dev/dl/)
- [Node.js 24.22+](https://nodejs.org/)
- [wails3 CLI](https://wails.io/docs/gettingstarted/installation)：`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [Task](https://taskfile.dev)（wails3 内置 task 运行器，也可单独安装）
- 仅 Linux：GTK4 + WebKitGTK 6.0 开发包（`libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev`），Wails v3 默认基于 GTK4 构建。

### 安装依赖

```bash
cd frontend && npm install
```

### 开发模式

```bash
wails3 dev
```

### 构建

```bash
# 当前平台
wails3 build

# 指定平台
wails3 build GOOS=windows ARCH=amd64
wails3 build GOOS=linux ARCH=amd64
wails3 build GOOS=darwin ARCH=arm64
```

`wails3 build` 会依次生成 TypeScript bindings、构建前端、生成图标/资源并编译 Go 二进制，产物在 `bin/`。

### 测试

```bash
# Go 后端
go test ./...

# 前端
cd frontend
npm run test
npm run build
```

---

## 插件开发

每个插件是一个独立目录，包含一个 `plugin.json` 和可执行文件。`plugin.json` 里同时放着元数据、表单定义（字段 schema 与布局，内嵌）以及 CLI 参数映射。2.0 清单使用 `"schemaVersion": "2.0"`，`execution` 排在 `form` 之前，并拒绝已移除的 `author`、`homepage`、`icon`、`output`、`capabilities` 和 `navigation.order`。表单表头来自顶层 `name` / `description`，不要在 `form.schema` 根上重复写 `title` / `description`。

仓库内按平台存放，发布时会把对应平台的插件复制到可执行文件旁的 `plugins/`：

```text
plugins/
├── plugin.schema.json        # 开发期契约；编译进二进制，不随包分发
├── windows-amd64/my-tool/
│   ├── plugin.json
│   ├── my-tool.exe
│   └── my-tool.ps1
├── linux-amd64/my-tool/       # Linux 跨平台
└── darwin-arm64/my-tool/      # macOS 跨平台
```

运行时会**递归**遍历插件目录，找到的每个 `plugin.json` 就是一个插件，中间目录层级无关紧要。默认 `./plugins`（相对进程工作目录）。在本仓库请指向 `./plugins/<platform>`（例如 `./plugins/windows-amd64`），不要指向 `./plugins`：各平台副本共用插件 id，扫描根目录会同时加载其他平台，后扫描到的定义会覆盖先前的（每次覆盖都会弹提示）。新增或修改插件后点击侧栏刷新按钮即可重新加载。

每个 `plugin.json` 在加载时都会按 `plugin.schema.json` 校验——该文件被编译进二进制，不属于发布内容。校验失败的插件会被跳过，并在右下角提示 `插件 <名字> 加载失败`，其余插件照常工作。从 `bin/` 运行时读取的是暂存的 `bin/plugins` 副本；修改清单后需要重新复制当前平台目录（release 打包会自动处理）。

参考文档：

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill.md)
- [Plugin JSON Schema](./plugins/plugin.schema.json)

示例插件（以 Windows 为例，各平台均有对应目录）：

- [`plugins/windows-amd64/tia-export`](./plugins/windows-amd64/tia-export) — 工业自动化导出工具示例。
- [`plugins/windows-amd64/tcping`](./plugins/windows-amd64/tcping) — 网络工具示例。
- [`plugins/windows-amd64/cli-print-binary`](./plugins/windows-amd64/cli-print-binary) — 基础 binary runner 演示。
- [`plugins/windows-amd64/cli-print-powershell`](./plugins/windows-amd64/cli-print-powershell) — PowerShell runner 演示。
- [`plugins/windows-amd64/cli-print-python`](./plugins/windows-amd64/cli-print-python) — Python runner 演示。
- [`plugins/windows-amd64/cli-print-nodejs`](./plugins/windows-amd64/cli-print-nodejs) — Node.js runner 演示。

---

## 发布

版本号以 `build/config.yml` 的 `info.version` 为单一来源（About 页也读取该值）。推送修改了 `build/config.yml` 的提交到 `main` 会触发两条幂等流水线：

| 工作流 | 触发 | 行为 |
| --- | --- | --- |
| Auto Release | `main` 上 `build/config.yml` 或 `auto-release.yml` 自身变更 | 解析 `info.version` 得到 `v<version>`，若 GitHub Release 不存在则直接构建、打包并发布三平台产物；已存在则跳过 |
| Auto Tag | `main` 上 `build/config.yml` 变更 | 若 Git tag `v<version>` 不存在则创建并推送；已存在则跳过 |

也可以在 Actions 里手动触发：

```bash
gh workflow run auto-release.yml
```

构建产物：

| 平台 | 架构 | 产物 |
| --- | --- | --- |
| Windows | amd64 | `cli-tool-center-windows-amd64.zip` |
| Linux | amd64 | `cli-tool-center-linux-amd64.tar.gz` |
| macOS | arm64 | `cli-tool-center-darwin-arm64.zip` |

> 用 `GITHUB_TOKEN` 创建的 tag / release 不会级联触发新的 workflow run，因此 Auto Tag 只打 tag，构建与发布统一由 Auto Release 完成。

---

## 许可证

MIT
