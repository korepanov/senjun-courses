package router

import (
	"encoding/json"
	"net/http"

	"server.com/internal/player"
	"server.com/internal/tools"
)

func Index(w http.ResponseWriter, r *http.Request) {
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

func Play(w http.ResponseWriter, r *http.Request) {
	var in player.PlayRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		tools.WriteError(w, http.StatusBadRequest,
			"invalid json")
		return
	}
	if !player.ValidMove(in.Move) {
		tools.WriteError(w, http.StatusBadRequest,
			"move must be rock, paper or scissors")
		return
	}

	serverMove := player.RandomMove()
	result := player.Judge(in.Move, serverMove)

	tools.WriteJSON(w, http.StatusOK, map[string]string{
		"player": in.Move,
		"server": serverMove,
		"result": result, // "win", "lose", "draw"
	})
}
