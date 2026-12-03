package fileee

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// TestDocumentUpdate_PreservesGroupAttributes: ein Dokument mit einem Gruppen-Attribut (amount)
// muss beim Update den amount-Wrapper VERBATIM zurücksenden — die typisierte Dekodierung darf ihn
// nicht mit einem ungültigen Format (type "AttributeGroup") überschreiben. Ein geänderter Titel
// wird dabei mitgesendet.
func TestDocumentUpdate_PreservesGroupAttributes(t *testing.T) {
	docJSON := `{
		"id":"d1","version":3,"status":"CLASSIFIED",
		"attributes":{"type":"COMPOSED","source":"USER","modified":"2026-07-24T00:00:00.000Z","data":{
			"title":{"value":"Alt","type":"TEXT","source":"USER","modified":"2026-07-24T00:00:00.000Z"},
			"amount":{"type":"COMPOSED","attributeGroup":"COMPOSED","source":"SYSTEM","modified":"2026-07-24T00:00:00.000Z","data":{
				"currency":{"value":"EUR","type":"ENUMERATION","source":"SYSTEM","modified":"2026-07-24T00:00:00.000Z","enumClassName":"io.fileee.Currency"},
				"value":{"value":148.75,"type":"DOUBLE","source":"SYSTEM","modified":"2026-07-24T00:00:00.000Z"}
			}}
		}}
	}`
	var captured map[string]any
	srv := newMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && r.URL.Path == "/api/documents/rest/d1" {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &captured)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"id":"d1","version":4}`))
			return
		}
		jsonHandler(t, ensureSessionRoutes())(w, r)
	}))
	c := newTestClientAgainstMockServer(t, srv)

	var doc Document
	if err := json.Unmarshal([]byte(docJSON), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Attributes.Amount == nil || doc.Attributes.Amount.Currency != "EUR" {
		t.Fatalf("amount nicht typisiert dekodiert: %+v", doc.Attributes.Amount)
	}
	doc.Attributes.Title = "Neu"

	if _, err := c.Documents.Update(context.Background(), &doc); err != nil {
		t.Fatalf("Update: %v", err)
	}

	attrs, _ := captured["attributes"].(map[string]any)
	data, _ := attrs["data"].(map[string]any)
	// Titel geändert:
	title, _ := data["title"].(map[string]any)
	if title["value"] != "Neu" {
		t.Errorf("title.value = %v, erwartet Neu", title["value"])
	}
	// amount verbatim: type COMPOSED (NICHT AttributeGroup), enumClassName erhalten:
	amount, _ := data["amount"].(map[string]any)
	if amount["type"] != "COMPOSED" {
		t.Errorf("amount.type = %v, erwartet COMPOSED (nicht AttributeGroup)", amount["type"])
	}
	adata, _ := amount["data"].(map[string]any)
	currency, _ := adata["currency"].(map[string]any)
	if currency["enumClassName"] != "io.fileee.Currency" {
		t.Errorf("amount.data.currency.enumClassName ging verloren: %v", currency["enumClassName"])
	}
	if currency["value"] != "EUR" {
		t.Errorf("amount.data.currency.value = %v, erwartet EUR", currency["value"])
	}
}

func TestDocumentUpdate_LosslessEnvelopeAndUnchangedAttributes(t *testing.T) {
	docJSON := `{
		"id":"d2","version":0,"status":"CLASSIFIED",
		"attributes":{"type":"COMPOSED","attributeGroup":"COMPOSED","source":"SYSTEM","modified":"2024-12-15T22:25:07.560Z","data":{
			"title":{"value":"Alt","type":"TEXT","source":"SYSTEM","modified":"2024-12-15T22:25:07.560Z"},
			"senderId":{"value":"company-1","type":"TEXT","source":"SYSTEM","modified":"2024-12-15T22:25:07.560Z"},
			"receiverId":{"value":"user-1","type":"TEXT","source":"SYSTEM","modified":"2024-12-15T22:25:07.560Z"},
			"tagIds":{"value":[],"containedType":"TEXT","type":"LIST","source":"USER","modified":"2024-12-15T22:25:07.560Z"},
			"read":{"value":false,"type":"BOOLEAN","source":"USER","modified":"2024-12-15T22:25:07.560Z"}
		}}
	}`
	var captured map[string]any
	srv := newMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && r.URL.Path == "/api/documents/rest/d2" {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &captured)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"id":"d2","version":1}`))
			return
		}
		jsonHandler(t, ensureSessionRoutes())(w, r)
	}))
	c := newTestClientAgainstMockServer(t, srv)

	var doc Document
	if err := json.Unmarshal([]byte(docJSON), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	tr := true
	doc.Attributes.Read = &tr
	doc.Attributes.Title = "Neu"

	if _, err := c.Documents.Update(context.Background(), &doc); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if _, hasType := captured["type"]; hasType {
		t.Errorf("unexpected top-level type emitted: %v", captured["type"])
	}
	if _, hasShare := captured["shareInformation"]; hasShare {
		t.Errorf("unexpected top-level shareInformation emitted: %v", captured["shareInformation"])
	}

	attrs, _ := captured["attributes"].(map[string]any)
	if attrs["type"] != "COMPOSED" || attrs["attributeGroup"] != "COMPOSED" || attrs["source"] != "SYSTEM" {
		t.Errorf("outer attributes envelope lost metadata: %+v", attrs)
	}
	data, _ := attrs["data"].(map[string]any)

	sender, _ := data["senderId"].(map[string]any)
	if sender["source"] != "SYSTEM" || sender["modified"] != "2024-12-15T22:25:07.560Z" {
		t.Errorf("senderId wrapper metadata lost: %+v", sender)
	}
	tags, _ := data["tagIds"].(map[string]any)
	if tags["type"] != "LIST" || tags["containedType"] != "TEXT" || tags["source"] != "USER" {
		t.Errorf("empty tagIds wrapper lost: %+v", tags)
	}
	read, _ := data["read"].(map[string]any)
	if read["value"] != true || read["type"] != "BOOLEAN" || read["source"] != "USER" {
		t.Errorf("read wrapper incorrect after patch: %+v", read)
	}
	title, _ := data["title"].(map[string]any)
	if title["value"] != "Neu" || title["type"] != "TEXT" || title["source"] != "USER" {
		t.Errorf("title wrapper incorrect after patch: %+v", title)
	}
}

func TestDocumentUpdate_PreservesUploadAttributeExtraFields(t *testing.T) {
	docJSON := `{
		"id":"d3","version":0,"created":"2024-12-15T22:25:07.123Z","modified":"2024-12-15T22:25:07.560Z",
		"deleted":false,"status":"CLASSIFIED",
		"pages":[{"id":"p1","imageVersion":2,"contentVersion":7}],
		"uploadAttribute":{"originalFileType":"JPG","newUpload":true,"connectType":"EMAIL","sourceId":"src-1","sourceAccountId":"acc-1","sourceAccountName":"Inbox","mergedDocuments":{"a":1}},
		"sharedSpaceIds":[],
		"forbiddenActions":[],
		"attributes":{"type":"COMPOSED","attributeGroup":"COMPOSED","source":"SYSTEM","modified":"2024-12-15T22:25:07.560Z","data":{
			"read":{"value":false,"type":"BOOLEAN","source":"USER","modified":"2024-12-15T22:25:07.560Z"}
		}}
	}`
	var captured map[string]any
	srv := newMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && r.URL.Path == "/api/documents/rest/d3" {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &captured)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"id":"d3","version":1}`))
			return
		}
		jsonHandler(t, ensureSessionRoutes())(w, r)
	}))
	c := newTestClientAgainstMockServer(t, srv)

	var doc Document
	if err := json.Unmarshal([]byte(docJSON), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	tr := true
	doc.Attributes.Read = &tr
	if _, err := c.Documents.Update(context.Background(), &doc); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if captured["created"] != "2024-12-15T22:25:07.123Z" {
		t.Errorf("created timestamp altered: %v", captured["created"])
	}
	ua, _ := captured["uploadAttribute"].(map[string]any)
	for _, key := range []string{"connectType", "sourceId", "sourceAccountId", "sourceAccountName", "mergedDocuments"} {
		if _, ok := ua[key]; !ok {
			t.Errorf("uploadAttribute.%s was dropped on round-trip: %+v", key, ua)
		}
	}
}
