# Plugin Authoring Skill

**Project:** CLI Tool Center
**Version:** 1.1
**Last Updated:** 2026-11-29

---

## 1. Directory template

```text
plugins/<platform>/<plugin-id>/
├── plugin.json
├── schema.json
├── uischema.json
├── <executable>
└── README.md
```

`<platform>` is one of `windows-amd64`, `linux-amd64`, `darwin-arm64` in this repository.
At runtime the app scans the **direct subdirectories** of the configured plugin directory,
so a packaged build ships `plugins/<plugin-id>/` (no platform level) next to the executable.
Set the directory under **Settings → Plugins** (default `./plugins`, relative to the working
directory); the sidebar reload button reloads the plugin list without restarting the app.

---

## 2. plugin.json quick reference

```json
{
  "$schema": "../../plugin.schema.json",
  "schemaVersion": "1.0",
  "id": "<plugin-id>",
  "name": "<English Name>",
  "name_cn": "<中文名>",
  "description": "...",
  "description_cn": "...",
  "version": "1.0.0",
  "author": "...",
  "homepage": "...",
  "navigation": {
    "group": ["Group", "Subgroup"],
    "group_cn": ["分组", "子分组"],
    "order": 1
  },
  "form": {
    "schema": "schema.json",
    "uischema": "uischema.json"
  },
  "execution": {
    "target": "<executable>",
    "runner": "binary",
    "workingDirectory": ".",
    "environment": { "LOG_LEVEL": "info" },
    "parameters": []
  }
}
```

- `id` must be globally unique (`a-zA-Z0-9._-`) and matches the directory name by convention.
- `runner` is one of `binary` (default), `cmd`, `bat`, `powershell`, `sh`, `python`, `nodejs`.
- Localized fields (`name_cn`, `description_cn`, `group_cn`, `title_cn`, ...) are used when the UI language is Chinese.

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

## 5. schema.json quick reference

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

## 6. uischema.json template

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
wails3 generate bindings -ts
```

---

## 8. Pitfall checklist

- `id` must be globally unique and may only use `a-zA-Z0-9._-`.
- `schema.json` must declare `$schema: https://json-schema.org/draft/2020-12/schema`.
- `uischema.json` uses the JSON Forms format with `scope: "#/properties/<field>"`.
- Local pickers use `options.folderPicker` / `options.filePicker` / `options.saveFilePicker`, not `format`.
- Generic widgets use `options.widget`, not `options.format`.
- A `switch` emits nothing when false; use `bool-option` or `dual-switch` when an explicit false must be passed.
- Arrays render as a checkbox group by default; use `options.widget: select` for a multi-select dropdown.
- History is saved only after form validation passes (latest 5 entries in `history.json`), independent of the run result.
- **Every field must live inside a Group**, even a single discriminator selector; empty groups hide automatically.

---

## 9. References

- [Plugin Authoring Guide](./usage.md)
- [Plugin JSON Schema](../plugins/plugin.schema.json)
- [RJSF Widgets](https://rjsf-team.github.io/react-jsonschema-form/docs/usage/widgets)
