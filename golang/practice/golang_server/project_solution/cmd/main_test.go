package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"server.com/internal/router"
	"server.com/internal/tools"
)

func TestLogging(t *testing.T) {
	mux := newMux()
	handler := tools.Logging(mux)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"404", "GET", "/nope", "", http.StatusNotFound},
		{"200 главная", "GET", "/", "", http.StatusOK},
		{"405 не тот метод", "GET", "/play", "", http.StatusMethodNotAllowed},
		{"400 невалидный json", "POST", "/play", `{bad`, http.StatusBadRequest},
		{"200 play", "POST", "/play", `{"move":"rock"}`, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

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
