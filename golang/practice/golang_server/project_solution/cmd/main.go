package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"slices"
	"time"
)

var moves = []string{"rock", "paper", "scissors"}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", index)
	mux.HandleFunc("POST /play", play)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      logging(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Println("RPS запущен на http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!doctype html><html lang="ru"><head><meta charset="utf-8">
<title>Камень-ножницы-бумага</title></head><body>
<h1>Камень-ножницы-бумага</h1>
<button onclick="play('rock')">Камень</button>
<button onclick="play('paper')">Бумага</button>
<button onclick="play('scissors')">Ножницы</button>
<p id="msg"></p>
<script>
const moveNames = { rock: 'Камень', paper: 'Бумага', scissors: 'Ножницы' };
const resultNames = { win: 'вы победили', lose: 'вы проиграли', draw: 'ничья' };

async function play(move) {
  const r = await fetch('/play', {
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({move})
  });
  const j = await r.json();
  document.getElementById('msg').textContent =
    'Вы: ' + moveNames[j.player] +
    ', сервер: ' + moveNames[j.server] +
    ' → ' + resultNames[j.result];
}
</script></body></html>`))
}

type playRequest struct {
	Move string `json:"move"`
}

func play(w http.ResponseWriter, r *http.Request) {
	var in playRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !validMove(in.Move) {
		writeError(w, http.StatusBadRequest, "move must be rock, paper or scissors")
		return
	}

	serverMove := randomMove()
	result := judge(in.Move, serverMove)

	writeJSON(w, http.StatusOK, map[string]string{
		"player": in.Move,
		"server": serverMove,
		"result": result, // "win", "lose", "draw"
	})
}

func validMove(m string) bool {
	return slices.Contains(moves, m)
}

func randomMove() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(moves))))
	return moves[n.Int64()]
}

// judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func judge(player, server string) string {
	if player == server {
		return "draw"
	}
	// Пары, где игрок побеждает: rock>scissors, scissors>paper, paper>rock
	wins := map[string]string{
		"rock":     "scissors",
		"scissors": "paper",
		"paper":    "rock",
	}
	if wins[player] == server {
		return "win"
	}
	return "lose"
}

// --- утилиты ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
