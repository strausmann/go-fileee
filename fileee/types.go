package fileee

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"
)

// Operator ist die vollständige Query-DSL-Operator-Enum
// (io.fileee.shared.storage.query.Operator, 21 Werte, API.md §6.2).
type Operator string

const (
	OpAfter        Operator = "AFTER"
	OpBefore       Operator = "BEFORE"
	OpBiggerEqual  Operator = "BIGGER_EQUAL"
	OpBigger       Operator = "BIGGER"
	OpEQ           Operator = "EQ"
	OpNEQ          Operator = "NEQ"
	OpLike         Operator = "LIKE"
	OpFuzzy        Operator = "FUZZY"
	OpSmallerEqual Operator = "SMALLER_EQUAL"
	OpSmaller      Operator = "SMALLER"
	OpHas          Operator = "HAS"
	OpHasAny       Operator = "HAS_ANY"
	OpHasNone      Operator = "HAS_NONE"
	OpNotIn        Operator = "NOT_IN"
	OpIn           Operator = "IN"
	OpHasAll       Operator = "HAS_ALL"
	OpExists       Operator = "EXISTS"
	OpDoesNotExist Operator = "DOES_NOT_EXIST"
	OpOr           Operator = "OR"
	OpAnd          Operator = "AND"
	OpHasElements  Operator = "HAS_ELEMENTS"
)

// PublicDocumentStatus ist der reale Verarbeitungsstatus eines Dokuments
// (io.fileee.shared.enums.PublicDocumentStatus, 11 Werte, API.md §6.1).
type PublicDocumentStatus string

const (
	DocumentStatusUploading          PublicDocumentStatus = "UPLOADING"
	DocumentStatusIP                 PublicDocumentStatus = "IP"
	DocumentStatusOCR                PublicDocumentStatus = "OCR"
	DocumentStatusAnalysing          PublicDocumentStatus = "ANALYSING"
	DocumentStatusClassified         PublicDocumentStatus = "CLASSIFIED"
	DocumentStatusDone               PublicDocumentStatus = "DONE"
	DocumentStatusDeleted            PublicDocumentStatus = "DELETED"
	DocumentStatusDeletedPermanently PublicDocumentStatus = "DELETED_PERMANENTLY"
	DocumentStatusError              PublicDocumentStatus = "ERROR"
	DocumentStatusLocal              PublicDocumentStatus = "LOCAL"
	DocumentStatusNew                PublicDocumentStatus = "NEW"
)

// PDFMode steuert GET /api/v1/documents/:id/pdf?mode=... (API.md §4.1, vollständig belegt).
type PDFMode string

const (
	PDFModeDownload PDFMode = "download"
	PDFModePrint    PDFMode = "print"
)

// ImageSize steuert GET /api/v1/pages/:id/image?size=... (API.md §4.1, vollständig belegt).
type ImageSize string

const (
	ImageSizeSmedium ImageSize = "smedium"
	ImageSizeMedium  ImageSize = "medium"
)

// ContactType (io.fileee.shared.domain.dtos.ContactType, API.md §6.4).
type ContactType string

const (
	ContactTypeMe      ContactType = "ME"
	ContactTypeCompany ContactType = "COMPANY"
	ContactTypePerson  ContactType = "PERSON"
)

// ContactStatus (io.fileee.shared.domain.dtos.ContactStatus, API.md §6.5).
type ContactStatus string

const (
	ContactStatusManaged ContactStatus = "MANAGED"
	ContactStatusLinked  ContactStatus = "LINKED"
	ContactStatusCustom  ContactStatus = "CUSTOM"
)

// DocumentAction sind UI-Aktionen auf Dokumenten, u.a. in Document.ForbiddenActions
// (io.fileee.shared.enums.DocumentAction, 15 Werte, API.md §6.3).
type DocumentAction string

const (
	ActionMerge        DocumentAction = "MERGE"
	ActionDelete       DocumentAction = "DELETE"
	ActionSplit        DocumentAction = "SPLIT"
	ActionDownload     DocumentAction = "DOWNLOAD"
	ActionShare        DocumentAction = "SHARE"
	ActionExport       DocumentAction = "EXPORT"
	ActionExtractPages DocumentAction = "EXTRACT_PAGES"
	ActionEdit         DocumentAction = "EDIT"
	ActionEditReminder DocumentAction = "EDIT_REMINDER"
	ActionEditTags     DocumentAction = "EDIT_TAGS"
	ActionRotatePages  DocumentAction = "ROTATE_PAGES"
	ActionDeletePages  DocumentAction = "DELETE_PAGES"
	ActionReorderPages DocumentAction = "REORDER_PAGES"
	ActionView         DocumentAction = "VIEW"
	ActionRevisionLock DocumentAction = "REVISION_LOCK"
)

// CrudOperation ist das generische CRUD-Enum, u.a. für SSE-Push-Events (API.md §6.6).
// In dieser Lib-Version nicht aktiv genutzt (Push/SSE ist nicht Scope von Sub-Projekt A),
// aber Teil des belegten Wire-Vokabulars und daher hier bewusst mitgeführt.
type CrudOperation string

const (
	CrudCreate CrudOperation = "CREATE"
	CrudRead   CrudOperation = "READ"
	CrudUpdate CrudOperation = "UPDATE"
	CrudDelete CrudOperation = "DELETE"
)

// Document ist die zentrale Ressource (API.md §4.1). Attributes wird NICHT direkt von
// encoding/json behandelt (json:"-"), sondern über Document.UnmarshalJSON/MarshalJSON aus dem
// verschachtelten Pfad attributes.data gelesen/geschrieben (siehe unten).
type Document struct {
	ID               string               `json:"id"`
	Version          int64                `json:"version"`
	Created          time.Time            `json:"created"`
	Modified         time.Time            `json:"modified"`
	Deleted          bool                 `json:"deleted"`
	Status           PublicDocumentStatus `json:"status"`
	Type             string               `json:"type"`
	Pages            []Page               `json:"pages"`
	Attributes       DocumentAttributes   `json:"-"`
	UploadAttribute  UploadAttribute      `json:"uploadAttribute"`
	SharedSpaceIDs   []string             `json:"sharedSpaceIds"`
	ShareInformation ShareInformation     `json:"shareInformation"`
	ForbiddenActions []DocumentAction     `json:"forbiddenActions"`

	rawAttributesEnvelope map[string]json.RawMessage
	rawDoc                map[string]json.RawMessage
}

// ShareInformation bündelt die aktiven anonymen Freigaben eines Dokuments. ShareIDs sind die IDs der
// Share-Links (jede entspricht einem `…/shared/<shareId>`-Link; shareId == share-Token). Für die
// Kontakt-Freigaben (mit Annahme-Status) siehe die Konversationen (Documents.Conversations).
type ShareInformation struct {
	ShareIDs []string `json:"shareIds"`
}

// documentAttributesEnvelope spiegelt den verschachtelten Wire-Pfad {"attributes":{"data":{...}}}.
type documentAttributesEnvelope struct {
	Data DocumentAttributes `json:"data"`
}

func (d *Document) UnmarshalJSON(data []byte) error {
	type shadow Document
	aux := struct {
		Attributes json.RawMessage `json:"attributes"`
		*shadow
	}{shadow: (*shadow)(d)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("fileee: document decode: %w", err)
	}

	var topKeys map[string]json.RawMessage
	if err := json.Unmarshal(data, &topKeys); err == nil {
		d.rawDoc = topKeys
	}

	if len(aux.Attributes) > 0 && string(aux.Attributes) != "null" {
		var envMap map[string]json.RawMessage
		if err := json.Unmarshal(aux.Attributes, &envMap); err != nil {
			return fmt.Errorf("fileee: document attributes envelope decode: %w", err)
		}
		if dataRaw, ok := envMap["data"]; ok {
			if err := json.Unmarshal(dataRaw, &d.Attributes); err != nil {
				return err
			}
			delete(envMap, "data")
		}
		d.rawAttributesEnvelope = envMap
	}
	return nil
}

func (d Document) MarshalJSON() ([]byte, error) {
	type shadow Document
	var attrsJSON json.RawMessage
	if len(d.rawAttributesEnvelope) > 0 {
		envMap := make(map[string]json.RawMessage, len(d.rawAttributesEnvelope)+1)
		for k, v := range d.rawAttributesEnvelope {
			envMap[k] = v
		}
		dataBytes, err := json.Marshal(d.Attributes)
		if err != nil {
			return nil, err
		}
		envMap["data"] = dataBytes
		b, err := json.Marshal(envMap)
		if err != nil {
			return nil, err
		}
		attrsJSON = b
	} else {
		b, err := json.Marshal(documentAttributesEnvelope{Data: d.Attributes})
		if err != nil {
			return nil, err
		}
		attrsJSON = b
	}

	if len(d.rawDoc) > 0 {
		out := make(map[string]json.RawMessage, len(d.rawDoc)+1)
		for k, v := range d.rawDoc {
			out[k] = v
		}
		out["attributes"] = attrsJSON
		if b, err := json.Marshal(d.ID); err == nil {
			out["id"] = b
		}
		if b, err := json.Marshal(d.Version); err == nil {
			out["version"] = b
		}
		if b, err := json.Marshal(d.Deleted); err == nil {
			out["deleted"] = b
		}
		if b, err := json.Marshal(d.Status); err == nil {
			out["status"] = b
		}
		return json.Marshal(out)
	}

	aux := struct {
		Attributes json.RawMessage `json:"attributes"`
		shadow
	}{
		Attributes: attrsJSON,
		shadow:     shadow(d),
	}
	return json.Marshal(aux)
}

// Page ist eine einzelne Dokumentseite (API.md §4.1) — imageVersion/contentVersion steuern den
// Bild-Download und müssen IMMER frisch aus dem zuletzt geladenen pages[]-Array kommen, nicht
// gecacht werden (Skill-Troubleshooting "Seiten-Bild fehlt oder ist falsch aufgelöst").
//
// ImageVersion/ContentVersion sind bewusst flexInt64 statt int64: openapi.json deklariert
// DocumentPage.imageVersion/contentVersion als ["string","integer"] (Wire liefert BEIDE
// Varianten). Ein reiner int64-Feldtyp lässt encoding/json bei einer JSON-String-Zeile mit einem
// Typfehler abbrechen — bei restService.Query/Diff (service.go) reißt das den KOMPLETTEN Batch
// mit, nicht nur die eine betroffene Zeile (Whole-Branch-Review-Finding, Export-Abbruch-Bug).
type Page struct {
	ID             string    `json:"id"`
	ImageVersion   flexInt64 `json:"imageVersion"`
	ContentVersion flexInt64 `json:"contentVersion"`
}

// flexInt64 dekodiert einen Ganzzahlwert, der im Wire-Format als JSON-Zahl ODER als JSON-String
// kommen kann (openapi.json DocumentPage: imageVersion/contentVersion = ["string","integer"]).
// Ein leerer String dekodiert defensiv zu 0 (ADR-0003: reverse-engineertes API liefert nicht immer
// den erwarteten Wert) statt einen Fehler zu werfen — jeder andere, nicht-numerische String bleibt
// ein Fehler, damit echter Datenmüll nicht still verschluckt wird.
type flexInt64 int64

func (v *flexInt64) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*v = 0
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return fmt.Errorf("fileee: flexInt64 string decode: %w", err)
		}
		if s == "" {
			*v = 0
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("fileee: flexInt64 string parse %q: %w", s, err)
		}
		*v = flexInt64(n)
		return nil
	}
	var n int64
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("fileee: flexInt64 number decode: %w", err)
	}
	*v = flexInt64(n)
	return nil
}

func (v flexInt64) MarshalJSON() ([]byte, error) {
	return json.Marshal(int64(v))
}

// rawAttribute deckt alle vier Attribute-Varianten aus API.md §5 strukturell ab (Feldnamen sind
// ein Superset — nicht jede Variante befüllt jedes Feld).
type rawAttribute struct {
	Value          json.RawMessage            `json:"value"`
	Modified       string                     `json:"modified"`
	Source         string                     `json:"source"`
	Type           string                     `json:"type"`
	ContainedType  string                     `json:"containedType"`
	EnumClassName  string                     `json:"enumClassName"`
	AttributeGroup string                     `json:"attributeGroup"`
	Data           map[string]json.RawMessage `json:"data"`
}

func decodeStringValue(raw json.RawMessage) string {
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

func decodeBoolValue(raw json.RawMessage) *bool {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil
	}
	return &b
}

// decodeIntValue dekodiert einen Ganzzahlwert, der im Wire-Format als JSON-Zahl ODER als
// JSON-String kommen kann (analog flexInt64/Page — openapi.json erlaubt für manche Attribute
// beide Varianten). Die ursprüngliche Fassung ignorierte den json.Unmarshal-Fehler und lieferte
// für JEDES nicht-numerische JSON (inklusive numerischer Strings wie "3") still 0 zurück —
// echte Werte gingen so unbemerkt verloren (Copilot-Review PR#7). Ein leerer String dekodiert
// defensiv zu 0 (ADR-0003: reverse-engineertes API liefert nicht immer den erwarteten Wert),
// echter Datenmüll bleibt 0, statt abzustürzen.
func decodeIntValue(raw json.RawMessage) int {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return 0
		}
		if s == "" {
			return 0
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return int(n)
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil {
		return 0
	}
	return int(f)
}

func decodeStringSliceValue(raw json.RawMessage) []string {
	var s []string
	_ = json.Unmarshal(raw, &s)
	return s
}

// dateOnlyLayout ist das zweite, LIVE VERIFIZIERTE Zeitformat für "type":"DATE"-Attribute
// (2026-07-23, Documents.Get gegen Testkonto: invoiceDate/issueDate einer echten, von Fileee
// analysierten Rechnung kamen als reines Datum "2026-07-15", NICHT als RFC3339-Datetime wie
// "2026-01-02T00:00:00Z" — die ursprüngliche Annahme/Testfixture ging ausschließlich von
// RFC3339 aus). Vor diesem Fix lieferte decodeTimeValue für jedes echte DATE-Attribut still nil
// zurück (Parse-Fehler wurde verschluckt) — InvoiceDate/IssueDate/InvoiceDueDate gingen dadurch
// bei jeder Fileee-Auto-Analyse verloren, obwohl der Server den Wert korrekt lieferte.
const dateOnlyLayout = "2006-01-02"

func decodeTimeValue(raw json.RawMessage) *time.Time {
	s := decodeStringValue(raw)
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}
	t, err := time.Parse(dateOnlyLayout, s)
	if err != nil {
		return nil
	}
	return &t
}

// nestedAttributeValueWrapper spiegelt EIN Verschachtelungslevel eines Gruppen-Attribut-Unterfelds
// (z. B. amount.data.value, bankAccount1.data.iban) — LIVE VERIFIZIERT (2026-07-23,
// Documents.Upload/Get gegen Testkonto mit einer erfundenen Test-Rechnung): jedes Unterfeld von
// `data` ist selbst ein VOLLER Attribute-Wrapper ({"type":"DOUBLE","value":148.75,"source":
// "SYSTEM"} bzw. {"type":"TEXT","value":"DE0212...","source":"SYSTEM"}), NICHT der nackte Wert.
// API.md §5 deutete das mit "data trägt rekursiv dieselbe Wrapper-Struktur" bereits an, die
// ursprüngliche Implementierung (und das dazugehörige Beispiel `amount.data = {currency, value}`)
// hatte diese eine Verschachtelungsebene aber übersehen und griff direkt auf `data["value"]` als
// wäre es bereits der Rohwert zu — dadurch dekodierte Documents.Get bei einer echten,
// Fileee-analysierten Rechnung IMMER Amount.Value=0/Amount.Currency="" und leere
// BankAccount1-Felder, obwohl der Server die Werte korrekt geliefert hatte (stiller Datenverlust,
// kein Fehler sichtbar).
type nestedAttributeValueWrapper struct {
	Value json.RawMessage `json:"value"`
}

// unwrapNestedValue entpackt genau eine Verschachtelungsebene, falls raw ein Objekt mit
// "value"-Schlüssel ist (echtes Live-Wire-Format der Gruppen-Attribut-Unterfelder, s.o.). Ist raw
// KEIN solches Objekt (z. B. weil ein Aufrufer/Testfixture den ursprünglich angenommenen flachen
// Wert liefert, oder ein zukünftiger Endpunkt tatsächlich flach antwortet), wird raw unverändert
// zurückgegeben — fail-safe nach ADR-0003: eine falsche Annahme darf höchstens zu einem
// unveränderten Rohwert führen, nie zu einem zusätzlichen Datenverlust.
func unwrapNestedValue(raw json.RawMessage) json.RawMessage {
	var w nestedAttributeValueWrapper
	if err := json.Unmarshal(raw, &w); err == nil && len(w.Value) > 0 {
		return w.Value
	}
	return raw
}

func decodeMoneyGroup(data map[string]json.RawMessage) *Money {
	if data == nil {
		return nil
	}
	m := &Money{}
	if v, ok := data["currency"]; ok {
		m.Currency = decodeStringValue(unwrapNestedValue(v))
	}
	if v, ok := data["value"]; ok {
		var f float64
		_ = json.Unmarshal(unwrapNestedValue(v), &f)
		m.Value = f
	}
	return m
}

func decodeBankAccountGroup(data map[string]json.RawMessage) *BankAccount {
	if data == nil {
		return nil
	}
	b := &BankAccount{}
	if v, ok := data["iban"]; ok {
		b.IBAN = decodeStringValue(unwrapNestedValue(v))
	}
	if v, ok := data["bic"]; ok {
		b.BIC = decodeStringValue(unwrapNestedValue(v))
	}
	if v, ok := data["bank"]; ok {
		b.Bank = decodeStringValue(unwrapNestedValue(v))
	}
	if v, ok := data["account_holder"]; ok {
		b.AccountHolder = decodeStringValue(unwrapNestedValue(v))
	}
	return b
}

// DocumentAttributes bildet attributes.data ab (API.md §5). Unbekannte Schlüssel werden NICHT
// verworfen (ADR-0003) — RawExtra hält sie unverändert als json.RawMessage.
type DocumentAttributes struct {
	Title            string
	DocumentTypeID   string
	TagIDs           []string
	SenderID         string
	ReceiverID       string
	InvoiceDate      *time.Time
	IssueDate        *time.Time
	InvoiceDueDate   *time.Time
	InvoiceID        string
	Amount           *Money
	GrossIncome      *Money
	NetIncome        *Money
	CustomerID       string
	BankAccount1     *BankAccount
	PaymentReference string
	Payed            *bool
	ContentLanguage  string
	TotalPageCount   int
	MaxPageNr        int
	Read             *bool
	Reviewed         *bool
	Secured          *bool
	RawExtra         map[string]json.RawMessage
	rawOriginals     map[string]json.RawMessage
}

func (d *DocumentAttributes) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("fileee: attributes.data decode: %w", err)
	}
	*d = DocumentAttributes{
		RawExtra:     map[string]json.RawMessage{},
		rawOriginals: map[string]json.RawMessage{},
	}
	for key, val := range raw {
		var wrapper rawAttribute
		if err := json.Unmarshal(val, &wrapper); err != nil {
			d.RawExtra[key] = val
			continue
		}
		switch key {
		case "title":
			d.Title = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "documentTypeId":
			d.DocumentTypeID = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "senderId":
			d.SenderID = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "receiverId":
			d.ReceiverID = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "invoiceId":
			d.InvoiceID = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "paymentReference":
			d.PaymentReference = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "contentLanguage":
			d.ContentLanguage = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "customerId":
			d.CustomerID = decodeStringValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "tagIds":
			d.TagIDs = decodeStringSliceValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "invoiceDate":
			d.InvoiceDate = decodeTimeValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "issueDate":
			d.IssueDate = decodeTimeValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "invoiceDueDate":
			d.InvoiceDueDate = decodeTimeValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "read":
			d.Read = decodeBoolValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "reviewed":
			d.Reviewed = decodeBoolValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "secured":
			d.Secured = decodeBoolValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "payed":
			d.Payed = decodeBoolValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "totalPageCount":
			d.TotalPageCount = decodeIntValue(wrapper.Value)
			d.rawOriginals[key] = val
		case "maxPageNr":
			d.MaxPageNr = decodeIntValue(wrapper.Value)
			d.rawOriginals[key] = val
		// Gruppen-Attribute typisiert für Lesezugriff dekodieren UND das rohe Wrapper-JSON in
		// RawExtra bewahren: Der verschachtelte Wrapper (mit enumClassName, per-Feld source/modified)
		// lässt sich nicht verlustfrei rekonstruieren, daher wird er beim Update verbatim zurückgesendet.
		case "amount":
			d.Amount = decodeMoneyGroup(wrapper.Data)
			d.RawExtra[key] = val
		case "grossIncome":
			d.GrossIncome = decodeMoneyGroup(wrapper.Data)
			d.RawExtra[key] = val
		case "netIncome":
			d.NetIncome = decodeMoneyGroup(wrapper.Data)
			d.RawExtra[key] = val
		case "bankAccount1":
			d.BankAccount1 = decodeBankAccountGroup(wrapper.Data)
			d.RawExtra[key] = val
		default:
			d.RawExtra[key] = val
		}
	}
	return nil
}

func setSimpleString(out map[string]json.RawMessage, key, value string) {
	if value == "" {
		return
	}
	b, err := json.Marshal(struct {
		Value string `json:"value"`
		Type  string `json:"type"`
	}{value, "TEXT"})
	if err == nil {
		out[key] = b
	}
}

func setSimpleBool(out map[string]json.RawMessage, key string, value *bool) {
	if value == nil {
		return
	}
	b, err := json.Marshal(struct {
		Value bool   `json:"value"`
		Type  string `json:"type"`
	}{*value, "BOOLEAN"})
	if err == nil {
		out[key] = b
	}
}

func setSimpleInt(out map[string]json.RawMessage, key string, value int) {
	if value == 0 {
		return
	}
	b, err := json.Marshal(struct {
		Value int    `json:"value"`
		Type  string `json:"type"`
	}{value, "INTEGER"})
	if err == nil {
		out[key] = b
	}
}

func setSimpleTime(out map[string]json.RawMessage, key string, value *time.Time) {
	if value == nil {
		return
	}
	b, err := json.Marshal(struct {
		Value string `json:"value"`
		Type  string `json:"type"`
	}{value.Format("2006-01-02"), "DATE"})
	if err == nil {
		out[key] = b
	}
}

func setListStrings(out map[string]json.RawMessage, key string, value []string) {
	if len(value) == 0 {
		return
	}
	b, err := json.Marshal(struct {
		Value         []string `json:"value"`
		ContainedType string   `json:"containedType"`
		Type          string   `json:"type"`
	}{value, "TEXT", "LIST"})
	if err == nil {
		out[key] = b
	}
}

func patchWrapperValue(orig json.RawMessage, defaultType, defaultContainedType string, newVal any) (json.RawMessage, bool) {
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(orig, &m); err != nil {
		return nil, false
	}
	vb, err := json.Marshal(newVal)
	if err != nil {
		return nil, false
	}
	m["value"] = vb
	if _, ok := m["type"]; !ok && defaultType != "" {
		tb, _ := json.Marshal(defaultType)
		m["type"] = tb
	}
	if _, ok := m["containedType"]; !ok && defaultContainedType != "" {
		cb, _ := json.Marshal(defaultContainedType)
		m["containedType"] = cb
	}
	sb, _ := json.Marshal("USER")
	m["source"] = sb
	mb, _ := json.Marshal(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	m["modified"] = mb
	out, err := json.Marshal(m)
	if err != nil {
		return nil, false
	}
	return out, true
}

func mergeSimpleString(out, originals map[string]json.RawMessage, key, value string) {
	if orig, ok := originals[key]; ok {
		var w rawAttribute
		if err := json.Unmarshal(orig, &w); err == nil && decodeStringValue(w.Value) == value {
			out[key] = orig
			return
		}
		if value == "" {
			return
		}
		if patched, ok := patchWrapperValue(orig, "TEXT", "", value); ok {
			out[key] = patched
			return
		}
	}
	setSimpleString(out, key, value)
}

func mergeSimpleBool(out, originals map[string]json.RawMessage, key string, value *bool) {
	if orig, ok := originals[key]; ok {
		var w rawAttribute
		if err := json.Unmarshal(orig, &w); err == nil {
			origVal := decodeBoolValue(w.Value)
			if (origVal == nil && value == nil) || (origVal != nil && value != nil && *origVal == *value) {
				out[key] = orig
				return
			}
		}
		if value == nil {
			return
		}
		if patched, ok := patchWrapperValue(orig, "BOOLEAN", "", *value); ok {
			out[key] = patched
			return
		}
	}
	setSimpleBool(out, key, value)
}

func mergeSimpleInt(out, originals map[string]json.RawMessage, key string, value int) {
	if orig, ok := originals[key]; ok {
		var w rawAttribute
		if err := json.Unmarshal(orig, &w); err == nil && decodeIntValue(w.Value) == value {
			out[key] = orig
			return
		}
		if value == 0 {
			return
		}
		if patched, ok := patchWrapperValue(orig, "INTEGER", "", value); ok {
			out[key] = patched
			return
		}
	}
	setSimpleInt(out, key, value)
}

func mergeSimpleTime(out, originals map[string]json.RawMessage, key string, value *time.Time) {
	if orig, ok := originals[key]; ok {
		var w rawAttribute
		if err := json.Unmarshal(orig, &w); err == nil {
			origVal := decodeTimeValue(w.Value)
			if (origVal == nil && value == nil) || (origVal != nil && value != nil && origVal.Equal(*value)) {
				out[key] = orig
				return
			}
		}
		if value == nil {
			return
		}
		if patched, ok := patchWrapperValue(orig, "DATE", "", value.Format("2006-01-02")); ok {
			out[key] = patched
			return
		}
	}
	setSimpleTime(out, key, value)
}

func mergeListStrings(out, originals map[string]json.RawMessage, key string, value []string) {
	if orig, ok := originals[key]; ok {
		var w rawAttribute
		if err := json.Unmarshal(orig, &w); err == nil && slices.Equal(decodeStringSliceValue(w.Value), value) {
			out[key] = orig
			return
		}
		if len(value) == 0 {
			return
		}
		if patched, ok := patchWrapperValue(orig, "LIST", "TEXT", value); ok {
			out[key] = patched
			return
		}
	}
	setListStrings(out, key, value)
}

func (d DocumentAttributes) MarshalJSON() ([]byte, error) {
	out := map[string]json.RawMessage{}
	for k, v := range d.RawExtra {
		out[k] = v
	}
	mergeSimpleString(out, d.rawOriginals, "title", d.Title)
	mergeSimpleString(out, d.rawOriginals, "documentTypeId", d.DocumentTypeID)
	mergeSimpleString(out, d.rawOriginals, "senderId", d.SenderID)
	mergeSimpleString(out, d.rawOriginals, "receiverId", d.ReceiverID)
	mergeSimpleString(out, d.rawOriginals, "invoiceId", d.InvoiceID)
	mergeSimpleString(out, d.rawOriginals, "paymentReference", d.PaymentReference)
	mergeSimpleString(out, d.rawOriginals, "contentLanguage", d.ContentLanguage)
	mergeSimpleString(out, d.rawOriginals, "customerId", d.CustomerID)
	mergeListStrings(out, d.rawOriginals, "tagIds", d.TagIDs)
	mergeSimpleTime(out, d.rawOriginals, "invoiceDate", d.InvoiceDate)
	mergeSimpleTime(out, d.rawOriginals, "issueDate", d.IssueDate)
	mergeSimpleTime(out, d.rawOriginals, "invoiceDueDate", d.InvoiceDueDate)
	mergeSimpleBool(out, d.rawOriginals, "read", d.Read)
	mergeSimpleBool(out, d.rawOriginals, "reviewed", d.Reviewed)
	mergeSimpleBool(out, d.rawOriginals, "secured", d.Secured)
	mergeSimpleBool(out, d.rawOriginals, "payed", d.Payed)
	mergeSimpleInt(out, d.rawOriginals, "totalPageCount", d.TotalPageCount)
	mergeSimpleInt(out, d.rawOriginals, "maxPageNr", d.MaxPageNr)
	// Gruppen-Attribute (amount/grossIncome/netIncome/bankAccount1) werden verbatim aus RawExtra
	// emittiert (siehe UnmarshalJSON) — kein verlustbehaftetes Rekonstruieren aus den typisierten
	// Feldern.
	return json.Marshal(out)
}

// Money ist ein Geldbetrag mit ISO-Währungscode.
type Money struct {
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
}

// BankAccount ist eine aus einem Dokument extrahierte Bankverbindung.
type BankAccount struct {
	IBAN          string `json:"iban"`
	BIC           string `json:"bic"`
	Bank          string `json:"bank"`
	AccountHolder string `json:"account_holder"`
}

// UploadAttribute beschreibt Herkunft und Metadaten eines hochgeladenen Dokuments.
type UploadAttribute struct {
	OriginalFileName string                     `json:"originalFileName"`
	OriginalFileType string                     `json:"originalFileType"`
	SourceName       string                     `json:"sourceName"`
	UploadDate       string                     `json:"uploadDate"`
	NewUpload        bool                       `json:"newUpload"`
	UploadMetaData   map[string]json.RawMessage `json:"uploadMetaData"`
}

// Tag ist ein Schlagwort, mit dem Dokumente kategorisiert werden.
type Tag struct {
	ID              string `json:"id"`
	Version         int64  `json:"version"`
	Created         string `json:"created"`
	Modified        string `json:"modified"`
	Deleted         bool   `json:"deleted"`
	Name            string `json:"name"`
	ColorCode       string `json:"colorCode"`
	DocumentCounter int    `json:"documentCounter"`
	LastAdded       string `json:"lastAdded"`
}

// CompanyAttributes bildet company.attributes.data ab (API.md §4.5) — ausschließlich
// Listen-Attribute im aktuellen Scope, Rest bleibt in RawExtra (ADR-0003).
type CompanyAttributes struct {
	IBANs        []string
	VATIDs       []string
	Emails       []string
	PhoneNumbers []string
	Websites     []string
	GermanTaxIDs []string
	RawExtra     map[string]json.RawMessage
}

func (c *CompanyAttributes) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("fileee: company attributes.data decode: %w", err)
	}
	*c = CompanyAttributes{RawExtra: map[string]json.RawMessage{}}
	for key, val := range raw {
		var wrapper rawAttribute
		if err := json.Unmarshal(val, &wrapper); err != nil {
			c.RawExtra[key] = val
			continue
		}
		switch key {
		case "ibans":
			c.IBANs = decodeStringSliceValue(wrapper.Value)
		case "vatIds":
			c.VATIDs = decodeStringSliceValue(wrapper.Value)
		case "emails":
			c.Emails = decodeStringSliceValue(wrapper.Value)
		case "phoneNumbers":
			c.PhoneNumbers = decodeStringSliceValue(wrapper.Value)
		case "websites":
			c.Websites = decodeStringSliceValue(wrapper.Value)
		case "germanTaxIds":
			c.GermanTaxIDs = decodeStringSliceValue(wrapper.Value)
		default:
			c.RawExtra[key] = val
		}
	}
	return nil
}

func (c CompanyAttributes) MarshalJSON() ([]byte, error) {
	out := map[string]json.RawMessage{}
	for k, v := range c.RawExtra {
		out[k] = v
	}
	setListStrings(out, "ibans", c.IBANs)
	setListStrings(out, "vatIds", c.VATIDs)
	setListStrings(out, "emails", c.Emails)
	setListStrings(out, "phoneNumbers", c.PhoneNumbers)
	setListStrings(out, "websites", c.Websites)
	setListStrings(out, "germanTaxIds", c.GermanTaxIDs)
	return json.Marshal(out)
}

// Company (API.md §4.5) — Attributes wird analog Document über attributes.data genestet.
type Company struct {
	ID              string            `json:"id"`
	Version         int64             `json:"version"`
	Created         string            `json:"created"`
	Modified        string            `json:"modified"`
	Deleted         bool              `json:"deleted"`
	CompanyName     string            `json:"companyName"`
	ContactType     string            `json:"contactType"`
	ContactStatus   string            `json:"contactStatus"`
	DocumentCounter int               `json:"documentCounter"`
	Connected       bool              `json:"connected"`
	FromUserDB      bool              `json:"fromUserDb"`
	Attributes      CompanyAttributes `json:"-"`
	HasLogo         bool              `json:"hasLogo"`
}

func (c *Company) UnmarshalJSON(data []byte) error {
	type shadow Company
	aux := struct {
		Attributes documentAttributesEnvelopeCompany `json:"attributes"`
		*shadow
	}{shadow: (*shadow)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("fileee: company decode: %w", err)
	}
	c.Attributes = aux.Attributes.Data
	return nil
}

func (c Company) MarshalJSON() ([]byte, error) {
	type shadow Company
	aux := struct {
		Attributes documentAttributesEnvelopeCompany `json:"attributes"`
		shadow
	}{
		Attributes: documentAttributesEnvelopeCompany{Data: c.Attributes},
		shadow:     shadow(c),
	}
	return json.Marshal(aux)
}

type documentAttributesEnvelopeCompany struct {
	Data CompanyAttributes `json:"data"`
}

// Address ist eine Postanschrift eines Kontakts.
type Address struct {
	Street        string `json:"street"`
	SecondLine    string `json:"secondLine"`
	ZipCode       string `json:"zipCode"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	CountryLocale string `json:"countryLocale"`
}

// Contact (API.md §4.6) — flache Struktur, kein attributes.data-Wrapper.
type Contact struct {
	ID                   string        `json:"id"`
	Version              int64         `json:"version"`
	Created              string        `json:"created"`
	Modified             string        `json:"modified"`
	Deleted              bool          `json:"deleted"`
	CompanyID            string        `json:"companyId"`
	FirstName            string        `json:"firstName"`
	LastName             string        `json:"lastName"`
	CompanyName          string        `json:"companyName"`
	Email                string        `json:"email"`
	PhoneNumber          string        `json:"phoneNumber"`
	FaxNumber            string        `json:"faxNumber"`
	URL                  string        `json:"url"`
	SupportURL           string        `json:"supportURL"`
	UserPortalURL        string        `json:"userPortalURL"`
	Address              Address       `json:"address"`
	ContactType          ContactType   `json:"contactType"`
	ContactStatus        ContactStatus `json:"contactStatus"`
	ConnectedToOtherUser bool          `json:"connectedToOtherUser"`
	FromUserDB           bool          `json:"fromUserDb"`
	DocumentCounter      int           `json:"documentCounter"`
}

// DocumentType (API.md §4.7) — i18nDictionary bleibt roh, da serverseitig dynamisch (§9 Punkt g).
type DocumentType struct {
	ID                 string                     `json:"id"`
	Version            int64                      `json:"version"`
	Created            string                     `json:"created"`
	Modified           string                     `json:"modified"`
	Deleted            bool                       `json:"deleted"`
	I18NName           string                     `json:"i18NName"`
	I18nDictionary     map[string]json.RawMessage `json:"i18nDictionary"`
	DocumentTypeScheme string                     `json:"documentTypeScheme"`
	DocumentCounter    int                        `json:"documentCounter"`
}

// AccountStatus (API.md §2.9, GET /api/f/account-status — Domain-Form, siehe accountStatusWire
// in client.go für die Wire-Form-Übersetzung).
type AccountStatus struct {
	AccountTypeID      string
	SubscriptionName   string
	SubscriptionFreq   string
	SubscriptionAmount float64
	PayedUntil         *time.Time
	NextLicenseRefill  *time.Time
	Problem            string
}
