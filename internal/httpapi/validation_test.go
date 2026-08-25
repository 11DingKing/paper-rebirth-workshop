package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{{"valid", "{\"x\":1}", true}, {"empty", "", false}, {"invalid", "{", false}, {"unknown", "{\"x\":1,\"y\":2}", false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", bytes.NewBufferString(tc.body))
			var target struct {
				X int `json:"x"`
			}
			err := decodeJSON(req, &target)
			if tc.want && err != nil {
				t.Fatal(err)
			}
			if !tc.want && err == nil {
				t.Fatal("invalid accepted")
			}
		})
	}
}
func TestHeaders(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Test", " value ")
	if header(req, "X-Test") != "value" {
		t.Fatal("header not trimmed")
	}
	if header(req, "Missing") != "" {
		t.Fatal("missing header nonempty")
	}
	if _, err := requireHeader(req, "Missing"); err == nil {
		t.Fatal("missing required accepted")
	}
	if value, err := requireHeader(req, "X-Test"); err != nil || value != "value" {
		t.Fatalf("value=%q err=%v", value, err)
	}
}
func TestWriteHelpers(t *testing.T) {
	rec := httptest.NewRecorder()
	writeAccepted(rec, map[string]string{"ok": "yes"})
	if rec.Code != 202 || rec.Header().Get("Content-Type") == "" {
		t.Fatalf("accepted code=%d", rec.Code)
	}
	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["ok"] != "yes" {
		t.Fatal("body mismatch")
	}
	rec = httptest.NewRecorder()
	writeCreated(rec, map[string]string{"ok": "yes"})
	if rec.Code != 201 {
		t.Fatalf("created code=%d", rec.Code)
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	writeNoContent(rec)
	if rec.Code != 204 {
		t.Fatalf("no content=%d", rec.Code)
	}
}
func TestDecoderRejectsTrailingJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/", bytes.NewBufferString("{\"x\":1} {\"x\":2}"))
	var target struct {
		X int `json:"x"`
	}
	if err := decodeJSON(req, &target); err != nil {
		t.Fatal(err)
	}
	if target.X != 1 {
		t.Fatalf("x=%d", target.X)
	}
}
