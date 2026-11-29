package mlcext

import (
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Severity of a diagnostic.
type Severity string

const (
	// Error: the Sensor Monitor rejects the document or mlcdoc cannot set it.
	Error Severity = "error"
	// Warning: accepted, but probably not what the author wants.
	Warning Severity = "warning"
	// Info: intended behavior worth knowing (e.g. a field filled from an event).
	Info Severity = "info"
)

// Diagnostic is one finding, at a 1-based line and column (in characters).
type Diagnostic struct {
	Line     int      `json:"line"`
	Col      int      `json:"col"`
	Severity Severity `json:"severity"`
	// Code is stable across releases ("field-unclosed", …).
	Code string `json:"code"`
	// Params are the values the sentence names, raw: field names, lines,
	// keys; a list as text with commas. "variant" tells the sentences of one
	// code apart, "detail" is a technical text that is not translated (the
	// YAML reader's error). Codes lists them for every code. Nil when the
	// sentence has no values.
	Params map[string]string `json:"params,omitempty"`
	// Message is the English sentence: what a program without texts of its
	// own shows, in logs and on the command line. German: locale/de. A
	// host with other languages builds its sentence from Code and Params.
	Message string `json:"message"`
}

// Options select the checks.
type Options struct {
	// RequireHeader: check id and version of documents for the Sensor
	// Monitor. A missing doc_id or version (front matter, or the legacy
	// header lines) is a warning (the upload form can supply them),
	// "**Gültig ab:**" an error (the approval sets it). Off for other
	// Markdown.
	RequireHeader bool
	// Schemas finds a schema the document names by its ID, without touching
	// the network: bundled, a local file or the signed-in server. Nil: no
	// schema is known by name.
	Schemas func(id string) (FieldSchema, bool)
	// PDF: the caller can make a PDF, so HTML that does not appear in it as
	// written is noted (html-pdf-missing, html-pdf-plain).
	PDF bool
}

// Check validates md against the MLC Markdown Extension and returns the
// findings ordered by position.
func Check(md string, opt Options) []Diagnostic {
	var ds []Diagnostic
	add := func(line, col int, sev Severity, f finding) {
		ds = append(ds, f.diagnostic(line, col, sev))
	}

	keyLines, declared := checkFrontMatter(md, add)

	h := ParseHeader(md)
	fm, _ := ParseFrontMatter(md)
	meta := DocumentMeta(md)
	idLine := 1
	if l := keyLines["doc_id"]; l > 0 && meta.DocIDSource == "frontmatter" {
		idLine = l
	} else if meta.DocIDSource == "header" {
		idLine = h.refLine
	}
	if opt.RequireHeader {
		if meta.DocID == "" {
			add(1, 1, Warning, cHeaderIDMissing.with())
		} else if meta.Kind == "" {
			add(idLine, 1, Warning, cHeaderIDPrefix.with("id", meta.DocID))
		}
		if meta.Version == "" {
			add(1, 1, Warning, cHeaderVersionMissing.with())
		}
		if h.validLine > 0 {
			add(h.validLine, 1, Error, cHeaderValidFrom.with())
		}
	}
	// Legacy header lines: still read, but the front matter is the place.
	if line := firstNonZero(h.refLine, h.versionLine); line > 0 {
		add(line, 1, Warning, cHeaderInBody.with())
	}
	if fm.DocID != "" && h.RefNo != "" && !strings.EqualFold(fm.DocID, h.RefNo) {
		add(h.refLine, 1, Error, cHeaderConflictID.with("frontmatter", fm.DocID, "header", h.RefNo))
	}
	if v := strings.TrimSpace(fm.Version); v != "" && h.Version != "" && v != h.Version {
		add(h.versionLine, 1, Error, cHeaderConflictVersion.with("frontmatter", v, "header", h.Version))
	}

	checkVariables(md, meta, declared, add)

	if sig, _ := SplitSignature(md); sig != nil {
		add(sig.Line, 1, Info, signedFinding(sig.SignedBy(), sig.SignedAt()))
	}

	fields, errs := ExtractFields(md)
	for _, e := range errs {
		ds = append(ds, Diagnostic{Line: e.Line, Col: e.Col, Severity: Error, Code: e.Code, Params: e.Params, Message: e.Message})
	}
	first := map[string]int{}
	for _, f := range fields {
		if l, ok := first[f.Name]; ok {
			add(f.Line, f.Col, Warning, cFieldDuplicate.with("field", f.Name, "first_line", num(l)))
			continue
		}
		first[f.Name] = f.Line
		if f.Named && IsPrefillField(f.Name) {
			add(f.Line, f.Col, Info, cFieldPrefill.with("field", f.Name))
		}
	}

	checkSchema(md, keyLines["schema"], fields, opt, add)
	checkSignatureFlow(md, fields, add)

	checkComments(md, add)
	checkGlyphs(md, fields, add)
	checkTables(md, add)
	ds = append(ds, imageSizeDiagnostics(md)...)
	if opt.PDF {
		ds = append(ds, htmlDiagnostics(md)...)
	}

	slices.SortStableFunc(ds, func(a, b Diagnostic) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Col - b.Col
	})
	return ds
}

// signedFinding is the note on a signed document, with who signed and when
// as far as the signature says.
func signedFinding(by, at string) finding {
	switch {
	case by != "" && at != "":
		return cSignedByAt.with("by", by, "at", at)
	case by != "":
		return cSignedBy.with("by", by)
	case at != "":
		return cSignedAt.with("at", at)
	}
	return cSigned.with()
}

// checkFrontMatter checks the front matter and returns the line of each key
// and the placeholder names declared in its profile ("profile.adapt").
func checkFrontMatter(md string, add addFunc) (map[string]int, map[string]bool) {
	keyLines := map[string]int{}
	declared := map[string]bool{}
	b := frontMatterBlock(md)
	if b.open {
		add(b.bodyLine+1, 1, Warning, cFrontMatterUnclosed.with())
		return keyLines, declared
	}
	if !b.present {
		return keyLines, declared
	}
	_, _, node, err := parseFrontMatter(md)
	if err != nil {
		add(b.yamlLine-1, 1, Error, cFrontMatterYAML.with("detail", err.Error()))
		return keyLines, declared
	}
	if node == nil || len(node.Content) == 0 {
		return keyLines, declared
	}
	m := node.Content[0]
	if m.Kind != yaml.MappingNode {
		add(b.yamlLine, 1, Error, cFrontMatterNotMapping.with())
		return keyLines, declared
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		line := k.Line + b.yamlLine - 1
		keyLines[k.Value] = line
		switch {
		case strings.EqualFold(k.Value, "watermark"):
			add(line, k.Column, Error, cServerOwnedWatermark.with())
		case serverOwnedKeys[strings.ToLower(k.Value)]:
			add(line, k.Column, Error, cServerOwnedApproval.with("key", k.Value))
		case !slices.Contains(FrontMatterKeys, k.Value):
			add(line, k.Column, Error, cFrontMatterUnknownKey.with("key", k.Value, "allowed", list(FrontMatterKeys)))
		case k.Value == "event_kinds":
			if v.Kind != yaml.SequenceNode {
				add(v.Line+b.yamlLine-1, v.Column, Error, cEventKindsNotList.with())
				continue
			}
			for _, e := range v.Content {
				if !IsEventKind(e.Value) {
					add(e.Line+b.yamlLine-1, e.Column, Error, cEventKindUnknown.with("kind", e.Value, "known", list(EventKinds)))
				}
			}
		case k.Value == "meta":
			if v.Kind != yaml.MappingNode {
				add(v.Line+b.yamlLine-1, v.Column, Error, cMetaNotMapping.with())
				continue
			}
			for j := 0; j+1 < len(v.Content); j += 2 {
				if sk, sv := v.Content[j], v.Content[j+1]; sk.Value == "schema" && sv.Value != FormRecordSchema {
					add(sv.Line+b.yamlLine-1, sv.Column, Warning, cMetaSchemaUnknown.with("schema", sv.Value, "known", FormRecordSchema))
				}
			}
		case k.Value == "attachment_kind":
			switch {
			case v.Kind != yaml.ScalarNode || !IsAttachmentKind(v.Value):
				add(v.Line+b.yamlLine-1, v.Column, Error, cAttachmentKind.with("value", v.Value, "reserved", AttachmentOther))
			case DocumentMeta(md).DocID == "":
				add(line, k.Column, Error, cAttachmentKindID.with())
			}
		case k.Value == "attachment_once":
			if v.Kind != yaml.ScalarNode || (v.Value != "true" && v.Value != "false") {
				add(v.Line+b.yamlLine-1, v.Column, Error, cAttachmentOnce.with())
			} else if !slices.ContainsFunc(m.Content, func(n *yaml.Node) bool { return n.Value == "attachment_kind" }) {
				add(line, k.Column, Warning, cAttachmentOnceAlone.with())
			}
		case k.Value == "profile":
			declared = checkProfile(md, v, b.yamlLine, add)
		case k.Value == "doc_id" || k.Value == "version" || k.Value == "title":
			if v.Kind != yaml.ScalarNode {
				add(v.Line+b.yamlLine-1, v.Column, Error, cFrontMatterNotScalar.with("key", k.Value))
			}
		}
	}
	return keyLines, declared
}

// checkVariables reports "{{…}}" in the text: unknown names, leftover
// template placeholders and variables without a value. A name declared in
// the profile ("profile.adapt") is an open placeholder: a warning, so the
// draft can be stored; the Sensor Monitor does not approve it while open.
func checkVariables(md string, meta Meta, declared map[string]bool, add addFunc) {
	for _, r := range varRefs(md) {
		line, col := position(md, r.Start)
		switch {
		case declared[r.Name]:
			add(line, col, Warning, cPlaceholderOpen.with("name", r.Name))
		case isVariable(r.Name):
			if meta.Value(r.Name) == "" {
				add(line, col, Warning, cVariableEmpty.with("name", r.Name))
			}
		case strings.Contains(r.Name, "|") || isTemplateFieldName(r.Name):
			add(line, col, Error, cTemplatePlaceholder.with("name", r.Name))
		default:
			add(line, col, Error, cUnknownVariable.with("name", r.Name))
		}
	}
}

// isTemplateFieldName: a placeholder of a built-in template's input field
// (their names are the usual ones; a template from a folder may use others,
// which then count as unknown variables, also an error).
func isTemplateFieldName(name string) bool {
	templateFieldsOnce.Do(func() {
		// Field names of the old template format, still in circulation.
		templateFields = map[string]bool{"kennung": true, "titel": true, "anlass": true, "bereich": true}
		for _, t := range LoadTemplates() {
			for _, f := range t.Fields {
				templateFields[f.ID] = true
			}
		}
	})
	return templateFields[name]
}

var (
	templateFieldsOnce sync.Once
	templateFields     map[string]bool
)

func firstNonZero(xs ...int) int {
	best := 0
	for _, x := range xs {
		if x > 0 && (best == 0 || x < best) {
			best = x
		}
	}
	return best
}

// checkComments reports unclosed hints "<!--!" and "<!--*" (outside code).
func checkComments(md string, add addFunc) {
	inFence, fence := false, ""
	offset := 0
	for _, l := range strings.SplitAfter(md, "\n") {
		if f := codeFence(l); f != "" && (!inFence || strings.HasPrefix(strings.TrimSpace(l), fence)) {
			if inFence {
				inFence = false
			} else {
				inFence, fence = true, f
			}
			offset += len(l)
			continue
		}
		if !inFence {
			for _, kind := range []string{"<!--!", "<!--*"} {
				for i := 0; ; {
					j := strings.Index(l[i:], kind)
					if j < 0 {
						break
					}
					at := offset + i + j
					if !strings.Contains(md[at:], "-->") {
						line, col := position(md, at)
						add(line, col, Error, cHintUnclosed.with("marker", kind))
					}
					i += j + len(kind)
				}
			}
		}
		offset += len(l)
	}
}

// Detect reports whether md is a document of the MLC Markdown Extension: it
// has a doc_id (front matter or "**Dokumenten-ID:**" line), a signature,
// names "event_kinds" in its front matter, or contains a form field (also a malformed one). Plain Markdown
// (a README with "tags:" in its front matter) is not checked, so it never
// gets MLC diagnostics.
func Detect(md string) bool {
	if DocumentMeta(md).DocID != "" {
		return true
	}
	if sig, _ := SplitSignature(md); sig != nil {
		return true
	}
	if raw, _, n := splitFrontMatter(md); n > 0 && reEventKindsKey.MatchString(raw) {
		return true
	}
	fields, errs := ExtractFields(md)
	return len(fields) > 0 || len(errs) > 0
}
