# CLI Tool Center

A desktop app for managing and running CLI tools, built with Wails v3 (Go + React).

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)
![TypeScript](https://img.shields.io/badge/TypeScript-5.7+-3178C6?logo=typescript)
![Wails](https://img.shields.io/badge/Wails-3.1+-DF0000?logo=wails)

[中文说明](./README_cn.md)

---

## Features

- **Plugin architecture**: drop a plugin into the plugin directory and it loads without rebuilding the app; the sidebar reload button hot-reloads the plugin list.
- **JSON Schema driven forms**: a single `plugin.json` embeds the field schema and the layout, and the parameter UI is generated from them automatically.
- **Validated at load time**: every `plugin.json` is checked against the bundled plugin schema; a broken one is skipped and reported in a toast instead of breaking the app.
- **CLI argument mapping**: argument, option, switch, bool-option, dual-switch and option-array kinds.
- **Task management**: run multiple tasks concurrently; tasks are decoupled from tabs.
- **Parameter history**: after form validation passes, parameters are saved to the plugin's `history.json` (latest 5 entries).
- **Command preview**: a Preview toggle above the form shows the command line generated from the current values.
- **Output panel**: unified view of stdout / stderr / system logs.
- **Resizable layout**: accent-colored drag handles between sidebar, form area and output panel.
- **Settings center**: four tabs — General / Plugins / Interpreter / About:
  - General: 18 accent colors, interface and mono fonts (enumerated from installed system fonts), font size 10–24, font weight 300/400/600/700. Changes preview immediately; Save persists.
  - Plugins: plugin directory.
  - Interpreter: executable path and arguments for CMD / BAT / PowerShell / Shell / Python / Node.js.
  - Reset only restores the visible options of the current tab and saves immediately; Save saves all tabs.
- **Internationalization**: English / 中文 (English by default). Plugins can provide `name_cn` / `description_cn` / `group_cn` and `title_cn` fields.
- **Theme**: light / dark / system (system by default).
- **Single instance**: launching again focuses the existing window (Wails v3 SingleInstance).
- **System tray**: closing the window hides it to the tray; the tray menu can restore or quit.

---

## Screenshot

![Main window](docs/screenshot.png)

---

## Settings

Open via **Settings** in the header:

| Tab | Contents |
| --- | --- |
| General | Accent color, interface font, mono font, font size, font weight |
| Plugins | Plugin directory (default `./plugins`, resolved against the process working directory) |
| Interpreter | Executable path and arguments for the six interpreters |
| About | Version and GitHub repository link (version comes from `build/config.yml` → `info.version`) |

- Font dropdowns list fonts installed on this system; the mono dropdown only lists monospaced fonts. **Newly installed fonts appear after restarting the app.**
- If the saved font is no longer installed when the settings dialog opens, it falls back to the default font with a warning; the change is persisted only after Save.
- Closing the dialog or pressing Esc reverts unsaved previews; Reset asks for confirmation and only affects the current tab.
- Defaults: theme `system`, language `en`, fonts `Geist` / `Geist Mono`, size 14, weight 400, plugin directory `./plugins`. Existing `settings.json` values are never overwritten by defaults.

---

## Architecture

```
frontend/         ← React 19 + TypeScript + Vite + TailwindCSS + shadcn/ui
  src/features/
    workspace/      ← DynamicForm (RJSF + Shadow DOM)
    sidebar/        ← plugin navigation tree
    taskPanel/      ← task list
    outputPanel/    ← log output
    settings/       ← settings center (four tabs + per-tab Reset)
  src/lib/          ← appearance tokens (appearance.ts), plugin localization
internal/         ← Go backend
  adapter/wails/    ← Wails API layer (incl. FontApi system font enumeration)
  application/      ← application services
  domain/           ← domain model (Plugin, Task, Output, Settings...)
  infrastructure/   ← filesystem, process management, font scanning
plugins/          ← plugins, grouped by platform
docs/             ← plugin authoring docs
main.go           ← Wails entry point
```

---

## Development

### Prerequisites

- [Go 1.27+](https://go.dev/dl/)
- [Node.js 24.22+](https://nodejs.org/)
- [wails3 CLI](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [Task](https://taskfile.dev) (bundled with wails3, or install separately)
- Linux only: GTK4 + WebKitGTK 6.0 development packages (`libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev`) — Wails v3 builds against GTK4 by default.

### Install dependencies

```bash
cd frontend && npm install
```

### Dev mode

```bash
wails3 dev
```

### Build

```bash
# Current platform
wails3 build

# Cross-compile
wails3 build GOOS=windows ARCH=amd64
wails3 build GOOS=linux ARCH=amd64
wails3 build GOOS=darwin ARCH=arm64
```

`wails3 build` generates TypeScript bindings, builds the frontend, generates icons/assets and compiles the Go binary into `bin/`.

### Tests

```bash
# Go backend
go test ./...

# Frontend
cd frontend
npm run test
npm run build
```

---

## Plugin development

Each plugin is a self-contained directory with one `plugin.json` and an executable. The `plugin.json` carries the metadata, the form definition (field schema + layout, embedded inline) and the CLI argument mapping. The 2.0 manifest uses `"schemaVersion": "2.0"`, keeps `execution` before `form`, and rejects the retired keys `author`, `homepage`, `icon`, `output`, `capabilities` and `navigation.order`. The form header comes from the top-level `name` / `description`; do not repeat `title` / `description` at the root of `form.schema`.

In this repository plugins are grouped by platform; release builds copy the matching platform's plugins into `plugins/` next to the executable:

```text
plugins/
├── plugin.schema.json        # development-time contract; bundled into the binary, not shipped
├── windows-amd64/my-tool/
│   ├── plugin.json
│   ├── my-tool.exe
│   └── my-tool.ps1
├── linux-amd64/my-tool/       # Linux
└── darwin-arm64/my-tool/      # macOS
```

At runtime the app walks the plugin directory **recursively** and treats every `plugin.json` it finds as one plugin; the layout in between does not matter. The default is `./plugins` (relative to the process working directory). In this repository point it at `./plugins/<platform>` (for example `./plugins/windows-amd64`) rather than `./plugins`: the platform copies share plugin ids, so scanning the root also loads the other platforms and the last definition scanned wins (each overwrite raises a warning toast). Click the sidebar reload button after adding or editing plugins.

Every `plugin.json` is validated against `plugin.schema.json` at load time — that file is compiled into the binary, so it is not part of the release package. A plugin that fails validation is skipped and reported as `plugin: <name> load failure` in the bottom-right corner; the remaining plugins keep working. When running from `bin/`, the app reads the staged `bin/plugins` copy; re-copy the current platform directory after editing manifests (release packaging does this automatically).

Documentation:

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill.md)
- [Plugin JSON Schema](./plugins/plugin.schema.json) (source of truth for the load-time validation)

Example plugins (Windows shown; every platform has its own copy):

- [`plugins/windows-amd64/tia-export`](./plugins/windows-amd64/tia-export) — industrial automation export example.
- [`plugins/windows-amd64/tcping`](./plugins/windows-amd64/tcping) — network tool example.
- [`plugins/windows-amd64/cli-print-binary`](./plugins/windows-amd64/cli-print-binary) — minimal binary runner demo.
- [`plugins/windows-amd64/cli-print-powershell`](./plugins/windows-amd64/cli-print-powershell) — PowerShell runner demo.
- [`plugins/windows-amd64/cli-print-python`](./plugins/windows-amd64/cli-print-python) — Python runner demo.
- [`plugins/windows-amd64/cli-print-nodejs`](./plugins/windows-amd64/cli-print-nodejs) — Node.js runner demo.

---

## Release

The version has a single source of truth: `build/config.yml` → `info.version` (also shown on the About page). Pushing a change to `build/config.yml` on `main` triggers two idempotent workflows:

| Workflow | Trigger | Behavior |
| --- | --- | --- |
| Auto Release | `build/config.yml` or `auto-release.yml` itself changes on `main` | Reads `info.version`, derives `v<version>`, and builds/packages/publishes all platforms if no GitHub Release exists; otherwise skips |
| Auto Tag | `build/config.yml` changes on `main` | Creates and pushes the `v<version>` Git tag if missing; otherwise skips |

You can also trigger the pipeline manually:

```bash
gh workflow run auto-release.yml
```

Artifacts:

| Platform | Arch | Artifact |
| --- | --- | --- |
| Windows | amd64 | `cli-tool-center-windows-amd64.zip` |
| Linux | amd64 | `cli-tool-center-linux-amd64.tar.gz` |
| macOS | arm64 | `cli-tool-center-darwin-arm64.zip` |

> Tags/releases created with `GITHUB_TOKEN` do not cascade new workflow runs. Auto Tag therefore only creates the tag, while building and publishing are handled inside Auto Release.

---

## License

MIT
