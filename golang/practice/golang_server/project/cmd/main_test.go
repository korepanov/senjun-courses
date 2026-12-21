package main

import (
	"encoding/json"
	"fmt"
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

func TestMovesHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/moves", nil)
	w := httptest.NewRecorder()

	router.MovesHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var resp struct {
		Moves []string `json:"moves"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(resp.Moves) != 3 {
		t.Fatalf("moves = %v, want 3 items", resp.Moves)
	}

	// проверяем, что все три хода присутствуют
	want := map[string]bool{"rock": true, "paper": true, "scissors": true}
	for _, m := range resp.Moves {
		if !want[m] {
			t.Errorf("unexpected move %q", m)
		}
		delete(want, m)
	}
	if len(want) != 0 {
		t.Errorf("missing moves: %v", want)
	}
}

func TestStatsHandler(t *testing.T) {
	tests := []struct {
		name       string
		player     string
		server     string
		wantStatus int
		wantResult string
	}{
		// все 9 комбинаций — проверяем judge через HTTP
		{"rock vs rock", "rock", "rock", http.StatusOK, "draw"},
		{"rock vs paper", "rock", "paper", http.StatusOK, "lose"},
		{"rock vs scissors", "rock", "scissors", http.StatusOK, "win"},
		{"paper vs rock", "paper", "rock", http.StatusOK, "win"},
		{"paper vs paper", "paper", "paper", http.StatusOK, "draw"},
		{"paper vs scissors", "paper", "scissors", http.StatusOK, "lose"},
		{"scissors vs rock", "scissors", "rock", http.StatusOK, "lose"},
		{"scissors vs paper", "scissors", "paper", http.StatusOK, "win"},
		{"scissors vs scissors", "scissors", "scissors", http.StatusOK, "draw"},

		// ошибки
		{"invalid player", "apple", "rock", http.StatusBadRequest, ""},
		{"invalid server", "rock", "apple", http.StatusBadRequest, ""},
		{"both invalid", "apple", "spock", http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// используем mux, чтобы PathValue заполнился
			mux := newMux()
			req := httptest.NewRequest("GET",
				fmt.Sprintf("/api/stats/%s/%s", tt.player, tt.server), nil)
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var resp map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("invalid json: %v", err)
				}
				if resp["player"] != tt.player {
					t.Errorf("player = %q, want %q", resp["player"], tt.player)
				}
				if resp["server"] != tt.server {
					t.Errorf("server = %q, want %q", resp["server"], tt.server)
				}
				if resp["result"] != tt.wantResult {
					t.Errorf("result = %q, want %q", resp["result"], tt.wantResult)
				}
			} else {
				// при ошибке — формат {"error":"..."}
				var resp map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("invalid json: %v", err)
				}
				if resp["error"] == "" {
					t.Errorf("expected error field, got %v", resp)
				}
			}
		})
	}
}
