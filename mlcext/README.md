# mlcext — checker for the MLC Markdown Extension

> [!IMPORTANT]
> The MLC Markdown Extension is **not standard Markdown**. It is a form
> extension for Markdown documents (SOPs, forms, reports) that the MLC PDF
> toolkit turns into fillable PDFs. See
> [docs/MLC-EXTENSIONS.md](../docs/MLC-EXTENSIONS.md).

A small, standalone Go module with its own `go.mod`. Every tool that handles
these documents uses it — MarkSafe, and hosts such as the MLC Sensor Monitor —
so there is exactly one implementation of these rules.

```go
import "github.com/mlechner911/mdviewer/mlcext"

if mlcext.Detect(md) {
    for _, d := range mlcext.Check(md, mlcext.Options{RequireHeader: true}) {
        fmt.Printf("%d:%d %s %s: %s\n", d.Line, d.Col, d.Severity, d.Code, d.Message)
    }
}
```

| Function | What it does |
| --- | --- |
| `Check` | All findings, with line, column, severity, a stable code, the values of the sentence (`Params`) and an English message |
| `Codes` | Every sentence `Check` can report: code, variant, params and the English sentence with `{param}`, for hosts with other languages |
| `locale/de`: `Text`, `FieldErrorText`, `Diagnostics`, `Message` | The German sentence of a finding (subpackage `mlcext/locale/de`) |
| `Detect` | Whether a document uses the extension (plain Markdown gets no findings) |
| `ExtractFields` | The form fields `[@…]`, ported from mlcmd2pdf `src/form.rs` with its tests |
| `DocumentMeta` | Id, version, title and kind: front matter (`doc_id`, `version`, `title`) first, the legacy header lines as a fallback |
| `ParseFrontMatter`, `ParseHeader` | Front matter, and the legacy header lines (`**Dokumenten-ID:**`, `**Version:**`) |
| `ExpandVariables`, `Variables` | `{{doc_id}}`, `{{version}}`, `{{title}}` replaced with the front matter values (not in code) |
| `SplitSignature` | The Sensor Monitor's signature in both forms (comment at the end, old block in front) and the signed content, byte for byte |
| `LayoutYAML` | Layout file for `mlcdoc md-to-pdf --layout`: title, page header with kind, id and version, watermark, organization and logo from the caller |
| `SuggestFileName` | `INFO-QM-001.md`, for exports with the version: `INFO-QM-001_v1.0.pdf` |
| `EventKinds`, `PrefillFields`, `FrontMatterKeys` | The shared lists; change them here first |
| `HeadingSlug` | Heading anchors exactly like GitHub and mlcmd2pdf |
| `Analyze` | Everything an editor needs: findings, field and hint positions, lists |
| `PDFHTML`, `Options.PDF`, `AnalyzeWith` | HTML on the way to the PDF: Markdown where it has a form, else text or left out; `Options.PDF` adds the editor's notes (`html-pdf-*`), also outside the extension |
| `FieldSchema`, `ParseFieldSchema`, `LoadSchemas`, `DocumentSchema`, `AnalyzeWithSchemas` | Schemas for field names with a dot (format: `mlc-field-schema.schema.json`); `Options.Schemas` finds one by its ID, never over the network |
| `LoadTemplates`, `TemplateInfo.Render`, `SuggestRefNo` | Templates as data: schema (`*.json`, see `mlc-template.schema.json`) + Markdown body; built-in starting set, overridable from a folder |
| `FormSchema`, `FormLayout` | Fields of a form for an input mask: label, section, group, for a check box the question before the first box of its line (`Question`); the layout adds the text in between |
| `SignatureFlow`, `IsSignatureFlowNode` | The signing flow from `signatures:` in the front matter (who signs, after whom, what must be filled in, four eyes); `Check` validates it. mlcdoc's printed signature lines under the same key stay mlcdoc's |
| `ImageSize`, `ParseImageSize`, `SplitImageAlt`, `ImageAlt` | Image size after `\|` in the alt text (`200`, `200x100`, `50%`); `Check` warns about one it cannot read (`image-size`, in every document) |
| `StoredText` | The text as it is rendered: signature removed, variables replaced, upload front matter removed |
| `mlcdoc.New`, `Client.RenderPDF`, `Client.RenderPages` | PDF and page images from the external `mlcdoc` binary (subpackage `mlcext/mlcdoc`): version check, front matter preparation (`mlcdoc.Prepare`), typed `RenderError` with line |

Severity: **error** means mlcdoc cannot render the document or a host such as
the Sensor Monitor rejects it; **warning** means it is accepted but probably not intended;
**info** marks intended behavior, such as a field filled from an event.

## Findings in other languages

> [!IMPORTANT]
> **Since v0.23.0 `Message` is English** (it was German). A program that
> shows `Message` to German readers takes the sentence from
> `mlcext/locale/de` instead: `de.Text(d)`, or `de.Diagnostics(ds)` for a
> whole list. The wording is the one `Message` had before.

`Message` is the fallback for every program without texts of its own: logs,
the command line, error reports. German ships with the module, so that
MarkSafe and the Sensor Monitor show the same wording. A host with other
languages builds the sentence from `Code` and `Params`:

```go
import "github.com/mlechner911/mdviewer/mlcext/locale/de"

d.Code     // "field-duplicate"
d.Params   // {"field": "ort", "first_line": "12"}
d.Message  // "Field name `ort` appears twice (first in line 12): …"
de.Text(d) // "Feldname `ort` kommt zweimal vor (zuerst Zeile 12): …"
```

- **Values are raw:** field names, lines, keys; a list (allowed keys, event
  kinds) is text with commas, so `Params` stays flat.
- **`variant`** tells the sentences of one code apart (`header-conflict`:
  `doc_id`, `version`). The key of a sentence is `Code` plus `variant`.
- **`detail`** is a technical text that is not translated, such as the YAML
  reader's error.
- **`Codes()`** lists every sentence with its params and the English sentence
  as a model (`{param}` is a value, every other brace is text);
  `de.Message(code, variant)` is the German one. Test against it that the
  host has a text for every entry which names only these params: a new code
  then shows when the module version is raised.
- A few sentences show a value in another form than the raw one (a field
  kind as "a text field", "ein Textfeld"): `field-duplicate-conflict` with
  the variants `kind` and `pattern`, `pdf-field-glyph-missing`.
- Field errors of `ExtractFields` carry the same `Params`
  (`de.FieldErrorText`).
- `de.Text` keeps the English `Message` for a code it does not know.

The lists follow the same rule: `PrefillField.Name` is the stable key of a
prefill field, `Label` its German description.

Shared test cases: `testdata/fields.json` (form fields), `testdata/meta.json`
(variables, signature, rendered text) and `testdata/imagesize.json` are run by the TypeScript renderer
(`packages/mlc-markdown`) as well; regenerate with `go test -run
'TestFieldVectors|TestMetaVectors' -update` after a deliberate change.

`testdata/codes/` holds documents that produce every sentence of `Codes()`; a
new finding needs one there, or `TestCodes` fails. It also needs its German
sentence in `locale/de/sentences.go`, with the same values, or
`TestSentences` fails.

Tests: `go test ./...`. `MLCEXT_SEEDS=<dir> go test ./...` additionally
checks every `.md` file in `<dir>`, for example a host's template seeds, which must all be free of errors.

## Templates

A template is a schema plus a body, both in one folder:

```json
{
  "$schema": "https://raw.githubusercontent.com/mlechner911/mdviewer/main/mlcext/mlc-template.schema.json",
  "name": "Formblatt CAPA",
  "body": "formblatt-capa.md",
  "category": "mlc",
  "file": "{{doc_id}}.md",
  "fields": [
    { "id": "title",       "label": "Titel",         "type": "text",  "required": true, "target": "frontmatter" },
    { "id": "bereich",     "label": "Bereich",       "type": "text",  "default": "QM" },
    { "id": "doc_id",      "label": "Dokumenten-ID", "type": "refno", "prefix": "FB", "area": "bereich", "required": true, "target": "frontmatter" },
    { "id": "version",     "label": "Version",       "type": "text",  "default": "1.0", "required": true, "target": "frontmatter" },
    { "id": "event_kinds", "label": "Gilt bei",      "type": "multiselect", "options": "event_kinds", "target": "frontmatter" }
  ]
}
```

Fields with `"target": "frontmatter"` go into the front matter under their
id; for MLC templates (`"category": "mlc"`) only the keys of
`FrontMatterKeys` are allowed there, and `doc_id`, `version`, `title` must
be such fields. The body uses `{{doc_id}}`, `{{version}}`, `{{title}}`:
document variables that stay in the file (`# {{title}}`). Other
placeholders (here `{{bereich}}`) are replaced when the document is created.
A template in the old form (`kennung`, `titel`, header line in the text)
still renders and gets a warning in `TemplateInfo.Warnings`.

`SeedTemplates(dir)` copies the built-in templates (MLC and general:
README, CHANGELOG, empty document, minutes) into a user folder once, keeping
the user's changes on later calls; load it with `LoadTemplatesFrom(false,
dir, …)`.

Field types: `text`, `multiline`, `number` (`min`, `max`, `step`), `date`
(`format` TT.MM.JJJJ or JJJJ-MM-TT), `time` (also `hour`), `select`,
`multiselect`, `refno`, `docref` (other documents, filled with
`TemplateInfo.WithDocuments`). Placeholders in the body and in `file`:
`{{id}}`, `{{id|yaml}}` (YAML-safe), `{{id|list}}` (YAML list),
`{{id|ref}}` (docref: "ID (Titel)"). `LoadTemplates`
reports problems per template (unknown type, missing body, placeholder
without a field …); such a template cannot be rendered.
