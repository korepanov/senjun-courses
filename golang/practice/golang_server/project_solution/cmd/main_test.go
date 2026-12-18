package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"server.com/internal/router"
)

func TestPlay(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"rock", `{"move":"rock"}`, http.StatusOK},
		{"paper", `{"move":"paper"}`, http.StatusOK},
		{"scissors", `{"move":"scissors"}`, http.StatusOK},
		{"invalid move", `{"move":"apple"}`, http.StatusBadRequest},
		{"invalid json", `{bad`, http.StatusBadRequest},
		{"empty body", ``, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/play", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.Play(w, req) // вызываем handler напрямую

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}
