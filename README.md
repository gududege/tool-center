# CLI Tool Center

A desktop app for managing and running CLI tools, built with Wails v3 (Go + React).

Desktop only: the supported targets are Windows (amd64), Linux (amd64) and macOS (arm64). Android and iOS are not supported.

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
- **Workspace tabs**: every click on a sidebar plugin opens a new form tab; tab names default to `<plugin id>_<n>`, can be renamed by double-click and reordered by dragging. Open tabs — names and parameter values — are restored on the next launch.
- **Parameter history**: after form validation passes, parameters are saved to the plugin's `history.json` (latest 20 entries); each entry records the tab name that ran it.
- **Import / export**: parameter JSON is read and written through native dialogs. Import validates the file against the plugin schema and replaces the current parameter set; both actions report success or failure in the corner.
- **Command preview**: a Preview toggle above the form shows the command line generated from the current values.
- **Output panel**: unified view of stdout / stderr / system logs.
- **Resizable layout**: accent-colored drag handles between sidebar, form area and output panel.
- **Settings center**: five tabs — General / Plugins / Interpreter / Proxy / About:
  - General: 18 accent colors, interface and mono fonts (enumerated from installed system fonts), font size 10–24, font weight 300/400/600/700. Changes preview immediately; Save persists.
  - Plugins: plugin directory and registry directory.
  - Interpreter: executable path and arguments for CMD / BAT / PowerShell / Shell / Python / Node.js.
  - Proxy: proxy for plugin processes (no proxy / system proxy / custom http, https or socks5 proxy), injected as `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY`.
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
| Plugins | Plugin directory (default `./plugins`, where plugins are installed) and registry directory (default `./registry`, where pulled registries live), both resolved against the process working directory. Changes take effect immediately after Save |
| Interpreter | Executable path and arguments for the six interpreters. Read from the live settings for every task, so a change applies to the next run without restarting |
| Proxy | Network access for plugin processes: no proxy (also strips inherited proxy variables), system proxy, or a custom http/https/socks5 proxy |
| About | Version and GitHub repository link (version comes from `build/config.yml` → `info.version`) |

- Font dropdowns list fonts installed on this system; the mono dropdown only lists monospaced fonts. **Newly installed fonts appear after restarting the app.**
- If the saved font is no longer installed when the settings dialog opens, it falls back to the default font with a warning; the change is persisted only after Save.
- Closing the dialog or pressing Esc reverts unsaved previews; Reset asks for confirmation and only affects the current tab.
- While a task is still running, Save (and Reset) refuse to change either directory and show a notice asking to wait for the task to finish; a plugin install or registry pull in progress blocks directory changes in the same way (both checks are authoritative in the backend).
- Defaults: theme `system`, language `en`, fonts `Geist` / `Geist Mono`, size 14, weight 400, plugin directory `./plugins`. Existing `settings.json` values are never overwritten by defaults.
- The proxy is injected into plugin processes as `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY` (and the lower-case variants); only tools that read those variables use it. "No proxy" explicitly removes them, so the app-level switch always wins over the environment it inherited. Running tasks keep the environment they were started with.
- "System proxy" reads the operating system configuration (Windows Internet Settings registry, macOS `scutil`, Linux environment variables). A PAC-only configuration is not evaluated and falls back to a direct connection.
- Proxy passwords are obfuscated, not securely encrypted, in `settings.json` (the key is part of the binary).
- **Plugins Manager → Proxy** controls how `registry.json`, manifests and plugin binaries are downloaded: no proxy, GitHub proxy, system proxy or custom proxy. GitHub proxy prefixes (`gh-proxy.com`, `ghfast.top`, `fastgit.cc` and custom ones) are tried from top to bottom; the list can be reordered by dragging. Only GitHub URLs are rewritten, and any failure moves on to the next prefix. Each prefix (or all of them) can be tested before saving: the app requests a tiny GitHub file through every prefix in order and shows the time to first byte, or "Failed" with the reason.

---

## Architecture

```
frontend/         ← React 19 + TypeScript + Vite + TailwindCSS + shadcn/ui
  src/features/
    workspace/      ← DynamicForm (RJSF + Shadow DOM)
    sidebar/        ← plugin navigation tree
    taskPanel/      ← task list
    outputPanel/    ← log output
    settings/       ← settings center (five tabs + per-tab Reset)
  src/lib/          ← appearance tokens (appearance.ts), plugin localization
internal/         ← Go backend
  adapter/wails/    ← Wails API layer (incl. FontApi system font enumeration)
  application/      ← application services (plugin, registry, task, settings)
  domain/           ← domain model (Plugin, Registry, Task, Output, Settings...)
  infrastructure/   ← filesystem, process runner, fonts, registry pull/install, netproxy, secret
plugin.schema.json ← plugin contract, compiled into the binary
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
- Desktop targets only: `build/` contains Windows, Linux and macOS task files. There is no Android or iOS target, and no mobile-specific code or assets are maintained here.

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

macOS DMG packaging (`task darwin:package:dmg`) needs macOS. It uses `build/darwin/icons.icns` — generated from `build/appicon.png` — for both the mounted volume icon and the `.dmg` file icon, and ships no custom DMG window background (the Wails template artwork is not included).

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

Plugins live in their own repository: [gududege/tool-center-plugins](https://github.com/gududege/tool-center-plugins). The application ships no plugins; clients install them from that repository's registry, so a plugin can be updated without rebuilding the application.

Each plugin is a self-contained directory with one `plugin.json` and an executable. The `plugin.json` carries the metadata, the form definition (field schema + layout, embedded inline) and the CLI argument mapping. The 2.0 manifest uses `"schemaVersion": "2.0"`, keeps `execution` before `form`, and rejects the retired keys `author`, `homepage`, `icon`, `output`, `capabilities` and `navigation.order`. The form header comes from the top-level `name` / `description`; do not repeat `title` / `description` at the root of `form.schema`.

The plugin repository adds a `manifest.json` per plugin (version plus the file list with checksums) and, at its root, a generated `registry.json`:

```text
plugins/my-tool/
├── manifest.json        # version + files: install path -> url, sha256
├── plugin.json          # flat layout: one file set for every listed platform
└── my-tool.exe

plugins/other-tool/      # or one directory per platform, when files differ
├── manifest.json
├── windows-amd64/{plugin.json,other-tool.exe}
└── linux-amd64/{plugin.json,other-tool}
```

At runtime the app walks the plugin directory **recursively** and treats every `plugin.json` it finds as one plugin; the layout in between does not matter. The default is `./plugins` (relative to the process working directory). Click the sidebar reload button after adding or editing plugins.

Every `plugin.json` is validated against `plugin.schema.json` at load time — that file is compiled into the binary, so it is not part of the release package. A plugin that fails validation is skipped and reported as `plugin: <name> load failure` in the bottom-right corner; the remaining plugins keep working.

To install plugins, set **Settings → Plugins → Registry directory** (default `./registry`) to the folder that holds the added registries, then use the **Plugins Manager** (sidebar footer) to add registries and install. Adding a registry pulls its `registry.json` **and a local snapshot of every manifest** into `<registry directory>/<name>/`, so browsing and version checks stay offline; installing then downloads the files through the URLs recorded in the snapshot (a local registry keeps reading them from its original folder). A registry whose plugin ids repeat, or whose entries disagree with their manifests, is rejected as a whole and the previous snapshot is kept.

The installed version is recorded in `.install.json` next to `plugin.json` (plugin id, version, registry name, install time, file checksums), while the UI shows the version declared by the installed `plugin.json` as the local version and every registry version for the same id as available updates. A plugin dropped into the plugin directory by hand has no `.install.json` and is listed as a local plugin: it still shows updates found by id, and updating it from a registry makes it registry-managed.

The **Plugins Manager** is the day-to-day UI: **Plugins** lists what is installed with its registry source, one update badge per registry that offers another version (choosing the source when several do), and uninstall (with a confirmation); **Explore** browses everything the configured registries offer — the registry name comes first on each row so the same plugin from different registries stays distinguishable, followed by name, group, version, the local version (matched by id) and the install/update button; **Registry** manages registries — a name plus an address pointing at an aggregate `registry.json` (local path, GitHub URL or plain http(s) URL); **Proxy** configures the registry download proxy (including the ordered GitHub mirror prefixes). Registries are separate namespaces: the same id from two registries is two entries, and every one of them can be installed or updated independently. Installing, updating or uninstalling a plugin is refused while one of its tasks is still running.

Saving a different registry directory asks what to do with the old one: migrate its registry data, or delete the old directory, with overwrite/skip choices when the target already holds data. Registry data pulled by older versions referenced manifests remotely; re-add such a registry once to get local manifest snapshots.

To work on a plugin, clone the plugin repository and point **Settings → Plugins → Plugin directory** at it. Note that a checkout keeps the per-platform variants side by side, so several `plugin.json` files share one id and the loader keeps the last one scanned (lexical order — the Windows copy wins); installed plugins have exactly one copy per id.

Documentation:

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill.md)
- [Plugin JSON Schema](./plugin.schema.json) (source of truth for the load-time validation)

Example plugins live in the plugin repository: [`tia-export`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/tia-export) (industrial automation), [`tcping`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/tcping) (network tool), [`shim-builder`](https://github.com/gududege/tool-center-plugins/tree/main/plugins/shim-builder), and the `cli-print-*` demos covering every runner (`bat`, `cmd`, `powershell`, `python`, `nodejs`, `sh`, `binary`).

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
