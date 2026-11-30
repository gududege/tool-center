# CLI Tool Center

管理并运行 CLI 工具的桌面应用，基于 Wails v3（Go + React）构建。

仅面向桌面端：支持 Windows (amd64)、Linux (amd64) 与 macOS (arm64)，不支持 Android 和 iOS。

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
- **工作区标签页**：每次点击侧栏插件都会新开一个表单标签页，默认名为 `<插件 id>_<序号>`，双击可改名，可拖拽排序；打开的标签页（名称与参数）在下次启动时自动恢复。
- **历史参数**：表单校验通过后自动保存到插件目录的 `history.json`，最多保留最近 20 次，每条记录发起运行时的标签页名称。
- **导入 / 导出**：通过系统对话框读写参数 JSON；导入会先按插件 schema 校验再整体替换当前参数，成功与失败都在右下角提示。
- **命令预览**：工作区顶部 Preview 开关实时展示由当前表单生成的命令行。
- **输出面板**：统一查看 stdout / stderr / system 日志。
- **可调分栏**：侧栏、表单区与输出面板之间使用强调色拖动条，可自由调整比例。
- **设置中心**：General / Plugins / Interpreter / Proxy / About 五个 Tab：
  - General：18 种强调色、界面字体与等宽字体（来自系统已安装字体）、字号 10–24、字重 300/400/600/700；点击即预览，Save 后落盘。
  - Plugins：插件目录与插件仓库目录。
  - Interpreter：CMD / BAT / PowerShell / Shell / Python / Node.js 的路径与参数。
  - Proxy：插件进程的代理（不使用 / 系统代理 / 自定义 http、https 或 socks5），以 `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY` 注入。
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
| Plugins | 插件目录（默认 `./plugins`，安装目标）与插件仓库目录（默认 `./registry`，存放已拉取的仓库），均按进程工作目录解析；保存后立即生效 |
| Interpreter | 6 种解释器的可执行文件路径与参数；每个任务都从实时设置读取，修改后下一个任务即生效，无需重启 |
| Proxy | 插件进程的网络访问：不使用代理（同时清除继承的代理变量）、系统代理，或自定义 http/https/socks5 代理 |
| About | 版本号与 GitHub 仓库链接（版本来自 `build/config.yml` 的 `info.version`） |

- 字体下拉通过后端枚举本机已安装字体；等宽字体下拉只列出等宽字体。**新安装的字体需要重启应用后才会出现。**
- 打开设置时若已保存的字体已卸载，会自动回退到默认字体并提示；仍需 Save 才会写盘。
- 关闭设置或按 Esc 会撤销未保存的预览；Reset 需确认，作用范围仅当前 Tab。
- 有任务正在运行时，Save（以及 Reset）不会修改插件目录/插件仓库目录，而是提示等待任务结束后再保存；插件安装或仓库拉取进行中同样会拒绝修改目录（两项检查均以后端为准）。
- 默认值：主题 `system`、语言 `en`、字体 `Geist` / `Geist Mono`、字号 14、字重 400、插件目录 `./plugins`。已持久化的 `settings.json` 不会被默认值覆盖。
- 代理以 `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY`（含小写形式）注入插件进程，只有读取这些变量的工具才会使用。「不使用代理」会显式移除它们，因此应用内设置始终覆盖继承的环境变量。正在运行的任务保持启动时的环境不变。
- 「系统代理」读取操作系统配置（Windows Internet Settings 注册表、macOS `scutil`、Linux 环境变量）。仅配置 PAC 脚本时不做解析，回退为直连。
- 代理密码在 `settings.json` 中是混淆存储而非安全加密（密钥随二进制分发）。
- **Plugins Manager → Proxy** 控制 registry、manifest 与插件二进制的下载：不使用代理、GitHub 代理、系统代理或自定义代理。GitHub 代理前缀（`gh-proxy.com`、`ghfast.top`、`fastgit.cc` 及自定义前缀）按从上到下的顺序尝试，可拖动排序；只改写 GitHub 链接，任一次失败会继续尝试下一个前缀。保存前可逐个或一次性测试前缀：应用会依次通过每个前缀请求一个很小的 GitHub 文件，并显示首字节延迟，失败时显示「失败」及原因。

---

## 架构

```
frontend/         ← React 19 + TypeScript + Vite + TailwindCSS + shadcn/ui
  src/features/
    workspace/      ← DynamicForm（RJSF + Shadow DOM）
    sidebar/        ← 插件导航树
    taskPanel/      ← 任务列表
    outputPanel/    ← 日志输出
    settings/       ← 设置中心（五 Tab + 按 Tab Reset）
  src/lib/          ← 外观 token（appearance.ts）、插件本地化
internal/         ← Go 后端
  adapter/wails/    ← Wails API 层（含 FontApi 系统字体枚举）
  application/      ← 应用服务层（plugin、registry、task、settings）
  domain/           ← 领域层（Plugin, Registry, Task, Output, Settings...）
  infrastructure/   ← 基础设施（文件系统、进程、字体、registry 拉取/安装、代理、凭据混淆）
plugin.schema.json ← 插件契约，编译进二进制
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
- 仅桌面端：`build/` 下只有 Windows、Linux、macOS 的任务文件；没有 Android/iOS 构建目标，也不维护移动端代码或资源。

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

macOS 的 DMG 打包（`task darwin:package:dmg`）需要在 macOS 上执行：挂载卷图标与 `.dmg` 文件图标都使用 `build/darwin/icons.icns`（由 `build/appicon.png` 生成），不使用 Wails 模板自带的背景图/磁盘图标。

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

插件放在独立仓库 [gududege/tool-center-plugins](https://github.com/gududege/tool-center-plugins) 中。应用本身不再携带任何插件，客户端从该仓库的 registry 安装；因此插件更新不需要重新构建应用。

每个插件是一个独立目录，包含一个 `plugin.json` 和可执行文件。`plugin.json` 里同时放着元数据、表单定义（字段 schema 与布局，内嵌）以及 CLI 参数映射。2.0 清单使用 `"schemaVersion": "2.0"`，`execution` 排在 `form` 之前，并拒绝已移除的 `author`、`homepage`、`icon`、`output`、`capabilities` 和 `navigation.order`。表单表头来自顶层 `name` / `description`，不要在 `form.schema` 根上重复写 `title` / `description`。

插件仓库为每个插件额外提供一个 `manifest.json`（版本 + 文件清单与校验和），根目录的 `registry.json` 由 CI 生成：

```text
plugins/my-tool/
├── manifest.json        # 版本 + 文件清单：安装路径 -> url, sha256
├── plugin.json          # 扁平结构：一份文件覆盖所有列出的平台
└── my-tool.exe

plugins/other-tool/      # 文件按平台不同时，改为每平台一个子目录
├── manifest.json
├── windows-amd64/{plugin.json,other-tool.exe}
└── linux-amd64/{plugin.json,other-tool}
```

运行时会**递归**遍历插件目录，找到的每个 `plugin.json` 就是一个插件，中间目录层级无关紧要。默认 `./plugins`（相对进程工作目录）。新增或修改插件后点击侧栏刷新按钮即可重新加载。

每个 `plugin.json` 在加载时都会按 `plugin.schema.json` 校验——该文件被编译进二进制，不属于发布内容。校验失败的插件会被跳过，并在右下角提示 `插件 <名字> 加载失败`，其余插件照常工作。

安装插件：在**设置 → 插件 → 插件仓库目录**（默认 `./registry`）指定存放已添加仓库的目录，然后用侧栏底部的**插件管理器**添加仓库并安装。添加仓库时会把 `registry.json` **和每个插件的 manifest 快照**一起拉到 `<插件仓库目录>/<名称>/`，因此浏览与版本检查可离线完成；安装时再按快照里记录的 URL 下载文件（本地仓库仍从原目录读取）。仓库内 id 重复、或条目与对应 manifest 不一致时，整份仓库会被拒绝添加，旧快照原样保留。

已安装信息记录在 `plugin.json` 旁的 `.install.json`（插件 id、版本、仓库名、安装时间、文件校验和）；界面上「本地版本」取自已安装的 `plugin.json`，「可用更新」按 id 列出所有提供其它版本的仓库。直接拖进插件目录、没有 `.install.json` 的插件显示为「本地插件」，同样会按 id 显示更新，从仓库更新一次后即转为仓库管理。

侧栏底部的**插件管理器**是日常入口：**插件**列出已安装插件及其仓库来源，每个提供其它版本的仓库各显示一个更新徽章（多个来源时让用户选择），支持更新/卸载（卸载前会确认）；**探索**浏览已配置仓库提供的全部插件——每行第一个徽章是仓库名，同名插件来自不同仓库时以此区分，随后是名称、分组、版本、本地版本（按 id 匹配）与安装/更新按钮；**仓库**管理仓库——一个名字加一个地址，地址指向聚合的 `registry.json`（本地路径、GitHub 地址或普通 http(s) 地址）；**代理**配置仓库下载代理（含有序的 GitHub 镜像前缀）。每个仓库是独立命名空间：同一 id 出现在两个仓库就是两条独立条目，可以分别安装或更新。插件有任务正在运行时，安装、更新、卸载都会被拒绝。

保存新的插件仓库目录时，会询问如何处置旧目录：迁移仓库数据，或直接删除旧目录；目标目录已有数据时还可选择是否覆盖。旧版本拉取的仓库数据引用的是远程 manifest，重新添加一次该仓库即可获得本地快照。

开发插件时，把插件仓库 clone 到本地，并将**设置 → 插件 → 插件目录**指向它即可。注意 checkout 里各平台变体并存，同一 id 会有多份 `plugin.json`，加载器按字典序保留最后扫描到的那份（Windows 版本胜出）；真正安装后的目录里每个 id 只有一份。

参考文档：

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill.md)
- [Plugin JSON Schema](./plugin.schema.json)

示例插件位于插件仓库：[`tia-export`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/tia-export)（工业自动化）、[`tcping`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/tcping)（网络工具）、[`shim-builder`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/shim-builder)，以及覆盖全部 runner 的 `cli-print-*` 演示（`bat`、`cmd`、`powershell`、`python`、`nodejs`、`sh`、`binary`）。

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
