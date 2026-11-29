# Plugin Authoring Guide

**Project:** CLI Tool Center
**Version:** 1.1
**Last Updated:** 2026-11-29

---

## 1. Quick start

A minimal plugin needs:

```text
plugins/my-tool/
├── plugin.json
├── schema.json
└── my-tool.exe
```

1. Create a directory under the plugin directory; the directory name is usually the plugin ID.
2. Add `plugin.json` describing the plugin.
3. Add `schema.json` describing the form.
4. Put the executable in the same directory.
5. Reload plugins with the sidebar reload button (or restart CLI Tool Center); the plugin appears in the navigation tree.

> In this repository plugins are grouped by platform (`plugins/windows-amd64/<id>`, ...).
> The app scans the **direct subdirectories** of the configured plugin directory, so when running
> from the repository root set **Settings → Plugins → Plugin directory** to `./plugins/<platform>`
> (for example `./plugins/windows-amd64`). Release builds ship `plugins/<id>/` next to the executable,
> which the default `./plugins` resolves to.

---

## 2. plugin.json in detail

```json
{
  "$schema": "../../plugin.schema.json",
  "schemaVersion": "1.0",
  "id": "my-tool",
  "name": "My Tool",
  "name_cn": "我的工具",
  "description": "A short description",
  "description_cn": "简短描述",
  "version": "1.0.0",
  "author": "Your Name",
  "homepage": "https://github.com/you/my-tool",
  "icon": "./icon.svg",
  "navigation": {
    "group": ["Tools", "My Tool"],
    "group_cn": ["工具", "我的工具"],
    "order": 10
  },
  "form": {
    "schema": "schema.json",
    "uischema": "uischema.json"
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
  }
}
```

### 2.1 Field reference

| Field                             | Required | Description                                                                                     |
| --------------------------------- | -------- | ----------------------------------------------------------------------------------------------- |
| `id`                              | Yes      | Unique identifier, only `a-zA-Z0-9._-`                                                           |
| `name`                            | Yes      | English name                                                                                     |
| `name_cn`                         | No       | Chinese name                                                                                     |
| `description` / `description_cn`  | No       | Descriptions                                                                                     |
| `navigation.group`                | Yes      | Menu path array, supports multiple levels                                                        |
| `navigation.group_cn`             | No       | Chinese menu path                                                                                |
| `navigation.order`                | No       | Sort order, lower comes first                                                                    |
| `form.schema`                     | Yes      | Path to schema.json                                                                              |
| `form.uischema`                   | No       | Path to uischema.json                                                                            |
| `execution.target`                | Yes      | Target file path (executable, script, ...)                                                       |
| `execution.runner`                | No       | Runner type: `binary` (default, execute directly), `cmd`, `bat`, `powershell`, `sh`, `python`, `nodejs` |
| `execution.workingDirectory`      | No       | Working directory                                                                                |
| `execution.environment`           | No       | Environment variable key/value pairs                                                             |
| `execution.parameters`            | No       | Form field to CLI argument mapping                                                               |

---

## 3. schema.json in detail

CLI Tool Center uses **JSON Schema draft 2020-12** to describe forms.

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

## 4. uischema.json in detail

`uischema.json` uses the **JSON Forms** layout style; the app flattens it into an RJSF `uiSchema` at runtime.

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

**Example with `oneOf` / `dependencies`** (trimmed `schema.json`):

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

The matching `uischema.json` keeps every field inside a Group:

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

---

## 6. Complete example: file copy tool

### plugin.json

```json
{
  "$schema": "../../plugin.schema.json",
  "schemaVersion": "1.0",
  "id": "file-copy",
  "name": "File Copy",
  "name_cn": "文件拷贝",
  "description": "Copy files from source to destination",
  "description_cn": "将文件从源路径拷贝到目标路径",
  "version": "1.0.0",
  "author": "CLI Tool Center",
  "navigation": {
    "group": ["Tools", "File"],
    "group_cn": ["工具", "文件"],
    "order": 1
  },
  "form": {
    "schema": "schema.json",
    "uischema": "uischema.json"
  },
  "execution": {
    "target": "file-copy.exe",
    "runner": "binary",
    "parameters": [
      { "field": "source", "kind": "option", "flag": "--source" },
      { "field": "target", "kind": "option", "flag": "--target" },
      { "field": "overwrite", "kind": "switch", "flag": "--overwrite" }
    ]
  }
}
```

### schema.json

```json
{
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
}
```

### uischema.json

```json
{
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
```

---

## 7. Debugging tips

1. **Form does not show**: check the `form.schema` path in `plugin.json` and that `schema.json` is valid JSON.
2. **Widget has no effect**: verify `options.widget` / `options.folderPicker` in `uischema.json`, and reload plugins so the change is picked up.
3. **Arguments are wrong**: toggle **Preview** in the workspace toolbar to inspect the generated command line live.
4. **Validation fails**: make sure `schema.json` declares `$schema: https://json-schema.org/draft/2020-12/schema`.
5. **History**: after clicking Run and passing validation, the current parameters are saved to `history.json` in the plugin directory (latest 5 entries).

---

## 8. References

- [Plugin Authoring Skill](./skill.md)
- [Plugin JSON Schema](../plugins/plugin.schema.json)
- [RJSF Widgets documentation](https://rjsf-team.github.io/react-jsonschema-form/docs/usage/widgets)
- [JSON Schema 2020-12](https://json-schema.org/draft/2020-12/schema)
