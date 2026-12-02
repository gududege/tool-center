# Plugin Authoring Guide

**Project:** CLI Tool Center
**Version:** 2.0
**Last Updated:** 2026-12-03

---

## 1. Quick start

A minimal plugin needs one configuration file and an executable:

```text
plugins/my-tool/
├── plugin.json
└── my-tool.exe
```

1. Create a directory under the plugin directory; the directory name is usually the plugin ID.
2. Add `plugin.json` describing the plugin — metadata, the embedded form definition and the CLI mapping all live in this one file.
3. Put the executable in the same directory.
4. Reload plugins with the sidebar reload button (or restart CLI Tool Center); the plugin appears in the navigation tree.

> Plugins are distributed from a separate repository (`gududege/tool-center-plugins`). A checkout
> keeps platform variants under `plugins/<id>/<platform>/`, while an installed plugin has exactly one
> copy per id in its own directory. Either way the app walks the plugin directory
> **recursively** and loads every `plugin.json` it finds, so the layout in between is up to you; when
> several files declare the same id the last one scanned wins (directory order is lexical) and each
> overwrite shows a warning toast.
>
> In the app, installation goes through the **Plugins Manager** (sidebar footer): the repository
> publishes an aggregate `registry.json`, and every plugin ships a `manifest.json` with its
> per-platform files and checksums. Registries are added under **Plugins Manager → Registry** and
> fetched into `<data directory>/registry/<name>/`; installing writes `.install.json` next to
> `plugin.json` and enables update badges. A plugin copied in by hand loads the same way but has
> no registry source.

---

## 2. plugin.json in detail

```json
{
  "schemaVersion": "2.0",
  "id": "my-tool",
  "name": "My Tool",
  "name_cn": "我的工具",
  "description": "A short description",
  "description_cn": "简短描述",
  "version": "1.0.0",
  "navigation": {
    "group": ["Tools", "My Tool"],
    "group_cn": ["工具", "我的工具"]
  },
  "execution": {
    "target": "my-tool.exe",
    "runner": "binary",
    "workingDirectory": ".",
    "environment": { "LOG_LEVEL": "info" },
    "parameters": [
      { "field": "input", "kind": "option", "flag": "--input" },
      { "field": "output", "kind": "option", "flag": "--output" },
      { "field": "verbose", "kind": "switch", "flag": "--verbose" }
    ]
  },
  "form": {
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "properties": {
        "input":  { "type": "string", "title": "Input", "title_cn": "输入" },
        "output": { "type": "string", "title": "Output", "title_cn": "输出" },
        "verbose": { "type": "boolean", "title": "Verbose", "default": false }
      }
    },
    "uischema": {
      "type": "VerticalLayout",
      "elements": [
        {
          "type": "Group",
          "label": "Paths",
          "label_cn": "路径",
          "elements": [
            { "type": "Control", "scope": "#/properties/input",  "options": { "filePicker": true } },
            { "type": "Control", "scope": "#/properties/output", "options": { "saveFilePicker": true } }
          ]
        },
        {
          "type": "Group",
          "label": "Options",
          "label_cn": "选项",
          "elements": [{ "type": "Control", "scope": "#/properties/verbose" }]
        }
      ]
    }
  }
}
```

### 2.1 Field reference

| Field                             | Required | Description                                                                                     |
| --------------------------------- | -------- | ----------------------------------------------------------------------------------------------- |
| `schemaVersion`                   | Yes      | Specification version, must be `"2.0"`                                                           |
| `id`                              | Yes      | Unique identifier, only `a-zA-Z0-9._-`                                                           |
| `name`                            | Yes      | English name                                                                                     |
| `name_cn`                         | No       | Chinese name                                                                                     |
| `description` / `description_cn`  | No       | Descriptions; also the subtitle of the form header                                              |
| `version`                         | No       | Plugin version, SemVer recommended                                                               |
| `navigation.group`                | Yes      | Menu path array, supports multiple levels                                                        |
| `navigation.group_cn`             | No       | Chinese menu path                                                                                |
| `form`                            | No       | Inline form definition; omit it for a plugin that takes no parameters                            |
| `form.schema`                     | Yes*     | The field schema as an **object** (see §3). *Required when `form` is present                     |
| `form.uischema`                   | No       | The layout as an **object** (see §4); when omitted, fields render in `properties` order           |
| `execution.target`                | Yes      | Target file path (executable, script, ...)                                                       |
| `execution.runner`                | No       | Runner type: `binary` (default, execute directly), `cmd`, `bat`, `powershell`, `sh`, `python`, `nodejs` |
| `execution.workingDirectory`      | No       | Working directory; empty inherits the app's working directory, and relative values resolve there (not against the plugin directory) |
| `execution.environment`           | No       | Environment variable key/value pairs                                                             |
| `execution.parameters`            | No       | Form field to CLI argument mapping                                                               |

### 2.2 What changed in 2.0

The form definition used to live in two sibling files (`schema.json`, `uischema.json`) referenced by path. In 2.0 both are **embedded objects** inside `plugin.json`, and the old layout is rejected at load time — see §7.

The root `$schema` key is gone as well: `plugin.json` is validated against the meta-schema bundled in the binary, and unknown keys are rejected.

The manifest is also trimmed: `author`, `homepage`, `icon`, `output`, `capabilities` and `navigation.order` were removed because nothing in the UI or execution path used them (the sidebar sorts by name). The top-level `name` / `description` is the single source for the form header — do **not** repeat `title` / `description` at the root of `form.schema`, or the form renders a second heading and subtitle.

Canonical key order is `schemaVersion`, `id`, `name`, `name_cn`, `description`, `description_cn`, `version`, `navigation`, `execution`, `form` — `execution` comes before `form`. Inside `form.schema`, keep the `$schema` dialect declaration and the root `"type": "object"`.

---

## 3. form.schema in detail

CLI Tool Center uses **JSON Schema draft 2020-12** to describe forms. Include the dialect declaration so editors and validators agree; the loader compiles the object as a JSON Schema whether or not `$schema` is present:

> The root object describes **fields only**. The form title and subtitle come from the top-level `name` / `description`; a root-level `title` / `description` here would make RJSF render a second heading and subtitle, so leave them out.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["host", "port"],
  "properties": {
    "host": {
      "type": "string",
      "title": "Host",
      "title_cn": "主机",
      "description": "Target host",
      "description_cn": "目标主机"
    },
    "port": {
      "type": "integer",
      "title": "Port",
      "minimum": 1,
      "maximum": 65535,
      "default": 80
    }
  }
}
```

### 3.1 Localization

- `title_cn`: Chinese title
- `description_cn`: Chinese description
- `anyOf` / `oneOf` items may also provide `title_cn`

Localized values apply when the UI language is Chinese; otherwise the English fields are used.

### 3.2 Field types and default widgets

| Schema Type            | Default widget      |
| ---------------------- | ------------------- |
| `string`               | Text input          |
| `string` + `enum`      | Dropdown            |
| `integer` / `number`   | Number input        |
| `boolean`              | Checkbox            |
| `array` + `enum` items | Checkbox group      |
| `object`               | Nested object card  |

### 3.3 Common formats

```json
{
  "emailField": { "type": "string", "format": "email" },
  "urlField": { "type": "string", "format": "uri" },
  "dateField": { "type": "string", "format": "date" },
  "dateTimeField": { "type": "string", "format": "date-time" },
  "timeField": { "type": "string", "format": "time" },
  "colorField": { "type": "string", "format": "color" },
  "passwordField": { "type": "string", "format": "password" }
}
```

---

## 4. form.uischema in detail

`form.uischema` uses the **JSON Forms** layout style; the app flattens it into an RJSF `uiSchema` at runtime.

### 4.1 Basic structure

```json
{
  "type": "VerticalLayout",
  "elements": [
    {
      "type": "Group",
      "label": "Basic",
      "label_cn": "基础",
      "elements": [
        { "type": "Control", "scope": "#/properties/host" },
        { "type": "Control", "scope": "#/properties/port" }
      ]
    }
  ]
}
```

### 4.2 Layout elements

| Element                       | Description                                          |
| ----------------------------- | ---------------------------------------------------- |
| `VerticalLayout`              | Stack child elements vertically                      |
| `HorizontalLayout`            | Lay child elements out horizontally                  |
| `Group`                       | Bordered card grouping                               |
| `Categorization` / `Category` | Group container                                      |
| `Control`                     | Single field, scope is `#/properties/<field>`        |

### 4.3 Control options

```json
{
  "type": "Control",
  "scope": "#/properties/indir",
  "options": { "folderPicker": true }
}
```

| Option           | Value                                                           | Description        |
| ---------------- | --------------------------------------------------------------- | ------------------ |
| `folderPicker`   | `true`                                                          | Directory picker   |
| `filePicker`     | `true`                                                          | File picker        |
| `saveFilePicker` | `true`                                                          | Save-file picker   |
| `widget`         | `"radio"`, `"select"`, `"textarea"`, `"range"`, `"hidden"`, ... | RJSF widget name   |
| `inputType`      | `"password"`, `"number"`, ...                                   | HTML input type    |

### 4.4 Supported widgets

**RJSF / shadcn built-in:**

| Widget     | Applicable types                    | Description         |
| ---------- | ----------------------------------- | ------------------- |
| `checkbox` | boolean                             | Checkbox (default)  |
| `radio`    | boolean / enum string               | Radio group         |
| `select`   | boolean / enum string / enum array  | Dropdown            |
| `textarea` | string                              | Multi-line text     |
| `hidden`   | string / number / integer / boolean | Hidden field        |
| `range`    | number / integer                    | Slider              |
| `updown`   | number / integer                    | Number stepper      |
| `color`    | string                              | Color picker        |
| `password` | string                              | Password input      |

**Local custom widgets:**

| Widget           | Description            |
| ---------------- | ---------------------- |
| `folderPicker`   | Directory dialog       |
| `filePicker`     | File dialog            |
| `saveFilePicker` | Save-file dialog       |

### 4.5 Complete widget example

```json
{
  "type": "VerticalLayout",
  "elements": [
    {
      "type": "Group",
      "label": "Inputs",
      "label_cn": "输入",
      "elements": [
        { "type": "Control", "scope": "#/properties/text" },
        {
          "type": "Control",
          "scope": "#/properties/notes",
          "options": { "widget": "textarea" }
        },
        {
          "type": "Control",
          "scope": "#/properties/secret",
          "options": { "inputType": "password" }
        }
      ]
    },
    {
      "type": "Group",
      "label": "Pickers",
      "label_cn": "选择器",
      "elements": [
        {
          "type": "Control",
          "scope": "#/properties/indir",
          "options": { "folderPicker": true }
        },
        {
          "type": "Control",
          "scope": "#/properties/infile",
          "options": { "filePicker": true }
        },
        {
          "type": "Control",
          "scope": "#/properties/outfile",
          "options": { "saveFilePicker": true }
        }
      ]
    },
    {
      "type": "Group",
      "label": "Choices",
      "label_cn": "选项",
      "elements": [
        {
          "type": "Control",
          "scope": "#/properties/mode",
          "options": { "widget": "radio" }
        },
        {
          "type": "Control",
          "scope": "#/properties/tags",
          "options": { "widget": "select" }
        }
      ]
    }
  ]
}
```

---

### 4.6 Group wrapping rules

`BorderedObjectFieldTemplate` renders **groups first, then any remaining fields**:

```text
┌─ Group ───────────────────┐
│   field-a, field-b, ...   │  ← in the order declared in the Group list
└───────────────────────────┘
┌─ Group ───────────────────┐
│   field-c, ...            │
└───────────────────────────┘
┌─ 🔻 Fields outside any Group ─┐
│   field-x                     │  ← pushed to the end
└───────────────────────────────┘
```

**Every field must therefore live inside at least one Group**, including single-field cases
such as a discriminator selector; otherwise it renders after all groups and breaks the intended order.

**Empty groups hide automatically**: when `oneOf` / `dependencies` / `if-then` conditions remove
all fields of a group in the current branch, the group container is not rendered (no empty frame).

**Recommended grouping:**

- Group by business meaning (e.g. `Target Configuration`, `Metadata`).
- Give conditional fields their own group (e.g. `Payload (Bundle Mode)`, only populated when `mode=bundle`).
- Wrap single fields in a Group too; the label acts as a hint (e.g. `Command`).

**Example with `oneOf` / `dependencies`** (trimmed `form.schema`):

```json
{
  "properties": {
    "command": { "type": "string", "enum": ["build", "inspect"], "default": "build" }
  },
  "dependencies": {
    "command": {
      "oneOf": [
        {
          "properties": {
            "command": { "enum": ["build"] },
            "output": { "type": "string" },
            "entry":  { "type": "string" }
          }
        },
        {
          "properties": {
            "command": { "enum": ["inspect"] },
            "bundlePath": { "type": "string" }
          }
        }
      ]
    }
  }
}
```

The matching `form.uischema` keeps every field inside a Group:

```json
{
  "type": "VerticalLayout",
  "elements": [
    {
      "type": "Group",
      "label": "Command",
      "elements": [
        { "type": "Control", "scope": "#/properties/command" }
      ]
    },
    {
      "type": "Group",
      "label": "Build Configuration",
      "elements": [
        { "type": "Control", "scope": "#/properties/output", "options": { "saveFilePicker": true } },
        { "type": "Control", "scope": "#/properties/entry",  "options": { "filePicker": true } }
      ]
    },
    {
      "type": "Group",
      "label": "Inspect",
      "elements": [
        { "type": "Control", "scope": "#/properties/bundlePath", "options": { "filePicker": true } }
      ]
    }
  ]
}
```

With `build` selected only Command + Build Configuration show; with `inspect` only Command + Inspect show. Empty groups are not rendered.

---

## 5. Parameter mapping

`execution.parameters` defines how form data becomes CLI arguments.

### 5.1 Parameter kinds

| Kind             | Field value  | Output         |
| ---------------- | ------------ | -------------- |
| `argument`       | `"value"`    | `value`        |
| `argument-array` | `["a", "b"]` | `a b`          |
| `option`         | `"value"`    | `--flag value` |
| `switch`         | `true`       | `--flag`       |
| `switch`         | `false`      | (nothing)      |
| `bool-option`    | `true`       | `--flag true`  |
| `bool-option`    | `false`      | `--flag false` |
| `dual-switch`    | `true`       | `--trueFlag`   |
| `dual-switch`    | `false`      | `--falseFlag`  |

### 5.2 option-array styles

```json
{ "field": "tags", "kind": "option-array", "flag": "--tag", "style": "repeat" }
```

Output:

```bash
--tag a --tag b --tag c
```

```json
{
  "field": "tags",
  "kind": "option-array",
  "flag": "--tags",
  "style": "join",
  "separator": ","
}
```

Output:

```bash
--tags a,b,c
```

```json
{
  "field": "tags",
  "kind": "option-array",
  "flag": "--tags",
  "style": "equals",
  "separator": ","
}
```

Output:

```bash
--tags=a,b,c
```

### 5.3 Defaults and fallbacks

- `style` defaults to `repeat`; `separator` defaults to `,` for the `join` / `equals` styles.
- Always set `flag` for `option`, `option-array`, `switch` and `bool-option`. The schema does not
  require it, but a missing flag makes the backend emit an empty argument.
- `defaultValue` is a **backend fallback** used when the form field is absent from the submitted
  data. It is not rendered in the form and is not applied by the command Preview; use the schema
  `default` for a visible default.

---

## 6. Complete example: file copy tool

### plugin.json

```json
{
  "schemaVersion": "2.0",
  "id": "file-copy",
  "name": "File Copy",
  "name_cn": "文件拷贝",
  "description": "Copy files from source to destination",
  "description_cn": "将文件从源路径拷贝到目标路径",
  "version": "1.0.0",
  "navigation": {
    "group": ["Tools", "File"],
    "group_cn": ["工具", "文件"]
  },
  "execution": {
    "target": "file-copy.exe",
    "runner": "binary",
    "parameters": [
      { "field": "source", "kind": "option", "flag": "--source" },
      { "field": "target", "kind": "option", "flag": "--target" },
      { "field": "overwrite", "kind": "switch", "flag": "--overwrite" }
    ]
  },
  "form": {
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "required": ["source", "target"],
      "properties": {
        "source": {
          "type": "string",
          "title": "Source File",
          "title_cn": "源文件"
        },
        "target": {
          "type": "string",
          "title": "Target Directory",
          "title_cn": "目标目录"
        },
        "overwrite": {
          "type": "boolean",
          "title": "Overwrite existing files",
          "title_cn": "覆盖已存在文件",
          "default": false
        }
      }
    },
    "uischema": {
      "type": "VerticalLayout",
      "elements": [
        {
          "type": "Group",
          "label": "Paths",
          "label_cn": "路径",
          "elements": [
            {
              "type": "Control",
              "scope": "#/properties/source",
              "options": { "filePicker": true }
            },
            {
              "type": "Control",
              "scope": "#/properties/target",
              "options": { "folderPicker": true }
            }
          ]
        },
        {
          "type": "Group",
          "label": "Options",
          "label_cn": "选项",
          "elements": [{ "type": "Control", "scope": "#/properties/overwrite" }]
        }
      ]
    }
  }
}
```

---

## 7. Load-time validation and debugging tips

Every `plugin.json` is checked when plugins are scanned (startup and every sidebar reload):

1. It must be valid JSON and satisfy `plugin.schema.json` — required keys present, `schemaVersion` exactly `"2.0"`, no unknown keys, `form.schema` / `form.uischema` **objects** rather than paths.
2. `form.schema` must itself be a valid JSON Schema (2020-12), so a typo such as `"reqiured"` is caught here.
3. Fields referenced by `uischema` scopes or `execution.parameters` that do not exist in `form.schema.properties` are logged as warnings but do not block the plugin.

A plugin that fails steps 1–2 is **not loaded**: it disappears from the sidebar and the bottom-right corner shows `plugin: <name> load failure` with the offending JSON pointer (for example `/form/schema: got string, want object`). Hovering pauses the toast, the ✕ closes it, and it disappears on its own after 10 seconds. Other plugins are unaffected.

Common causes:

| Symptom | Cause |
| ------- | ----- |
| `value must be '2.0'` | The plugin still uses the 1.0 layout |
| `/form/schema: got string, want object` | Form still points at `schema.json`; embed the object instead |
| `additional properties 'exectuion' not allowed` | Typo in a top-level key |
| `additional properties 'order' not allowed` | The plugin still uses the removed `navigation.order` (likewise `author`, `homepage`, `icon`, `output`, `capabilities`) |
| `form.schema is not a valid JSON Schema: …` | Invalid keyword inside the field schema |
| Plugin loads but a field never shows | Check the `#/properties/<field>` scope and that the field is inside a Group |

Other tips:

1. **Widget has no effect**: verify `options.widget` / `options.folderPicker` in `form.uischema`, and reload plugins so the change is picked up.
2. **Arguments are wrong**: toggle **Preview** in the form's action bar (below the fields) to inspect the generated command line live.
3. **Presets and rerun**: after clicking Run and passing validation, a sanitized parameter snapshot is stored on the task itself (binary values removed, passwords blank), so the task list can offer **Rerun**. Named presets are saved to `presets.json` in the plugin directory (names 1–64 characters, compared case-insensitively; overwriting asks first); they are shared by every tab of that plugin, survive plugin updates, and are removed with the plugin directory on uninstall. Password fields are stored blank and only top-level password fields keep the current value when loaded. Export/preset/rerun sanitization treats a field as a password when it uses `format: "password"`, sets `x-password: true`, or has a name matching `password|secret|token`; a value is treated as binary when it uses `format: "data-url"`, `contentEncoding: "base64"`, `contentMediaType`, or is a `data:` string longer than 256 characters.

---

## 8. Packaging and registry

The application installs plugins from an aggregate `registry.json`; each entry points at a
`manifest.json` snapshot. Both files are generated by the plugin repository's CI and validated
when a registry is added. The full repository workflow — one manifest per plugin, checksum refresh
and `registry.json` generation — is in [Plugin Registry Skill](./skill-registry.md).

`manifest.json` (`schemaVersion` exactly `"1.0"`):

```json
{
  "schemaVersion": "1.0",
  "id": "my-tool",
  "version": "1.0.0",
  "artifacts": [
    {
      "platforms": ["windows/amd64", "linux/amd64", "darwin/arm64"],
      "files": {
        "plugin.json": { "url": "plugin.json", "sha256": "<64 hex chars>" },
        "my-tool": { "url": "my-tool", "sha256": "<64 hex chars>" }
      }
    }
  ]
}
```

- `platforms` uses `goos/goarch` tokens (for example `windows/amd64`) or `any`; it is not the
  `windows-amd64` directory name used in the plugin repository checkout.
- File keys are relative install paths inside the plugin directory and must not escape it; every
  file needs a `url` and a 64-character hex `sha256`. The installer verifies each hash and stages
  the files before replacing the installed copy.

`registry.json` (`schemaVersion` exactly `1`):

```json
{
  "schemaVersion": 1,
  "generatedAt": "2026-12-03T00:00:00Z",
  "plugins": [
    {
      "id": "my-tool",
      "name": "My Tool",
      "description": "Optional",
      "group": ["Tools"],
      "version": "1.0.0",
      "platforms": ["any"],
      "manifest": "plugins/my-tool/manifest.json"
    }
  ]
}
```

- `id` must match `a-zA-Z0-9._-`, be unique inside one registry, and equal the manifest `id`.
- `version` must equal the manifest `version`.
- `manifest` points at a manifest in the registry snapshot. After a registry is added, the file
  is rewritten to the local snapshot path; remote or absolute manifest paths make the entry
  outdated and it must be re-added.
- The whole registry is rejected if an id repeats, a manifest is missing/invalid, or the
  id/version disagree; the previous snapshot is kept.

---

## 9. References

- [Plugin Authoring Skill](./skill-plugin.md) — `plugin.json`
- [Plugin Registry Skill](./skill-registry.md) — `manifest.json` and `registry.json`
- [Plugin Repository](https://github.com/gududege/tool-center-plugins)
- [Plugin JSON Schema](../plugin.schema.json)
- [RJSF Widgets documentation](https://rjsf-team.github.io/react-jsonschema-form/docs/usage/widgets)
- [JSON Schema 2020-12](https://json-schema.org/draft/2020-12/schema)
