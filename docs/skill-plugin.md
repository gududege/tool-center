# Plugin Authoring Skill (plugin.json)

**Project:** CLI Tool Center
**Version:** 2.0
**Last Updated:** 2026-12-03

This skill turns one CLI program into a tool-center plugin: one `plugin.json` next to the
executable. To publish it in the plugin repository (per-plugin `manifest.json` and the generated
`registry.json`), use [Plugin Registry Skill](./skill-registry.md).

---

## 1. Directory template

An installed plugin is one directory per id:

```text
<data directory>/plugins/<plugin-id>/
├── plugin.json          (metadata + form definition + CLI mapping)
├── <executable>
└── README.md            (optional)
```

- The plugin directory is always `<data directory>/plugins` (default `./data/plugins` next to the
  executable). Change the data directory under **Settings → Data**.
- The app walks the plugin directory **recursively** and loads every `plugin.json` it finds. The
  nesting in between is free-form, but plugin ids should be unique within the scanned tree: a later
  definition overwrites an earlier one and shows a warning toast.
- Reload the list with the sidebar reload button; no app restart is needed.
- Install from the **Plugins Manager → Registry**, or copy a plugin in by hand. A hand copy loads
  the same way; it simply has no registry source or update badge.

The plugin repository uses one extra file per plugin (`manifest.json`) and may keep one
subdirectory per platform. See [Plugin Registry Skill](./skill-registry.md) for that layout.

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
- The form lives **inside** `plugin.json` as two objects (`form.schema`, `form.uischema`), not as
  paths to sibling files.
- `form` itself is optional (a plugin with no parameters), as is `form.uischema`.
- `id` must be unique within the scanned plugin tree (`a-zA-Z0-9._-`) and matches the directory name
  by convention. Duplicate ids are last-wins with a warning; the same id in different registries is
  a separate namespace.
- Canonical key order is `schemaVersion`, `id`, `name`, `name_cn`, `description`, `description_cn`,
  `version`, `navigation`, `execution`, `form` — `execution` comes before `form`. This is a
  convention; the loader validates by key, not by object order.
- Removed in 2.0: `author`, `homepage`, `icon`, `output`, `capabilities` and `navigation.order`;
  they are unknown keys and make the plugin fail to load.
- `runner` is one of `binary` (default), `cmd`, `bat`, `powershell`, `sh`, `python`, `nodejs`.
- `workingDirectory` is optional. When empty the child process inherits the application's working
  directory; relative values are resolved there, not against the plugin directory.
- Localized fields (`name_cn`, `description_cn`, `group_cn`, `title_cn`, ...) are used when the UI
  language is Chinese.
- Unknown keys are rejected: the file is validated against `plugin.schema.json` (repository root),
  which is compiled into the binary.
- The top-level `name` / `description` is the only form header; do not repeat `title` /
  `description` at the root of `form.schema`.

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
{ "field": "x", "kind": "option", "flag": "--x", "defaultValue": "fallback" }
```

- `style` defaults to `repeat`; `separator` defaults to `,`.
- Always set `flag` for `option`, `option-array`, `switch` and `bool-option`; the schema does not
  require it, but a missing flag makes the backend emit an empty argument.
- `defaultValue` is a backend fallback for an absent field. It is not rendered by the form and is
  not applied by the command Preview; use the schema `default` for a visible default.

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

Paste this object as the value of `form.schema`. Include the `$schema` dialect declaration so
editors and validators agree; the loader compiles the object as a JSON Schema even when the key is
absent.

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

## 7. Load-time validation and reload

Every `plugin.json` is checked when plugins are scanned (startup and every sidebar reload):

1. It must be valid JSON and satisfy `plugin.schema.json` — required keys present,
   `schemaVersion` exactly `"2.0"`, no unknown keys, `form.schema` / `form.uischema` **objects**
   rather than paths.
2. `form.schema` must itself be a valid JSON Schema (2020-12), so a typo such as `"reqiured"` is
   caught here.
3. Fields referenced by `uischema` scopes or `execution.parameters` that do not exist in
   `form.schema.properties` are logged as warnings but do not block the plugin.

A plugin that fails steps 1–2 is **not loaded**: it disappears from the sidebar and the
bottom-right corner shows `plugin: <name> load failure` with the offending JSON pointer (for
example `/form/schema: got string, want object`). Other plugins are unaffected.

---

## 8. Pitfall checklist

- `id` must be unique within the scanned plugin tree and may only use `a-zA-Z0-9._-`. Duplicate ids
  are last-wins with a warning; the same id in different registries is a separate namespace.
- `schemaVersion` must be `"2.0"`; the 1.0 layout (separate `schema.json` / `uischema.json` files
  referenced by path) is rejected at load time.
- There is no root `$schema` key in `plugin.json`; only the inner `form.schema` declares
  `$schema: https://json-schema.org/draft/2020-12/schema`.
- Unknown keys are rejected, so a typo like `exectuion` makes the plugin fail to load instead of
  being ignored.
- `form.uischema` uses the JSON Forms format with `scope: "#/properties/<field>"`; a scope that
  matches no property only logs a warning.
- Local pickers use `options.folderPicker` / `options.filePicker` / `options.saveFilePicker`, not
  `format`.
- Generic widgets use `options.widget`, not `options.format`.
- A `switch` emits nothing when false; use `bool-option` or `dual-switch` when an explicit false
  must be passed.
- Arrays render as a checkbox group by default; use `options.widget: select` for a multi-select
  dropdown.
- A sanitized parameter snapshot (binary values removed, passwords blank) is stored on each task
  after form validation passes; the task list's **Rerun** button restores it and reports fields the
  current form no longer accepts. Named presets live in `presets.json` inside the plugin directory:
  names are 1–64 characters and compared case-insensitively, overwriting asks first, binary values
  are stripped, only top-level password fields keep the current value on load, presets survive
  plugin updates, and they are removed with the plugin directory on uninstall.
- **Every field must live inside a Group**, even a single discriminator selector; empty groups hide
  automatically.

---

## 9. References

- [Plugin Authoring Guide](./usage.md) — full field reference, examples and troubleshooting
- [Plugin Registry Skill](./skill-registry.md) — manifest.json and generated registry.json
- [Plugin JSON Schema](../plugin.schema.json)
- [RJSF Widgets](https://rjsf-team.github.io/react-jsonschema-form/docs/usage/widgets)
