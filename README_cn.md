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
- **CLI 参数映射**：支持 argument、argument-array、option、option-array、switch、bool-option、dual-switch 等多种参数类型。
- **任务管理**：支持多任务并发执行，任务与 Tab 解耦。任务列表支持按插件 / tab / 命令模糊筛选（大小写不敏感；tab 筛选只作用于已持久化的行）、“全部删除”已结束任务，每页 50 条持久化记录，运行中的任务置顶显示。
- **工作区标签页**：每次点击侧栏插件都会新开一个表单标签页，默认名为 `<插件 id>_<序号>`，双击可改名，可拖拽排序；打开的标签页（名称与参数）在下次启动时自动恢复。
- **任务 rerun**：任务列表中每个已结束任务（completed / failed / cancelled / stopped，或仍显示为 `Interrupted` 的过期运行行）都有 `Rerun` 按钮，点击后新建 Tab 并回填任务自身保存的脱敏参数快照。与当前表单不兼容的字段（未知字段、类型 / enum / const 变化）会被跳过并在右下角提示，密码/文件字段也会提示需要重新输入；没有参数快照的任务——包括本身无参数的插件以及快照功能之前的旧任务——按钮置灰。
- **预设**：`Preset` 按钮把当前参数以指定名称保存到该插件目录下的 `presets.json`（名称 1–64 个字符，同插件内大小写不敏感唯一；覆盖已有名称前会确认），支持加载与删除。同一插件的所有 Tab 共享预设；密码字段保存为空（加载时顶层密码为空则保留当前值），二进制值不保存。预设会在插件更新后保留，卸载插件时随插件目录一并删除。
- **导入 / 导出**：通过系统对话框读写参数 JSON；二进制值不导出（数组内的二进制项写成 `<binary:omitted>`）、密码字段留空，导入时顶层密码为空则保留表单当前值。导入会按插件 schema 检查文件形状（未知字段与 JSON 类型不匹配；不执行 `required`、`enum`、范围与 `format` 校验）再整体替换其余参数，成功与失败都在右下角提示。
- **命令预览**：默认开启，每个 Tab 在表单下方操作栏中的 Preview 切换按钮实时展示由当前表单生成的命令行，并随 Tab 持久化。预览使用原始值；写入日志的命令行会打码密码并省略二进制值。
- **输出弹窗**：任务的输出在独立弹窗中查看（一次只显示一条，打开另一条会替换内容）。stdout 与 stderr 分为两个页签查看，支持搜索、换行、复制、仅显示的行号（不参与复制）与截断提示；滚动条在底部时自动跟随新输出，向上滚动后冻结当前视口。静默任务运行中即可打开 Output（实时流 + `LIVE` 徽章），结束后自动切换为持久化输出。不再显示逐行时间戳（需要时间戳的 CLI 会自行打印）。
- **交互运行**：每个 Tab 有一个 `Interactive` 开关（默认开启，随 Tab 持久化）。开启时 Run 会在系统原生终端窗口启动命令（Windows 控制台、Linux 系统终端、macOS Terminal.app），交互式 CLI 可以直接读取输入；stdin 仍是真实终端，stdout/stderr 同时写入 raw 日志和最终的 `output.log`。运行时由一个嵌入主程序的小中继执行，首次使用时解压到 `<data>/bin/`。交互任务在终端窗口里结束，不提供 Cancel/Stop 按钮：正常退出（包括非 0 退出码）记为 `completed` 并保留退出码，Ctrl+C 记为 `cancelled`，关闭窗口或终端启动失败记为 `stopped`。程序结束（或用户按 Ctrl+C）后终端窗口不会自动关闭，方便直接查看输出——按回车（或关闭窗口）退出；任务本身在程序结束时就已完成。Windows 下终端输出会统一成 UTF-8：中继把窗口代码页设为 UTF-8，并对非 UTF-8 的输出按系统 ANSI 代码页（中文系统即 GBK）解码，因此 UTF-8 与 GBK CLI 的中文都能正常显示。raw 日志文件仍保留原始字节，应用内 Output 面板仍按 UTF-8 处理，GBK 输出在那里可能显示为 �。找不到可用终端时 Run 会被禁用并提示原因，静默模式不受影响。
- **可调分栏**：侧栏、表单区与底部任务列表之间使用强调色拖动条，可自由调整比例。
- **设置中心**：General / Data / Interpreter / Proxy / About 五个 Tab：
  - General：18 种强调色、界面字体与等宽字体（来自系统已安装字体）、字号 10–24、字重 300/400/600/700、输出行数上限（超过 20,000 仍可设置，但渲染上限为 20,000）；点击即预览，Save 后落盘。
  - Data：数据目录（默认可执行文件旁的 `./data`），下含 `plugins/`、`registry/`、`log/`；显示已安装插件数、已添加仓库数、绝对路径、数据根目录的打开按钮，以及日志级别、保留天数、压缩阈值、内联上限。终端中继按需解压到 `<data>/bin/`，不在该 Tab 中显示。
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
| General | 强调色、界面字体、等宽字体、字号、字重、输出行数上限（渲染上限 20,000） |
| Data | 数据目录（默认可执行文件旁的 `./data`），下含 `plugins/`、`registry/`、`log/`，以及按需生成的 `bin/`（终端中继）；显示已安装插件数、已添加仓库数、绝对路径、数据根目录的打开按钮，以及日志策略（级别、保留天数、压缩阈值 MiB、内联上限 MiB） |
| Interpreter | 6 种解释器的可执行文件路径与参数；每个任务都从实时设置读取，修改后下一个任务即生效，无需重启 |
| Proxy | 插件进程的网络访问：不使用代理（同时清除继承的代理变量）、系统代理，或自定义 http/https/socks5 代理 |
| About | 版本号与 GitHub 仓库链接（版本来自 `build/config.yml` 的 `info.version`） |

- `settings.json` 与 `data/` 位于可执行文件旁（macOS 为 `.app` 所在目录旁），不再按进程工作目录解析；该目录不可写时应用会弹出阻塞提示与 Quit 按钮，点击后才会退出。
- 程序在 `data/log` 下写三类日志：`application.log`（用户操作与 warning/error）、`task.log`（任务生命周期，运行行带 `taskType: interactive|silent`，running/finished 行还带 rerun 用的脱敏参数快照，删除墓碑行除外）、`plugin_<id>_output.log`（每次运行一条，stdout/stderr 为明文或超阈值时的 base64(zstd)）。日志级别只过滤 `application.log`，task 与 output 日志始终写入。按天轮转为 `_YYYYMMDD` 后缀，带日期且超过保留天数的文件每 10 分钟清理一次；`task-<yyyyMMdd-HHmmssfff>-<NNN>` 这个 running id 串联三类日志。
- 字体下拉通过后端枚举本机已安装字体；等宽字体下拉只列出等宽字体。**新安装的字体需要重启应用后才会出现。**
- 打开设置时若已保存的字体已卸载，会自动回退到默认字体并提示；仍需 Save 才会写盘。
- 关闭设置或按 Esc 会撤销未保存的预览；Reset 需确认，作用范围仅当前 Tab。Data Tab 的 Reset 只重置日志策略，不会重置数据目录。
- 有任务正在运行时，Save 不会修改数据目录，而是提示等待任务结束；插件安装或仓库拉取进行中同样会拒绝修改（两项检查均以后端为准）。
- 修改数据目录时会询问旧数据如何处理：目标为空时提供复制、复制并删除、跳过；目标已有数据时提供覆盖、覆盖并删除、跳过（默认）。只处理 `plugins/`、`registry/`、`log/` 三个子目录，旧目录中的其他文件保留；`<data>/bin` 按需重新解压，选择跳过也会切换到新目录。
- 默认值：主题 `system`、语言 `en`、字体 `Geist` / `Geist Mono`、字号 14、字重 400、数据目录 `./data`、日志级别 `info`、保留 90 天、压缩阈值 1 MiB、内联上限 16 MiB、输出行数上限 10,000。已持久化的 `settings.json` 值会保留；缺失或零值会归一化为上述默认值。
- 代理以 `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY`（含小写形式）注入插件进程；`NO_PROXY`（及 `no_proxy`）默认为 `localhost,127.0.0.1,::1`，并会扩展系统 bypass 列表。只有读取这些变量的工具才会使用。「不使用代理」会显式移除这些变量，因此应用内设置始终覆盖继承的环境变量。正在运行的任务保持启动时的环境不变。
- 「系统代理」读取操作系统配置（Windows Internet Settings 注册表、macOS `scutil`、Linux 环境变量）。仅配置 PAC 脚本时不做解析，回退为直连。
- 代理密码在 `settings.json` 中是混淆存储而非安全加密（密钥随二进制分发）。
- **Plugins Manager → Proxy** 控制 registry、manifest 与插件二进制的下载：不使用代理、GitHub 代理、系统代理或自定义代理。GitHub 代理前缀（`gh-proxy.com`、`ghfast.top`、`fastgit.cc` 及自定义前缀）按从上到下的顺序尝试，可拖动排序；只改写 GitHub 链接，任一次失败会继续尝试下一个前缀。保存前可逐个或一次性测试前缀：应用会依次通过每个前缀请求一个很小的 GitHub 文件，并显示首字节延迟，失败时显示「失败」及原因。测试走 GitHub 代理路径，不会使用自定义/系统代理字段。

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

构建任务会先交叉编译并嵌入终端中继（`generate:relay`）；`go test ./...` 不依赖它，缺少 payload 的构建只是禁用交互模式。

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
├── manifest.json        # 版本 + artifacts[]：platforms -> files（路径 -> url, sha256）
├── plugin.json          # 扁平结构：一份文件覆盖所有列出的平台
└── my-tool.exe

plugins/other-tool/      # 文件按平台不同时，改为每平台一个子目录
├── manifest.json
├── windows-amd64/{plugin.json,other-tool.exe}
└── linux-amd64/{plugin.json,other-tool}
```

运行时会**递归**遍历插件目录，找到的每个 `plugin.json` 就是一个插件，中间目录层级无关紧要。插件目录固定为 `<数据目录>/plugins`（默认可执行文件旁的 `./data/plugins`）。新增或修改插件后点击侧栏刷新按钮即可重新加载。

每个 `plugin.json` 在加载时都会按 `plugin.schema.json` 校验——该文件被编译进二进制，不属于发布内容。校验失败的插件会被跳过，并在右下角提示 `插件 <名字> 加载失败`，其余插件照常工作。

安装插件：用侧栏底部的**插件管理器**添加仓库并安装；**设置 → 数据**页显示数据目录与各绝对路径。添加仓库时会把 `registry.json` **和每个插件的 manifest 快照**一起拉到 `<数据目录>/registry/<名称>/`，因此浏览与版本检查可离线完成；安装时再按快照里记录的 URL 下载文件（本地仓库仍从原目录读取）。仓库内 id 重复、条目与 manifest 的 id/version 不一致、或 manifest 非法时，整份仓库会被拒绝添加，旧快照原样保留；其他条目级问题会以 issue 形式显示。

已安装信息记录在 `plugin.json` 旁的 `.install.json`（插件 id、版本、仓库名、安装时间、文件校验和）；界面上「本地版本」取自已安装的 `plugin.json`，「可用版本」按 id 列出所有提供其它版本的仓库（更低版本以 downgrade 形式提供）。直接拖进插件目录、没有 `.install.json` 的插件显示为「本地插件」，同样会按 id 显示版本，从仓库更新一次后即转为仓库管理。

侧栏底部的**插件管理器**是日常入口：**插件**列出已安装插件及其仓库来源，每个提供其它版本的仓库各显示一个更新徽章（多个来源时让用户选择），支持更新/卸载（卸载前会确认）；**探索**浏览已配置仓库提供的全部插件——每行第一个徽章是仓库名，同名插件来自不同仓库时以此区分，随后是名称、分组、版本、本地版本（按 id 匹配）与安装/更新按钮；**仓库**管理仓库——一个名字加一个地址，地址指向聚合的 `registry.json`（本地路径、GitHub 地址或普通 http(s) 地址）；**代理**配置仓库下载代理（含有序的 GitHub 镜像前缀）。每个仓库是独立命名空间：同一 id 出现在两个仓库就是两条独立的探索条目，各有自己的版本与更新动作；但同一 id 同一时间只能安装一份，从另一个来源安装会切换已安装副本的来源。插件有任务正在运行时，安装、更新、卸载都会被拒绝。

修改**设置 → 数据 → 数据目录**时会询问旧数据如何处理：目标为空时提供复制、复制并删除、跳过；目标已有数据时提供覆盖、覆盖并删除、跳过（默认）。只处理 `plugins/`、`registry/`、`log/` 三个子目录，旧目录中的其他文件保留；`<data>/bin` 按需重新解压，选择跳过也会切换到新目录。保存后插件扫描与仓库服务立即切换到新目录。

开发插件时，把插件仓库 clone 到 `<数据目录>/plugins` 下（或把数据目录指向一个其 `plugins/` 包含该 checkout 的目录）即可。注意 checkout 里各平台变体并存，同一 id 会有多份 `plugin.json`，加载器按字典序保留最后扫描到的那份（Windows 版本胜出）；真正安装后的目录里每个 id 只有一份。安装与卸载只管理 `<数据目录>/plugins/<id>`，嵌套的手工副本不会被删除，仍可能按“最后扫描胜出”规则生效。

参考文档：

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill-plugin.md)（如何编写 `plugin.json`）
- [Plugin Registry Skill](./docs/skill-registry.md)（`manifest.json` 与 `registry.json` 生成脚本）
- [Plugin JSON Schema](./plugin.schema.json)（加载期校验的事实来源）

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
