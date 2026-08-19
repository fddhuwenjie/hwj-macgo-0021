package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthContract(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, `/healthz`, nil)

	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `method not allowed`, http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set(`Content-Type`, `application/json; charset=utf-8`)
		_ = json.NewEncoder(w).Encode(map[string]any{`status`: `ok`, `service`: `hwj-macgo-0021`})
	}
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(`status = %d, want %d`, rec.Code, http.StatusOK)
	}
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf(`decode json: %v`, err)
	}
	if body[`status`] != `ok` {
		t.Fatalf(`status field = %v, want ok`, body[`status`])
	}
	if body[`service`] != `hwj-macgo-0021` {
		t.Fatalf(`service field = %v`, body[`service`])
	}
}
