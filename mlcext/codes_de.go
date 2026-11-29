package mlcext

// The catalog: every sentence of the checker, German, with "{param}" for its
// values. A new finding starts here; Codes() publishes the list, and the
// test in codes_test.go fails for an entry no document of testdata/codes
// produces.

const (
	uploadElse    = "; sie muss sonst beim Hochladen eingegeben werden."
	signedEnd     = "; wer es ändert, macht die Signatur ungültig (neue Fassung)."
	imageSizeEnd  = "; das Bild wird in seiner eigenen Größe gezeigt."
	tableDashHint = " Die Breiten folgen der Zahl der Striche in dieser Zeile."
	levelRule     = ": Ein Name kann nicht zugleich Feld und Ebene eines anderen sein."
	schemaIDRule  = "Schema-Kennung \"{id}\": erwartet wird eine https-Adresse, die mit der Version endet (…/v1)."
)

// Header and variables.
var (
	cHeaderIDMissing       = def("header-id-missing", "", "", "Kennung fehlt: `doc_id` ins Front Matter schreiben (z. B. `doc_id: SOP-QM-001`)"+uploadElse)
	cHeaderIDPrefix        = def("header-id-prefix", "", "id", "Kennung \"{id}\": unbekanntes Präfix; erwartet SOP-, VA-, FB- oder INFO-.")
	cHeaderVersionMissing  = def("header-version-missing", "", "", "Version fehlt: `version` ins Front Matter schreiben (z. B. `version: \"1.0\"`)"+uploadElse)
	cHeaderValidFrom       = def("header-valid-from", "", "", "„Gültig ab“ gehört nicht ins Dokument: Die Freigabe im Sensor Monitor setzt es.")
	cHeaderInBody          = def("header-in-body", "", "", "Kennung und Version gehören ins Front Matter (`doc_id`, `version`); die Kopfzeile im Text ist die alte Form.")
	cHeaderConflictID      = def("header-conflict", "doc_id", "frontmatter header", "Kennung widerspricht sich: Front Matter `{frontmatter}`, Kopfzeile `{header}`.")
	cHeaderConflictVersion = def("header-conflict", "version", "frontmatter header", "Version widerspricht sich: Front Matter `{frontmatter}`, Kopfzeile `{header}`.")
	cSigned                = def("signed", "plain", "", "Dokument ist signiert"+signedEnd)
	cSignedBy              = def("signed", "by", "by", "Dokument ist signiert von {by}"+signedEnd)
	cSignedAt              = def("signed", "at", "at", "Dokument ist signiert am {at}"+signedEnd)
	cSignedByAt            = def("signed", "by-at", "by at", "Dokument ist signiert von {by} am {at}"+signedEnd)
	cPlaceholderOpen       = def("placeholder-open", "", "name", "Platzhalter `{{{name}}}` ist noch offen: vor der Freigabe durch den Wert Ihres Hauses ersetzen (Steckbrief › anpassen).")
	cVariableEmpty         = def("variable-empty", "", "name", "`{{{name}}}` hat keinen Wert: `{name}` fehlt im Front Matter.")
	cTemplatePlaceholder   = def("template-placeholder-left", "", "name", "Platzhalter `{{{name}}}` der Vorlage wurde beim Anlegen nicht ersetzt.")
	cUnknownVariable       = def("unknown-variable", "", "name", "Unbekannte Variable `{{{name}}}`; erlaubt sind {{doc_id}}, {{version}} und {{title}}.")
	cHintUnclosed          = def("hint-unclosed", "", "marker", "Hinweis `{marker}` ohne schließendes `-->`: der Rest des Dokuments verschwindet.")
)

// Front matter.
var (
	cFrontMatterUnclosed      = def("frontmatter-unclosed", "", "", "Front Matter ohne abschließendes `---`: Der Block wird als Text gelesen.")
	cFrontMatterYAML          = def("frontmatter-yaml", "syntax", "detail", "Front Matter ist kein gültiges YAML: {detail}")
	cFrontMatterNotMapping    = def("frontmatter-yaml", "not-mapping", "", "Front Matter muss aus `schlüssel: wert`-Zeilen bestehen.")
	cFrontMatterNotScalar     = def("frontmatter-yaml", "not-scalar", "key", "`{key}` muss ein einzelner Wert sein.")
	cServerOwnedWatermark     = def("frontmatter-server-owned", "watermark", "", "`watermark` gehört nicht ins Dokument: Das Wasserzeichen setzt der Sensor Monitor beim Drucken nach dem Stand der Fassung, MarkSafe nach seiner Einstellung.")
	cServerOwnedApproval      = def("frontmatter-server-owned", "approval", "key", "`{key}` gehört nicht ins Dokument: Gültigkeit, Prüftermin und Status setzt die Freigabe im Sensor Monitor.")
	cFrontMatterUnknownKey    = def("frontmatter-unknown-key", "", "key allowed", "Unbekannter Schlüssel `{key}`; erlaubt sind {allowed}.")
	cEventKindsNotList        = def("frontmatter-event-kinds", "", "", "`event_kinds` muss eine Liste sein, z. B. `[OUT_OF_RANGE, NO_DATA]`.")
	cEventKindUnknown         = def("frontmatter-event-kind", "", "kind known", "Unbekannte Ereignisart `{kind}`; bekannt sind {known}.")
	cMetaNotMapping           = def("frontmatter-meta", "", "", "`meta` muss ein Block aus `schlüssel: wert`-Zeilen sein.")
	cMetaSchemaUnknown        = def("frontmatter-meta-schema", "", "schema known", "Unbekanntes `meta.schema` `{schema}`; bekannt ist {known}.")
	cAttachmentKind           = def("frontmatter-attachment-kind", "", "value reserved", "`attachment_kind` ist ein Kürzel aus 1 bis 8 Großbuchstaben oder Ziffern (z. B. `CAPA`, `SB`), nicht `{value}`; `{reserved}` ist für „Sonstiges\" reserviert.")
	cAttachmentKindID         = def("frontmatter-attachment-kind-id", "", "", "Eine Art von Anhängen braucht eine Kennung (`doc_id`): Das Kürzel gehört zu genau einer Vorlage.")
	cAttachmentOnce           = def("frontmatter-attachment-once", "", "", "`attachment_once` ist `true` (einmal je Ereignis bzw. Gerät, z. B. ein Formblatt) oder `false`.")
	cAttachmentOnceAlone      = def("frontmatter-attachment-once-alone", "", "", "`attachment_once` wirkt nur zusammen mit `attachment_kind`.")
	cSchemaID                 = def("frontmatter-schema", "id", "id", schemaIDRule)
	cSchemaNoFields           = def("frontmatter-schema", "no-fields", "", "Das Schema hat keine `fields`.")
	cSchemaPropertyName       = def("frontmatter-schema", "property-name", "name", "Schema-Eigenschaft \"{name}\": erwartet werden kleingeschriebene Wörter mit Punkt wie `probe.name`.")
	cSchemaPropertyType       = def("frontmatter-schema", "property-type", "name type known", "Schema-Eigenschaft `{name}`: unbekannter Typ \"{type}\"; bekannt sind {known}.")
	cSchemaPropertyPrefix     = def("frontmatter-schema", "property-prefix", "name other", "Schema-Eigenschaften `{name}` und `{other}`"+levelRule)
	cSchemaLegacy             = def("frontmatter-schema", "legacy", "name property", "Schema, `legacy`: `{name}` verweist auf die unbekannte Eigenschaft `{property}`.")
	cSchemaUnreadable         = def("frontmatter-schema", "unreadable", "detail", "Das Schema im Dokument lässt sich nicht lesen: {detail}")
	cSchemaForm               = def("frontmatter-schema", "form", "", "`schema` ist eine https-Adresse oder ein Block mit `fields`.")
	cSchemaUnknown            = def("schema-unknown", "", "schema", "Schema `{schema}` ist hier nicht bekannt; die Felder mit Punkt werden nicht geprüft.")
	cProfileYAML              = def("profile-yaml", "", "", "`profile` (Steckbrief) muss ein Block aus `schlüssel: wert`-Zeilen sein: purpose, appears, adapt, keep, orientation.")
	cProfilePurposeEmpty      = def("profile-purpose", "empty", "", "`profile.purpose` ist ein Satz: wozu die Vorlage da ist.")
	cProfilePurposeMissing    = def("profile-purpose", "missing", "", "`profile.purpose` fehlt: Ein Steckbrief sagt zuerst, wozu die Vorlage da ist.")
	cProfileAppears           = def("profile-appears", "", "", "`profile.appears` ist ein Satz: wann und wo die Vorlage erscheint.")
	cProfileOrientation       = def("profile-orientation", "", "", "`profile.orientation` ist eine Liste der Werke, an denen sich die Vorlage orientiert.")
	cProfileList              = def("profile-list", "", "key", "`profile.{key}` ist eine Liste von Einträgen mit `name` und `note`.")
	cProfileItem              = def("profile-item", "", "key", "Eintrag in `profile.{key}` braucht `name` und `note`.")
	cProfileItemNote          = def("profile-item-note", "", "name key", "`{name}` in `profile.{key}` ohne `note`: Wer die Vorlage übernimmt, braucht die Erklärung.")
	cProfilePlaceholderName   = def("profile-placeholder-name", "", "name", "Platzhalter `{name}`: nur Kleinbuchstaben, Ziffern und `_`, beginnend mit einem Buchstaben; nicht doc_id, version oder title.")
	cProfilePlaceholderTwice  = def("profile-placeholder-twice", "", "name", "Platzhalter `{name}` steht zweimal in `profile.adapt`.")
	cProfileUnknownKey        = def("profile-unknown-key", "", "key allowed", "Unbekannter Schlüssel `profile.{key}`; erlaubt sind {allowed}.")
	cProfilePlaceholderUnused = def("profile-placeholder-unused", "", "name", "Platzhalter `{name}` steht in `profile.adapt`, aber nicht als `{{{name}}}` im Text.")
)

// Signature flow.
var (
	cSignaturesNotList    = def("signatures-yaml", "not-list", "", "`signatures` muss eine Liste von Schritten sein (`- field: sig_…`).")
	cSignaturesStep       = def("signatures-yaml", "step-not-mapping", "", "Ein Schritt in `signatures` ist ein Block aus `schlüssel: wert`-Zeilen (`field`, `who`, …).")
	cSignaturesUnreadable = def("signatures-yaml", "unreadable", "detail", "`signatures` ist nicht lesbar: {detail}")
	cSignaturesUnknownKey = def("signatures-unknown-key", "", "key allowed", "Unbekannter Schlüssel `{key}` in einem Schritt; erlaubt sind {allowed}.")
	cSignaturesNoField    = def("signatures-field", "missing", "", "Schritt ohne `field`: Welches Unterschriftsfeld wird hier geleistet?")
	cSignaturesField      = def("signatures-field", "unknown", "field", "`{field}` ist kein benanntes Unterschriftsfeld des Formblatts (`[@#{field} Unterschrift: …]`).")
	cSignaturesDuplicate  = def("signatures-duplicate", "", "field", "`{field}` steht zweimal im Ablauf.")
	cSignaturesWho        = def("signatures-who", "", "field", "Schritt `{field}`: `who` fehlt — wer unterschreibt hier?")
	cSignaturesRef        = def("signatures-ref", "", "field ref", "Schritt `{field}` verweist auf `{ref}` — kein anderer Schritt des Ablaufs.")
	cSignaturesRequires   = def("signatures-requires", "", "field requires", "Schritt `{field}` verlangt `{requires}` — kein Feld des Formblatts, das ausgefüllt wird.")
	cSignaturesLoop       = def("signatures-loop", "", "field", "Schritt `{field}` kommt nie an die Reihe: Schleife in `after`.")
	cSignaturesMissing    = def("signatures-missing", "", "field", "Unterschriftsfeld `{field}` hat keinen Schritt in `signatures`.")
)

// Form fields.
var (
	cFieldInHeading       = def("field-in-heading", "", "", "Formularfelder sind in Überschriften nicht erlaubt (das Inhaltsverzeichnis würde sie wiederholen).")
	cFieldUnclosed        = def("field-unclosed", "", "", "`[@` ohne schließendes `]`.")
	cFieldBlankLine       = def("field-blank-line", "", "", "Das Feld läuft über eine Leerzeile; erst mit `]` schließen.")
	cFieldChoice          = def("field-choice", "", "", "Auswahllisten (`[@Ja|Nein]`) gibt es noch nicht; `\\|` schreibt ein `|` im Wert.")
	cFieldName            = def("field-name", "", "field", "Feldname \"{field}\": Buchstaben, Ziffern, `-` und `_`; mit Punkt nur kleingeschriebene Wörter wie `probe.name`.")
	cFieldPresetTooLong   = def("field-preset-too-long", "", "value pattern limit", "Vorgabewert \"{value}\" ist länger als sein Muster `{pattern}` ({limit} Zeichen).")
	cFieldNotAField       = def("field-not-a-field", "", "text", "`[@{text}]` ist weder eine Linie aus `_` noch ein kurzes Muster wie `[@HH:MM]`.")
	cFieldConflictSig     = def("field-duplicate-conflict", "signature", "field first_line", "Unterschriftsfeld `{field}` kommt zweimal vor (Zeile {first_line}): Jede Unterschrift braucht ihren eigenen Namen.")
	cFieldConflictKind    = def("field-duplicate-conflict", "kind", "field first_line first_kind kind", "Feldname `{field}` steht für {first_kind} (Zeile {first_line}) und {kind}: Ein doppelter Name braucht dieselbe Feldart.")
	cFieldConflictPattern = def("field-duplicate-conflict", "pattern", "field first_line first_pattern pattern", "Feldname `{field}` hat das Muster {first_pattern} (Zeile {first_line}) und hier {pattern}: Ein doppelter Name braucht dasselbe Muster.")
	cFieldNamePrefix      = def("field-name-prefix", "", "other field", "Feldnamen `{other}` und `{field}`"+levelRule)
	cFieldDuplicate       = def("field-duplicate", "", "field first_line", "Feldname `{field}` kommt zweimal vor (zuerst Zeile {first_line}): Beide Stellen sind ein Feld und tragen denselben Wert.")
	cFieldPrefill         = def("field-prefill", "", "field", "Feld `{field}` wird aus einem Ereignis vorausgefüllt.")
	cFieldLegacy          = def("field-legacy", "", "field property", "Feld `{field}` ist die alte Form von `{property}`; es bleibt gültig.")
	cFieldNoSchema        = def("field-no-schema", "", "field", "Feld `{field}`: Das Dokument nennt kein Schema, die Eigenschaft wird nicht geprüft.")
	cFieldTypePattern     = def("field-type-pattern", "", "field pattern type", "Feld `{field}` hat das Muster `{pattern}`, das Schema nennt den Typ `{type}`.")
	cFieldUnknownProperty = def("field-unknown-property", "plain", "field", "Feld `{field}` steht nicht im Schema.")
	cFieldUnknownNear     = def("field-unknown-property", "near", "field near", "Feld `{field}` steht nicht im Schema. Gemeint ist vielleicht `{near}`.")
	cFieldGlyphMissing    = def("pdf-field-glyph-missing", "", "field chars", "Feld `{field}`: „{chars}“ fehlt in der Schrift der PDF-Formularfelder (Liberation Sans) und erscheint im Feld als leeres Kästchen; z. B. `⇒` durch `=>` ersetzen.")
)

// Text, tables, images and HTML on the way to the PDF.
var (
	cGlyphMissing    = def("pdf-glyph-missing", "", "char codepoint", "„{char}“ ({codepoint}) fehlt in der Schrift des PDFs und erscheint dort als leeres Kästchen.")
	cTableWord       = def("table-column-narrow", "word", "column heading room word", "Spalte {column} („{heading}“) ist im PDF etwa {room} Zeichen breit; „{word}“ passt nicht hinein."+tableDashHint)
	cTableWrap       = def("table-column-narrow", "wrap", "column heading room lines", "Spalte {column} („{heading}“) ist im PDF etwa {room} Zeichen breit; ihr Text bricht auf {lines} Zeilen um."+tableDashHint)
	cImageSizeFormat = def("image-size", "format", "size", "Bildgröße \"{size}\": erwartet Breite in px (`200`), ein Feld (`200x100`) oder Prozent der Textbreite (`50%`)"+imageSizeEnd)
	cImageSizePct    = def("image-size", "percent", "size", "Bildgröße \"{size}\": Prozent der Textbreite liegt zwischen 1 und 100"+imageSizeEnd)
	cImageSizeZero   = def("image-size", "zero", "size", "Bildgröße \"{size}\": 0 px zeigt nichts"+imageSizeEnd)
	cHTMLImg         = def("html-pdf-missing", "img", "", "Ein Bild per `<img>` erscheint nicht im PDF; besser `![Beschreibung](datei.png)`.")
	cHTMLBlock       = def("html-pdf-missing", "block", "tag", "HTML-Block `<{tag}>` erscheint nicht im PDF (in der HTML-Vorschau schon).")
	cHTMLPlain       = def("html-pdf-plain", "", "tag", "`<{tag}>` erscheint im PDF ohne Formatierung, nur der Text.")
)
