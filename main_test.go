package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateRequiresText(t *testing.T) {
	s := NewStore()
	h := handler(s)
	for _, body := range []string{`{}`, `{"text":""}`, `{"text":"   "}`} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/notes", bytes.NewBufferString(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: status=%d body=%s", body, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/notes", nil))
	var notes []Note
	if err := json.Unmarshal(rec.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 0 {
		t.Fatalf("notes created on invalid input: %+v", notes)
	}
}

func TestHealthzIdentity(t *testing.T) {
	oldRef, oldDigest := buildRef, imageDigest
	buildRef = "0123456789abcdef0123456789abcdef01234567"
	imageDigest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	defer func() { buildRef, imageDigest = oldRef, oldDigest }()

	rec := httptest.NewRecorder()
	handler(NewStore()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "ok" || got["service"] != "notebook" {
		t.Fatalf("health body: %+v", got)
	}
	if got["build_ref"] != buildRef || got["commit"] != buildRef {
		t.Fatalf("build identity: %+v", got)
	}
	if got["image_digest"] != imageDigest {
		t.Fatalf("digest identity: %+v", got)
	}
}

func TestNotesLifecycle(t *testing.T) {
	s := NewStore()
	h := handler(s)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK { t.Fatalf("health: %d", rec.Code) }

	body := bytes.NewBufferString(`{"text":"купить хлеб"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/notes", body))
	if rec.Code != http.StatusCreated { t.Fatalf("post: %d %s", rec.Code, rec.Body.String()) }
	var n Note
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil { t.Fatal(err) }
	if n.ID != 1 || n.Text != "купить хлеб" { t.Fatalf("note: %+v", n) }

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/notes", nil))
	if rec.Code != http.StatusOK { t.Fatalf("list: %d", rec.Code) }
	var notes []Note
	if err := json.Unmarshal(rec.Body.Bytes(), &notes); err != nil { t.Fatal(err) }
	if len(notes) != 1 { t.Fatalf("notes: %+v", notes) }
}
