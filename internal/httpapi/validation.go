package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type decoder struct{ r *http.Request }

func decodeJSON(r *http.Request, target any) error {
	if r.Body == nil {
		return fmt.Errorf("body is required")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}
	return nil
}
func header(r *http.Request, name string) string { return strings.TrimSpace(r.Header.Get(name)) }
func requireHeader(r *http.Request, name string) (string, error) {
	value := header(r, name)
	if value == "" {
		return "", fmt.Errorf("header %s is required", name)
	}
	return value, nil
}
func writeAccepted(w http.ResponseWriter, v any) { writeJSON(w, http.StatusAccepted, v) }
func writeCreated(w http.ResponseWriter, v any)  { writeJSON(w, http.StatusCreated, v) }
func writeNoContent(w http.ResponseWriter)       { w.WriteHeader(http.StatusNoContent) }
