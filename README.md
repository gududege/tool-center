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
- **CLI argument mapping**: argument, argument-array, option, option-array, switch, bool-option and dual-switch kinds.
- **Task management**: run multiple tasks concurrently; tasks are decoupled from tabs. The task list has a case-insensitive filter (plugin / tab / command; the tab filter applies to persisted rows), a Delete all action for finished tasks, and 50 persisted rows per page with running tasks pinned above the page.
- **Workspace tabs**: every click on a sidebar plugin opens a new form tab; tab names default to `<plugin id>_<n>`, can be renamed by double-click and reordered by dragging. Open tabs — names and parameter values — are restored on the next launch.
- **Rerun from the task list**: every finished task (completed, failed, cancelled, stopped, or a stale running row shown as `Interrupted`) has a `Rerun` button. It opens a new tab and restores the sanitized parameter snapshot stored on the task itself. Values the current form no longer accepts (unknown fields, type/enum/const changes) are skipped and reported in a corner toast, together with any password/file fields that have to be re-entered; tasks without a snapshot — including plugins that take no parameters and tasks written before snapshots existed — show the button disabled.
- **Presets**: the `Preset` button saves the current parameters under a name (1–64 characters, unique per plugin, case-insensitive; saving over an existing name asks for confirmation) into `presets.json` in that plugin's directory, and loads or deletes saved ones. Presets are shared by every tab of the same plugin, keep password fields blank (a blank top-level password keeps the current value on load) and do not store binary values. They survive plugin updates and are removed together with the plugin directory when it is uninstalled.
- **Import / export**: parameter JSON is read and written through native dialogs. Binary values are removed (inside arrays they become `<binary:omitted>`) and password fields are blank; importing keeps the current top-level password when the imported one is empty. Import checks the file's shape against the plugin schema (unknown fields and JSON type mismatches; `required`, `enum`, range and `format` rules are not enforced) and replaces the rest of the parameter set; both actions report success or failure in the corner.
- **Command preview**: on by default, a per-tab Preview toggle in the form's action bar (below the fields) shows the command line generated from the current values and keeps the setting across restarts. The preview uses the raw values; the command recorded in the logs masks passwords and omits binary values instead.
- **Output popup**: one task's output opens in a large dialog (only one at a time; opening another replaces it). stdout and stderr are shown as separate tabs with search, wrapping, copying, display-only line numbers and a truncation notice (line numbers are not copied). The view follows new output while the scrollbar is at the bottom and keeps its position once you scroll up. Silent tasks open it while they are still running (live stream with a `LIVE` badge) and switch to the persisted output when they finish. Lines carry no per-line timestamp (CLIs that need one print it themselves).
- **Interactive runs**: each tab has an `Interactive` switch (on by default, persisted with the tab). When on, Run opens the command in a native terminal window — Windows console, the system terminal on Linux, Terminal.app on macOS — so interactive CLIs can read input; stdin stays the real terminal while stdout/stderr are still written to the raw logs and the final `output.log`. The run is launched by a small relay embedded in the binary and extracted to `<data>/bin/` on first use. Interactive tasks are ended from their terminal window and offer no Cancel/Stop buttons: a normal exit (including a nonzero code) is `completed` with that code, Ctrl+C is `cancelled`, and closing the window or a failed terminal start is `stopped`. When the program ends (or the user presses Ctrl+C) the terminal window stays open so the output can be read there — press Enter (or close the window) to dismiss it; the task itself finishes as soon as the program exits. On Windows the terminal stream is normalized to UTF-8: the relay sets the window's output code page and decodes non-UTF-8 output with the system ANSI code page, so Chinese from both UTF-8 and GBK CLIs renders correctly. Raw log files keep the original bytes, and the app's Output panel still assumes UTF-8, so a GBK CLI may show replacement characters there. If no terminal is available, Run is disabled with the reason and silent mode keeps working.
- **Resizable layout**: accent-colored drag handles between sidebar, form area and the bottom task list.
- **Settings center**: five tabs — General / Data / Interpreter / Proxy / About:
  - General: 18 accent colors, interface and mono fonts (enumerated from installed system fonts), font size 10–24, font weight 300/400/600/700, output line limit (values above 20,000 are accepted but rendering is capped at 20,000). Changes preview immediately; Save persists.
  - Data: the data directory (default `./data` next to the executable) holding `plugins/`, `registry/` and `log/`, with installed/registry counts, absolute paths, an Open button for the data root, and log settings (level, retention days, compression threshold, inline cap). The terminal relay is extracted to `<data>/bin/` on demand and is not shown in the tab.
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
| General | Accent color, interface font, mono font, font size, font weight, output line limit (render cap 20,000) |
| Data | Data directory (default `./data`, next to the executable) holding `plugins/`, `registry/`, `log/` and (on demand) `bin/` for the terminal relay. Shows installed plugin count, configured registry count, absolute paths with an Open button for the data root, and the log policy (level, retention days, compression threshold MiB, inline cap MiB) |
| Interpreter | Executable path and arguments for the six interpreters. Read from the live settings for every task, so a change applies to the next run without restarting |
| Proxy | Network access for plugin processes: no proxy (also strips inherited proxy variables), system proxy, or a custom http/https/socks5 proxy |
| About | Version and GitHub repository link (version comes from `build/config.yml` → `info.version`) |

- `settings.json` and `data/` live next to the executable (on macOS, next to the `.app` bundle), not in the process working directory. If that directory is not writable, the app shows a blocking dialog with a Quit button; it stays open until the button is clicked.
- The app writes three logs under `data/log`: `application.log` (user actions and warnings/errors), `task.log` (task lifecycle; run rows carry `taskType: interactive|silent`, and the running/finished row carries the sanitized parameter snapshot used by rerun — delete tombstones are the exception) and `plugin_<id>_output.log` (one entry per run; stdout/stderr are plain text or base64(zstd) when above the configured threshold). The log level filters `application.log` only; the task and output logs are always written. Files rotate daily with a `_YYYYMMDD` suffix; date-suffixed files older than the retention window are deleted every 10 minutes. The running id `task-<yyyyMMdd-HHmmssfff>-<NNN>` links all three.
- Font dropdowns list fonts installed on this system; the mono dropdown only lists monospaced fonts. **Newly installed fonts appear after restarting the app.**
- If the saved font is no longer installed when the settings dialog opens, it falls back to the default font with a warning; the change is persisted only after Save.
- Closing the dialog or pressing Esc reverts unsaved previews; Reset asks for confirmation and only affects the current tab. The Data tab reset resets the log policy but never the data directory.
- While a task is still running, Save refuses to change the data directory and shows a notice asking to wait; a plugin install or registry pull in progress blocks the change in the same way (both checks are authoritative in the backend).
- Changing the data directory asks what to do with the old data. When the target is empty it offers copy, copy and delete, or skip; when it already has data it offers overwrite, overwrite and delete, or skip (the default). Only the `plugins/`, `registry/` and `log/` subdirectories are moved or deleted; `<data>/bin` is re-extracted on demand, and skip still switches to the new directory.
- Defaults: theme `system`, language `en`, fonts `Geist` / `Geist Mono`, size 14, weight 400, data directory `./data`, log level `info`, retention 90 days, compression threshold 1 MiB, inline cap 16 MiB, output line limit 10,000. Existing `settings.json` values are kept; missing or zero values are normalized to these defaults.
- The proxy is injected into plugin processes as `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY` (and the lower-case variants); `NO_PROXY` (and `no_proxy`) defaults to `localhost,127.0.0.1,::1` and is extended with the system bypass list. Only tools that read those variables use it. "No proxy" explicitly removes all of them, so the app-level switch always wins over the environment it inherited. Running tasks keep the environment they were started with.
- "System proxy" reads the operating system configuration (Windows Internet Settings registry, macOS `scutil`, Linux environment variables). A PAC-only configuration is not evaluated and falls back to a direct connection.
- Proxy passwords are obfuscated, not securely encrypted, in `settings.json` (the key is part of the binary).
- **Plugins Manager → Proxy** controls how `registry.json`, manifests and plugin binaries are downloaded: no proxy, GitHub proxy, system proxy or custom proxy. GitHub proxy prefixes (`gh-proxy.com`, `ghfast.top`, `fastgit.cc` and custom ones) are tried from top to bottom; the list can be reordered by dragging. Only GitHub URLs are rewritten, and any failure moves on to the next prefix. Each prefix (or all of them) can be tested before saving: the app requests a tiny GitHub file through every prefix in order and shows the time to first byte, or "Failed" with the reason. The test uses the GitHub-proxy path, so custom/system proxy fields are not exercised.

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

The build tasks first cross-compile and embed the terminal relay (`generate:relay`); `go test ./...` does not need it — builds without the payload simply disable interactive mode.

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
├── manifest.json        # version + artifacts[]: platforms -> files (path -> url, sha256)
├── plugin.json          # flat layout: one file set for every listed platform
└── my-tool.exe

plugins/other-tool/      # or one directory per platform, when files differ
├── manifest.json
├── windows-amd64/{plugin.json,other-tool.exe}
└── linux-amd64/{plugin.json,other-tool}
```

At runtime the app walks the plugin directory **recursively** and treats every `plugin.json` it finds as one plugin; the layout in between does not matter. The plugin directory is always `<data directory>/plugins` (default `./data/plugins` next to the executable). Click the sidebar reload button after adding or editing plugins.

Every `plugin.json` is validated against `plugin.schema.json` at load time — that file is compiled into the binary, so it is not part of the release package. A plugin that fails validation is skipped and reported as `plugin: <name> load failure` in the bottom-right corner; the remaining plugins keep working.

To install plugins, use the **Plugins Manager** (sidebar footer) to add registries and install; **Settings → Data** shows the data directory and the absolute paths. Adding a registry pulls its `registry.json` **and a local snapshot of every manifest** into `<data directory>/registry/<name>/`, so browsing and version checks stay offline; installing then downloads the files through the URLs recorded in the snapshot (a local registry keeps reading them from its original folder). A registry whose plugin ids repeat, whose manifest id/version disagree with the entry, or whose manifest is invalid is rejected as a whole and the previous snapshot is kept; other per-entry problems are shown as issues.

The installed version is recorded in `.install.json` next to `plugin.json` (plugin id, version, registry name, install time, file checksums), while the UI shows the version declared by the installed `plugin.json` as the local version and every registry version for the same id as an available version change (older versions are offered as downgrades). A plugin dropped into the plugin directory by hand has no `.install.json` and is listed as a local plugin: it still shows versions found by id, and updating it from a registry makes it registry-managed.

The **Plugins Manager** is the day-to-day UI: **Plugins** lists what is installed with its registry source, one update badge per registry that offers another version (choosing the source when several do), and uninstall (with a confirmation); **Explore** browses everything the configured registries offer — the registry name comes first on each row so the same plugin from different registries stays distinguishable, followed by name, group, version, the local version (matched by id) and the install/update button; **Registry** manages registries — a name plus an address pointing at an aggregate `registry.json` (local path, GitHub URL or plain http(s) URL); **Proxy** configures the registry download proxy (including the ordered GitHub mirror prefixes). Registries are separate namespaces: the same id from two registries is two Explore entries with their own version and update action. Only one copy per id can be installed at a time, so installing from another source switches the installed copy's source. Installing, updating or uninstalling a plugin is refused while one of its tasks is still running.

Changing **Settings → Data → Data directory** asks what to do with the old data. When the target is empty it offers copy, copy and delete, or skip; when it already has data it offers overwrite, overwrite and delete, or skip (the default). Only the `plugins/`, `registry/` and `log/` subdirectories are moved or deleted; other files in the old directory are kept, `<data>/bin` is re-extracted on demand, and skip still switches to the new directory. The plugin scan and the registry service switch to the new directory immediately after Save.

To work on a plugin, clone the plugin repository and put the checkout under `<data directory>/plugins` (or set the data directory to a folder whose `plugins/` contains it). Note that a checkout keeps the per-platform variants side by side, so several `plugin.json` files share one id and the loader keeps the last one scanned (lexical order — the Windows copy wins); installed plugins have exactly one copy per id. Install and uninstall only manage `<data directory>/plugins/<id>`, so a nested hand copy is not removed and can still win the last-scanned rule.

Documentation:

- [Plugin Authoring Guide](./docs/usage.md)
- [Plugin Authoring Skill](./docs/skill-plugin.md) — how to write `plugin.json`
- [Plugin Registry Skill](./docs/skill-registry.md) — `manifest.json` and the `registry.json` scripts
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
