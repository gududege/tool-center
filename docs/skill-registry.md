# Plugin Registry Skill

**Project:** CLI Tool Center
**Last Updated:** 2026-12-03
**Plugin repository:** <https://github.com/gududege/tool-center-plugins>

This skill covers publishing CLI plugins in the plugin repository: one `manifest.json` per plugin,
then the repository scripts generate the aggregate `registry.json`. To turn a CLI program into a
`plugin.json` first, use [Plugin Authoring Skill](./skill-plugin.md).

---

## 1. Repository layout

```text
registry.json                  generated index of every installable plugin
scripts/check.go               refreshes checksums, validates, writes check_result
scripts/aggregate.go           builds registry.json from the passing manifests
scripts/Taskfile.yml           local entry point, same steps as CI
plugins/<id>/manifest.json     distribution metadata for one plugin
plugins/<id>/<platform>/...    one directory per platform, when files differ
plugins/<id>/...               or flat, when one file set covers every platform
```

Examples:

```text
plugins/tcping/                        # target name differs per platform
├── manifest.json
├── windows-amd64/{plugin.json,tcping.exe,README.md}
├── linux-amd64/{plugin.json,tcping,README.md}
└── darwin-arm64/{plugin.json,tcping,README.md}

plugins/cli-print-python/              # one script for every platform
├── manifest.json
├── plugin.json
└── cli-print.py
```

- A plugin directory is named after the plugin id. The directory name, `manifest.json` `id`, and
  `plugin.json` `id` must all match.
- Platform directory names (`windows-amd64`, `linux-amd64`, `darwin-arm64`) are only path segments.
  Manifest platform entries are `GOOS/GOARCH` (for example `windows/amd64`) or `any`.
- `plugin.json` is owned by tool-center and validated by its schema; see
  [Plugin Authoring Skill](./skill-plugin.md).

---

## 2. Create one manifest.json per plugin

Walk `plugins/<id>/` one plugin at a time. Each plugin has exactly one `manifest.json` at the
plugin root; it describes the current release only (no version directories or per-version tags).

### 2.1 Flat layout (one file set for every platform)

```json
{
  "schemaVersion": "1.0",
  "id": "cli-print-python",
  "version": "1.0.0",
  "artifacts": [
    {
      "platforms": ["windows/amd64", "linux/amd64", "darwin/arm64"],
      "files": {
        "plugin.json": { "url": "plugin.json", "sha256": "" },
        "cli-print.py": { "url": "cli-print.py", "sha256": "" }
      }
    }
  ]
}
```

### 2.2 Per-platform layout (files differ, e.g. `.exe` names)

```json
{
  "schemaVersion": "1.0",
  "id": "tcping",
  "version": "2.8.0",
  "artifacts": [
    {
      "platforms": ["windows/amd64"],
      "files": {
        "plugin.json": { "url": "windows-amd64/plugin.json", "sha256": "" },
        "tcping.exe": { "url": "windows-amd64/tcping.exe", "sha256": "" },
        "README.md": { "url": "windows-amd64/README.md", "sha256": "" }
      }
    },
    {
      "platforms": ["linux/amd64"],
      "files": {
        "plugin.json": { "url": "linux-amd64/plugin.json", "sha256": "" },
        "tcping": { "url": "linux-amd64/tcping", "sha256": "" },
        "README.md": { "url": "linux-amd64/README.md", "sha256": "" }
      }
    }
  ]
}
```

The empty `sha256` values are fine before the first check: `scripts/check.go` fills them in.

### 2.3 Field reference

| Field | Required | Meaning |
| --- | --- | --- |
| `schemaVersion` | yes | Manifest format version, exactly `"1.0"`. |
| `id` | yes | Plugin id; must equal the directory name and `plugin.json`'s `id`. |
| `version` | yes | Current released version. Must equal `plugin.json`'s `version` exactly (the client compares strings). |
| `artifacts` | yes | Non-empty array; one entry per file set. |
| `artifacts[].platforms` | yes | Non-empty array of `GOOS/GOARCH` tokens or `any`. |
| `artifacts[].files` | yes | Non-empty map of **install path → `{ url, sha256 }`**. |
| `check_result` | — | Written by `scripts/check.go`: `"pass"` or one reason per line. Never edit by hand. |

Rules for `files`:

- The key is the path created **inside** `<data directory>/plugins/<id>/`. `"plugin.json"` installs
  next to the executable; `"bin/helper.exe"` installs into a subdirectory. It must be relative and
  must not escape the plugin directory.
- `url` is resolved against the directory containing `manifest.json`. Use a relative path
  (recommended) or an `http(s)://` URL for artifacts hosted elsewhere (for example a GitHub
  Release asset). `file:` URLs and absolute local paths are rejected by the checker.
- Every file needs a 64-character hex `sha256`. The checker recomputes it from the local file or
  downloads the remote URL into a temporary `.temp/` directory, hashes it, and deletes it.
- Every artifact must list `plugin.json`, and it must be a local relative file. The checker verifies
  its `schemaVersion` is `"2.0"`, its `id` equals the manifest id, its `name` is non-empty, and its
  `version` equals the manifest version.
- The first artifact's `plugin.json` also supplies `name`, `description` and `group` for
  `registry.json`; the localized `*_cn` fields stay in `plugin.json` and are read by the client
  after install.
- `.gitattributes` sets `* -text`: line-ending conversion would change the bytes clients download
  and invalidate every checksum.

---

## 3. Generate registry.json with the scripts

Run from the repository root. Task is optional; the `go run` commands are the whole pipeline and
need only the Go standard library (no `go.mod`).

```bash
# check + aggregate (same order as CI)
task -t scripts/Taskfile.yml all

# or without Task
go run ./scripts/check.go plugins
go run ./scripts/aggregate.go plugins

# another plugin tree
PLUGINS=/some/tree task -t scripts/Taskfile.yml all
```

### 3.1 `check.go` — refresh checksums, validate, record result

For every `manifest.json` under `plugins/`:

1. Discards the previous `check_result`.
2. Recomputes the `sha256` of every listed file. Local files are hashed in place; `http(s)` files
   are downloaded into a per-manifest `.temp/` directory, hashed and deleted.
3. Validates the manifest the way the client does: schema version, id vs directory, platform
   tokens, install paths, URL form, checksum format, and the `plugin.json` id/version/name rules.
4. Writes the refreshed checksums plus the new `check_result` back to the manifest.

`check_result` is `"pass"` when nothing is wrong; otherwise it holds one reason per line. The
command exits non-zero when any manifest failed. A file that cannot be read or downloaded becomes a
reason while the other entries are still refreshed.

`task -t scripts/Taskfile.yml all` stops after a failed check, so fix the plugin before running it
again. CI runs the two commands as separate steps instead (see §4).

### 3.2 `aggregate.go` — build the index

`scripts/aggregate.go` scans the same tree and writes `registry.json` next to the scanned folder
(repository root for `plugins`).

- Only manifests whose `check_result` is `"pass"` are included. A broken plugin disappears from the
  registry instead of breaking the whole index.
- Entries are sorted by `id`.
- Each entry's `platforms` is the union of all artifact platforms.
- The aggregator fails (exit non-zero) if two manifests declare the same `id`; the client treats a
  registry as a namespace and rejects duplicate ids.
- `generatedAt` is reused while the plugin list is unchanged, so CI stays quiet.

### 3.3 CI

`.github/workflows/registry.yml` runs on every push that touches `plugins/**`, `scripts/**` or the
workflow itself:

1. `go run ./scripts/check.go plugins` (failures become Actions warnings and are recorded in the
   manifests; the run continues).
2. `go run ./scripts/aggregate.go plugins`.
3. Commits the refreshed manifests and `registry.json` when they changed, with `[skip ci]`.

The same workflow can be started manually with `workflow_dispatch`.

---

## 4. Publishing and updating a plugin

Publishing:

1. Create `plugins/<id>/` with `plugin.json`, the artifact and `manifest.json`. Use one
   subdirectory per platform when the files differ (at minimum when `execution.target` differs,
   as it does for Windows `.exe` names).
2. Set the same `version` in `plugin.json` and `manifest.json`, and list every file under the
   correct artifact with an empty or current `sha256`.
3. Run `task -t scripts/Taskfile.yml all` (or the two `go run` commands) and fix every reported
   reason.
4. Commit and push. CI refreshes the checksums and regenerates `registry.json`.

Updating:

1. Replace the artifact files.
2. Bump `version` in **both** `plugin.json` and `manifest.json`; keep them identical.
3. Run the check and aggregate steps.
4. Commit and push.

A rollback means restoring the previous files and bumping the version again; clients do not pin old
versions.

---

## 5. What registry.json contains

```json
{
  "schemaVersion": 1,
  "generatedAt": "2026-12-03T00:00:00Z",
  "plugins": [
    {
      "id": "tcping",
      "name": "TCPING",
      "description": "A cross-platform TCP ping utility ...",
      "group": ["Network", "TCPING"],
      "version": "2.8.0",
      "platforms": ["windows/amd64", "linux/amd64", "darwin/arm64"],
      "manifest": "plugins/tcping/manifest.json"
    }
  ]
}
```

- `schemaVersion` is the integer `1`.
- `plugins` is sorted by `id`; only canonical English metadata is duplicated here.
- `platforms` is the union over all artifacts; clients on other platforms filter the plugin out.
- `manifest` is relative to `registry.json`. Relative file URLs are relative to that manifest, so
  the whole tree can be served from `raw.githubusercontent.com`, jsDelivr, a local clone or a mirror
  without rewriting anything.
- The file is generated: edit manifests and rerun the scripts instead of editing `registry.json`.

Client behavior:

- Adding a registry in **Plugins Manager → Registry** pulls `registry.json` and a local snapshot of
  every manifest into `<data directory>/registry/<name>/`.
- Installing writes files into `<data directory>/plugins/<id>/` using the `files` map and records
  `.install.json` with the source registry and version.
- Versions are compared as strings. Any different version is offered (older versions as a
  downgrade); there are no pinned versions.
- The executable bit is restored on Unix for install paths without an extension or ending in
  `.sh`; the repository keeps the bit in Git (`100755`).
- Registries are separate namespaces: the same id from two registries is two entries. Only one copy
  per id can be installed at a time, so installing from another source switches the installed copy.

---

## 6. Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| `manifest: id "..." does not match its directory` | Rename the directory or fix `manifest.json` `id`; it must also equal `plugin.json` `id`. |
| `plugin.json version ... differs from the manifest version` | Bump both files to the same string. |
| `invalid platform "windows-amd64"; expected any or GOOS/GOARCH` | Use `windows/amd64` in `platforms`; directory names may stay `windows-amd64`. |
| `plugin.json is missing` | Every artifact must list `plugin.json` as a local relative file. |
| `sha256 ... is invalid` | Leave it empty and rerun `check.go`, or copy the value it writes. |
| `cannot sync ...` | The `url` is missing, remote and unreachable, or not a relative/http(s) path. |
| `check_result is not pass` in the aggregator | Fix the reasons in the manifest, rerun the check, then aggregate. |
| Plugin missing from `registry.json` | Its `check_result` is not `"pass"`, or the aggregator skipped it; rerun the check. |
| Duplicate id error from the aggregator | Two `manifest.json` files declare the same `id`; ids are unique inside one registry. |
| Checksums change on every checkout | Keep `* -text` in `.gitattributes`; do not let Git convert line endings. |

---

## 7. References

- [Plugin repository README](https://github.com/gududege/tool-center-plugins)
- [Plugin Authoring Skill](./skill-plugin.md) — `plugin.json`
- [Plugin Authoring Guide](./usage.md) — field reference and packaging summary
- [Plugin JSON Schema](../plugin.schema.json)
