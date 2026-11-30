# Plugin Authoring Skill

**Project:** CLI Tool Center
**Version:** 2.0
**Last Updated:** 2026-11-30

---

## 1. Directory template

```text
plugins/<plugin-id>/            (installed plugin: exactly one copy per id)
├── plugin.json          (metadata + form definition + CLI mapping)
├── <executable>
└── README.md
```

Plugins are distributed from `gududege/tool-center-plugins`. There a plugin also has a
`manifest.json` (version + file list with checksums) and, when the files differ per platform,
one subdirectory per platform:

```text
plugins/<plugin-id>/
├── manifest.json
├── windows-amd64/{plugin.json,<executable>}
└── linux-amd64/{plugin.json,<executable>}
```

Platform directory names are `windows-amd64`, `linux-amd64` and `darwin-arm64`; a single flat
file set (`plugin.json` next to the artifacts) is used when one copy works everywhere.
At runtime the app walks the configured plugin directory **recursively** and loads every
`plugin.json` it finds, so the nesting in between is free-form. Plugin ids must be unique
across the whole tree — the last definition scanned wins and every overwrite shows a warning toast.
Set the directory under **Settings → Plugins** (default `./plugins`, relative to the working
directory); the sidebar reload button reloads the plugin list without restarting the app.
The supported install path is the **Plugins Manager** in the app: the repository publishes an
aggregate `registry.json`, and each plugin's `manifest.json` lists its per-platform files with
checksums. Installing writes `.install.json` next to `plugin.json`; a plugin copied in by hand
still loads, it simply has no registry source or update badge.

---

## 2. plugin.json quick reference

```json
{
  "schemaVersion": "2.0",
  "id": "<plugin-id>",
  "name": "<English Name>",
  "name_cn": "<中文名>",
  "description": "...",
  "description_cn": "...",
  "version": "1.0.0",
  "navigation": {
    "group": ["Group", "Subgroup"],
    "group_cn": ["分组", "子分组"]
  },
  "execution": {
    "target": "<executable>",
    "runner": "binary",
    "workingDirectory": ".",
    "environment": { "LOG_LEVEL": "info" },
    "parameters": []
  },
  "form": {
    "schema": { "$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {} },
    "uischema": { "type": "VerticalLayout", "elements": [] }
  }
}
```

- `schemaVersion` must be exactly `"2.0"`; there is **no** root `$schema` key.
- The form lives **inside** `plugin.json` as two objects (`form.schema`, `form.uischema`), not as paths to sibling files.
- `form` itself is optional (a plugin with no parameters), as is `form.uischema`.
- `id` must be globally unique (`a-zA-Z0-9._-`) and matches the directory name by convention.
- Canonical key order is `schemaVersion`, `id`, `name`, `name_cn`, `description`, `description_cn`, `version`, `navigation`, `execution`, `form` — `execution` comes before `form`.
- Removed in 2.0: `author`, `homepage`, `icon`, `output`, `capabilities` and `navigation.order`; they are unknown keys and make the plugin fail to load.
- `runner` is one of `binary` (default), `cmd`, `bat`, `powershell`, `sh`, `python`, `nodejs`.
- Localized fields (`name_cn`, `description_cn`, `group_cn`, `title_cn`, ...) are used when the UI language is Chinese.
- Unknown keys are rejected: the file is validated against `plugin.schema.json` (repository root), which is compiled into the binary.
- The top-level `name` / `description` is the only form header; do not repeat `title` / `description` at the root of `form.schema`.

---

## 3. Parameter mapping quick reference

```json
{ "field": "x", "kind": "argument" }
{ "field": "x", "kind": "argument-array" }
{ "field": "x", "kind": "option", "flag": "--x" }
{ "field": "x", "kind": "option-array", "flag": "--x", "style": "repeat" }
{ "field": "x", "kind": "option-array", "flag": "--x", "style": "join", "separator": "," }
{ "field": "x", "kind": "option-array", "flag": "--x", "style": "equals", "separator": "," }
{ "field": "x", "kind": "switch", "flag": "--x" }
{ "field": "x", "kind": "bool-option", "flag": "--x" }
{ "field": "x", "kind": "dual-switch", "trueFlag": "--x", "falseFlag": "--no-x" }
```

---

## 4. Widgets

### 4.1 Local custom widgets (preferred)

| Purpose        | uischema Control options     |
| -------------- | ---------------------------- |
| Directory pick | `{ "folderPicker": true }`   |
| File pick      | `{ "filePicker": true }`     |
| Save file      | `{ "saveFilePicker": true }` |

### 4.2 RJSF built-in widgets

| Purpose       | options                       |
| ------------- | ----------------------------- |
| Multi-line    | `{ "widget": "textarea" }`    |
| Radio group   | `{ "widget": "radio" }`       |
| Dropdown      | `{ "widget": "select" }`      |
| Hidden field  | `{ "widget": "hidden" }`      |
| Range slider  | `{ "widget": "range" }`       |
| Number step   | `{ "widget": "updown" }`      |
| Password      | `{ "inputType": "password" }` |

### 4.3 Format-driven controls

| Format        | Control        |
| ------------- | -------------- |
| `email`       | email          |
| `uri` / `url` | url            |
| `date`        | date           |
| `date-time`   | datetime-local |
| `time`        | time           |
| `color`       | color          |
| `password`    | password       |

---

## 5. form.schema quick reference

Paste this object as the value of `form.schema`. The `$schema` line declares the dialect and is
required: the schema is validated against the 2020-12 meta-schema at load time.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["fieldA"],
  "properties": {
    "fieldA": {
      "type": "string",
      "title": "Field A",
      "title_cn": "字段 A",
      "description": "...",
      "description_cn": "...",
      "default": "default value"
    },
    "fieldB": {
      "type": "integer",
      "minimum": 0,
      "maximum": 100,
      "default": 50
    },
    "fieldC": {
      "type": "boolean",
      "default": true
    },
    "fieldD": {
      "type": "string",
      "enum": ["a", "b", "c"],
      "default": "a"
    },
    "fieldE": {
      "type": "array",
      "items": { "type": "string", "enum": ["x", "y", "z"] },
      "uniqueItems": true
    }
  }
}
```

---

## 6. form.uischema template

Paste this object as the value of `form.uischema` (optional: without it, fields render in
`properties` order).

**Every field must live inside a Group** (single-field groups included), otherwise it is
rendered after all groups.

```json
{
  "type": "VerticalLayout",
  "elements": [
    {
      "type": "Group",
      "label": "Group Name",
      "label_cn": "分组名称",
      "elements": [
        { "type": "Control", "scope": "#/properties/fieldA" },
        {
          "type": "Control",
          "scope": "#/properties/fieldB",
          "options": { "widget": "radio" }
        }
      ]
    }
  ]
}
```

With `oneOf` / `dependencies`, keep the fields of every branch inside its own Group; groups
whose fields are filtered out by the current branch are hidden automatically.

---

## 7. Common commands

```bash
# Validate the Go backend
go test ./...

# Validate the frontend
cd frontend
npm run test
npm run build

# Regenerate Wails bindings (after changing the Go API)
wails3 generate bindings -ts -i
```

---

## 8. Pitfall checklist

- `id` must be globally unique and may only use `a-zA-Z0-9._-`.
- `schemaVersion` must be `"2.0"`; the 1.0 layout (separate `schema.json` / `uischema.json` files referenced by path) is rejected at load time.
- There is no root `$schema` key in `plugin.json`; only the inner `form.schema` declares `$schema: https://json-schema.org/draft/2020-12/schema`.
- Unknown keys are rejected, so a typo like `exectuion` makes the plugin fail to load instead of being ignored.
- A plugin that fails validation is skipped and reported as `plugin: <name> load failure` in the bottom-right corner; the reason carries the JSON pointer (e.g. `/form/schema: got string, want object`).
- `form.uischema` uses the JSON Forms format with `scope: "#/properties/<field>"`; a scope that matches no property only logs a warning.
- Local pickers use `options.folderPicker` / `options.filePicker` / `options.saveFilePicker`, not `format`.
- Generic widgets use `options.widget`, not `options.format`.
- A `switch` emits nothing when false; use `bool-option` or `dual-switch` when an explicit false must be passed.
- Arrays render as a checkbox group by default; use `options.widget: select` for a multi-select dropdown.
- History is saved only after form validation passes (latest 20 entries in `history.json`, each recording the tab name that ran it), independent of the run result.
- **Every field must live inside a Group**, even a single discriminator selector; empty groups hide automatically.

---

## 9. References

- [Plugin Authoring Guide](./usage.md)
- [Plugin JSON Schema](../plugin.schema.json)
- [RJSF Widgets](https://rjsf-team.github.io/react-jsonschema-form/docs/usage/widgets)
