package mlcext

// The catalog: every sentence of the checker, English, with "{param}" for its
// values. A new finding starts here and gets its German sentence in
// locale/de; Codes() publishes the list, and the test in codes_test.go fails
// for an entry no document of testdata/codes produces.

// imageSizeEnd is what the editor adds to an image size that cannot be read.
const imageSizeEnd = "; the image is shown in its own size."

// Header and variables.
var (
	cHeaderIDMissing       = def("header-id-missing", "", "", "Identifier missing: write `doc_id` into the front matter (e.g. `doc_id: SOP-QM-001`); otherwise it has to be entered on upload.")
	cHeaderIDPrefix        = def("header-id-prefix", "", "id", "Identifier \"{id}\": unknown prefix; expected SOP-, VA-, FB- or INFO-.")
	cHeaderVersionMissing  = def("header-version-missing", "", "", "Version missing: write `version` into the front matter (e.g. `version: \"1.0\"`); otherwise it has to be entered on upload.")
	cHeaderValidFrom       = def("header-valid-from", "", "", "“Valid from” does not belong in the document: the approval in the Sensor Monitor sets it.")
	cHeaderInBody          = def("header-in-body", "", "", "Identifier and version belong in the front matter (`doc_id`, `version`); the header line in the text is the old form.")
	cHeaderConflictID      = def("header-conflict", "doc_id", "frontmatter header", "Identifier contradicts itself: front matter `{frontmatter}`, header line `{header}`.")
	cHeaderConflictVersion = def("header-conflict", "version", "frontmatter header", "Version contradicts itself: front matter `{frontmatter}`, header line `{header}`.")
	cSigned                = def("signed", "plain", "", "The document is signed; changing it invalidates the signature (new version).")
	cSignedBy              = def("signed", "by", "by", "The document is signed by {by}; changing it invalidates the signature (new version).")
	cSignedAt              = def("signed", "at", "at", "The document is signed on {at}; changing it invalidates the signature (new version).")
	cSignedByAt            = def("signed", "by-at", "by at", "The document is signed by {by} on {at}; changing it invalidates the signature (new version).")
	cPlaceholderOpen       = def("placeholder-open", "", "name", "Placeholder `{{{name}}}` is still open: replace it with your organisation's value before approval (profile › adapt).")
	cVariableEmpty         = def("variable-empty", "", "name", "`{{{name}}}` has no value: `{name}` is missing from the front matter.")
	cTemplatePlaceholder   = def("template-placeholder-left", "", "name", "Placeholder `{{{name}}}` of the template was not replaced on creation.")
	cUnknownVariable       = def("unknown-variable", "", "name", "Unknown variable `{{{name}}}`; allowed are {{doc_id}}, {{version}} and {{title}}.")
	cHintUnclosed          = def("hint-unclosed", "", "marker", "Hint `{marker}` without a closing `-->`: the rest of the document disappears.")
)

// Front matter.
var (
	cFrontMatterUnclosed      = def("frontmatter-unclosed", "", "", "Front matter without a closing `---`: the block is read as text.")
	cFrontMatterYAML          = def("frontmatter-yaml", "syntax", "detail", "Front matter is not valid YAML: {detail}")
	cFrontMatterNotMapping    = def("frontmatter-yaml", "not-mapping", "", "Front matter must consist of `key: value` lines.")
	cFrontMatterNotScalar     = def("frontmatter-yaml", "not-scalar", "key", "`{key}` must be a single value.")
	cServerOwnedWatermark     = def("frontmatter-server-owned", "watermark", "", "`watermark` does not belong in the document: the Sensor Monitor sets the watermark when printing according to the state of the version, MarkSafe according to its setting.")
	cServerOwnedApproval      = def("frontmatter-server-owned", "approval", "key", "`{key}` does not belong in the document: validity, review date and status are set by the approval in the Sensor Monitor.")
	cFrontMatterUnknownKey    = def("frontmatter-unknown-key", "", "key allowed", "Unknown key `{key}`; allowed are {allowed}.")
	cEventKindsNotList        = def("frontmatter-event-kinds", "", "", "`event_kinds` must be a list, e.g. `[OUT_OF_RANGE, NO_DATA]`.")
	cEventKindUnknown         = def("frontmatter-event-kind", "", "kind known", "Unknown event type `{kind}`; known are {known}.")
	cMetaNotMapping           = def("frontmatter-meta", "", "", "`meta` must be a block of `key: value` lines.")
	cMetaSchemaUnknown        = def("frontmatter-meta-schema", "", "schema known", "Unknown `meta.schema` `{schema}`; known is {known}.")
	cAttachmentKind           = def("frontmatter-attachment-kind", "", "value reserved", "`attachment_kind` is a code of 1 to 8 capital letters or digits (e.g. `CAPA`, `SB`), not `{value}`; `{reserved}` is reserved for “Other”.")
	cAttachmentKindID         = def("frontmatter-attachment-kind-id", "", "", "A kind of attachment needs an identifier (`doc_id`): the code belongs to exactly one template.")
	cAttachmentOnce           = def("frontmatter-attachment-once", "", "", "`attachment_once` is `true` (once per event or device, e.g. a form) or `false`.")
	cAttachmentOnceAlone      = def("frontmatter-attachment-once-alone", "", "", "`attachment_once` only works together with `attachment_kind`.")
	cSchemaID                 = def("frontmatter-schema", "id", "id", "Schema identifier \"{id}\": expected is an https address ending with the version (…/v1).")
	cSchemaNoFields           = def("frontmatter-schema", "no-fields", "", "The schema has no `fields`.")
	cSchemaPropertyName       = def("frontmatter-schema", "property-name", "name", "Schema property \"{name}\": expected are lowercase words with a dot such as `probe.name`.")
	cSchemaPropertyType       = def("frontmatter-schema", "property-type", "name type known", "Schema property `{name}`: unknown type \"{type}\"; known are {known}.")
	cSchemaPropertyPrefix     = def("frontmatter-schema", "property-prefix", "name other", "Schema properties `{name}` and `{other}`: a name cannot be a field and a level of another at the same time.")
	cSchemaLegacy             = def("frontmatter-schema", "legacy", "name property", "Schema, `legacy`: `{name}` refers to the unknown property `{property}`.")
	cSchemaUnreadable         = def("frontmatter-schema", "unreadable", "detail", "The schema in the document cannot be read: {detail}")
	cSchemaForm               = def("frontmatter-schema", "form", "", "`schema` is an https address or a block with `fields`.")
	cSchemaUnknown            = def("schema-unknown", "", "schema", "Schema `{schema}` is not known here; the fields with a dot are not checked.")
	cProfileYAML              = def("profile-yaml", "", "", "`profile` must be a block of `key: value` lines: purpose, appears, adapt, keep, orientation.")
	cProfilePurposeEmpty      = def("profile-purpose", "empty", "", "`profile.purpose` is a sentence: what the template is for.")
	cProfilePurposeMissing    = def("profile-purpose", "missing", "", "`profile.purpose` is missing: a profile first says what the template is for.")
	cProfileAppears           = def("profile-appears", "", "", "`profile.appears` is a sentence: when and where the template appears.")
	cProfileOrientation       = def("profile-orientation", "", "", "`profile.orientation` is a list of the works the template is based on.")
	cProfileList              = def("profile-list", "", "key", "`profile.{key}` is a list of entries with `name` and `note`.")
	cProfileItem              = def("profile-item", "", "key", "An entry in `profile.{key}` needs `name` and `note`.")
	cProfileItemNote          = def("profile-item-note", "", "name key", "`{name}` in `profile.{key}` without `note`: whoever adopts the template needs the explanation.")
	cProfilePlaceholderName   = def("profile-placeholder-name", "", "name", "Placeholder `{name}`: only lowercase letters, digits and `_`, starting with a letter; not doc_id, version or title.")
	cProfilePlaceholderTwice  = def("profile-placeholder-twice", "", "name", "Placeholder `{name}` appears twice in `profile.adapt`.")
	cProfileUnknownKey        = def("profile-unknown-key", "", "key allowed", "Unknown key `profile.{key}`; allowed are {allowed}.")
	cProfilePlaceholderUnused = def("profile-placeholder-unused", "", "name", "Placeholder `{name}` is in `profile.adapt`, but not as `{{{name}}}` in the text.")
)

// Signature flow.
var (
	cSignaturesNotList    = def("signatures-yaml", "not-list", "", "`signatures` must be a list of steps (`- field: sig_…`).")
	cSignaturesStep       = def("signatures-yaml", "step-not-mapping", "", "A step in `signatures` is a block of `key: value` lines (`field`, `who`, …).")
	cSignaturesUnreadable = def("signatures-yaml", "unreadable", "detail", "`signatures` cannot be read: {detail}")
	cSignaturesUnknownKey = def("signatures-unknown-key", "", "key allowed", "Unknown key `{key}` in a step; allowed are {allowed}.")
	cSignaturesNoField    = def("signatures-field", "missing", "", "Step without `field`: which signature field is given here?")
	cSignaturesField      = def("signatures-field", "unknown", "field", "`{field}` is not a named signature field of the form (`[@#{field} Signature: …]`).")
	cSignaturesDuplicate  = def("signatures-duplicate", "", "field", "`{field}` appears twice in the flow.")
	cSignaturesWho        = def("signatures-who", "", "field", "Step `{field}`: `who` is missing — who signs here?")
	cSignaturesRef        = def("signatures-ref", "", "field ref", "Step `{field}` refers to `{ref}` — not another step of the flow.")
	cSignaturesRequires   = def("signatures-requires", "", "field requires", "Step `{field}` requires `{requires}` — not a field of the form that is filled in.")
	cSignaturesLoop       = def("signatures-loop", "", "field", "Step `{field}` never gets its turn: loop in `after`.")
	cSignaturesMissing    = def("signatures-missing", "", "field", "Signature field `{field}` has no step in `signatures`.")
)

// Form fields.
var (
	cFieldInHeading       = def("field-in-heading", "", "", "Form fields are not allowed in headings (the table of contents would repeat them).")
	cFieldUnclosed        = def("field-unclosed", "", "", "`[@` without a closing `]`.")
	cFieldBlankLine       = def("field-blank-line", "", "", "The field runs across a blank line; close it with `]` first.")
	cFieldChoice          = def("field-choice", "", "", "Choice lists (`[@Yes|No]`) do not exist yet; `\\|` writes a `|` in the value.")
	cFieldName            = def("field-name", "", "field", "Field name \"{field}\": letters, digits, `-` and `_`; with a dot only lowercase words such as `probe.name`.")
	cFieldPresetTooLong   = def("field-preset-too-long", "", "value pattern limit", "Default value \"{value}\" is longer than its pattern `{pattern}` ({limit} characters).")
	cFieldNotAField       = def("field-not-a-field", "", "text", "`[@{text}]` is neither a line of `_` nor a short pattern such as `[@HH:MM]`.")
	cFieldConflictSig     = def("field-duplicate-conflict", "signature", "field first_line", "Signature field `{field}` appears twice (line {first_line}): every signature needs its own name.")
	cFieldConflictKind    = def("field-duplicate-conflict", "kind", "field first_line first_kind kind", "Field name `{field}` stands for {first_kind} (line {first_line}) and {kind}: a repeated name needs the same kind of field.")
	cFieldConflictPattern = def("field-duplicate-conflict", "pattern", "field first_line first_pattern pattern", "Field name `{field}` has {first_pattern} (line {first_line}) and here {pattern}: a repeated name needs the same pattern.")
	cFieldNamePrefix      = def("field-name-prefix", "", "other field", "Field names `{other}` and `{field}`: a name cannot be a field and a level of another at the same time.")
	cFieldDuplicate       = def("field-duplicate", "", "field first_line", "Field name `{field}` appears twice (first in line {first_line}): both places are one field and carry the same value.")
	cFieldPrefill         = def("field-prefill", "", "field", "Field `{field}` is prefilled from an event.")
	cFieldLegacy          = def("field-legacy", "", "field property", "Field `{field}` is the old form of `{property}`; it remains valid.")
	cFieldNoSchema        = def("field-no-schema", "", "field", "Field `{field}`: the document names no schema, the property is not checked.")
	cFieldTypePattern     = def("field-type-pattern", "", "field pattern type", "Field `{field}` has the pattern `{pattern}`, the schema names the type `{type}`.")
	cFieldUnknownProperty = def("field-unknown-property", "plain", "field", "Field `{field}` is not in the schema.")
	cFieldUnknownNear     = def("field-unknown-property", "near", "field near", "Field `{field}` is not in the schema. Perhaps `{near}` is meant.")
	cFieldGlyphMissing    = def("pdf-field-glyph-missing", "", "field chars", "Field `{field}`: “{chars}” is missing from the font of the PDF form fields (Liberation Sans) and appears in the field as an empty box; e.g. replace `⇒` with `=>`.")
)

// Text, tables, images and HTML on the way to the PDF.
var (
	cGlyphMissing    = def("pdf-glyph-missing", "", "char codepoint", "“{char}” ({codepoint}) is missing from the font of the PDF and appears there as an empty box.")
	cTableWord       = def("table-column-narrow", "word", "column heading room word", "Column {column} (“{heading}”) is about {room} characters wide in the PDF; “{word}” does not fit. The widths follow the number of dashes in this line.")
	cTableWrap       = def("table-column-narrow", "wrap", "column heading room lines", "Column {column} (“{heading}”) is about {room} characters wide in the PDF; its text wraps onto {lines} lines. The widths follow the number of dashes in this line.")
	cImageSizeFormat = def("image-size", "format", "size", "Image size \"{size}\": expected a width in px (`200`), a box (`200x100`) or a percentage of the text width (`50%`)"+imageSizeEnd)
	cImageSizePct    = def("image-size", "percent", "size", "Image size \"{size}\": a percentage of the text width lies between 1 and 100"+imageSizeEnd)
	cImageSizeZero   = def("image-size", "zero", "size", "Image size \"{size}\": 0 px shows nothing"+imageSizeEnd)
	cHTMLImg         = def("html-pdf-missing", "img", "", "An image via `<img>` does not appear in the PDF; better use `![Description](file.png)`.")
	cHTMLBlock       = def("html-pdf-missing", "block", "tag", "HTML block `<{tag}>` does not appear in the PDF (it does in the HTML preview).")
	cHTMLPlain       = def("html-pdf-plain", "", "tag", "`<{tag}>` appears in the PDF without formatting, only the text.")
)
