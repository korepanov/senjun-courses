// router содержит рауты веб-севера.
package router

import (
	"encoding/json"
	"net/http"

	"server.com/internal/game"
	"server.com/internal/tools"
)

// Index возвращает главную страницу.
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

/*
Play принимает в r.Body ход клиента в виде json.

Возможные варианты:

	{"move":"rock"}
	{"move":"paper"}
	{"move":"scissors"}

После этого компьютер делает ход и отправляет результат в w
с точки зрения клиента, например:

	{"player":"rock","result":"lose","server":"paper"}
	{"player":"paper","result":"win","server":"rock"}
	{"player":"scissors","result":"draw","server":"scissors"}
*/
func Play(w http.ResponseWriter, r *http.Request) {
	var in game.PlayRequest
	const maxBytes = 1 << 10
	/*
		Ограничиваем входной запрос 1024 байтами.
		Так делают для безопасности, чтобы
		клиент не передал слишком большие данные.
	*/
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	/*
		Разбираем json как поток, без необходимости иметь
		его целиком в памяти. В данном случае это эффективнее,
		чем использовать Unmarshal.
	*/
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		tools.WriteError(w, http.StatusBadRequest,
			"invalid json")
		return
	}
	if !game.ValidMove(in.Move) {
		tools.WriteError(w, http.StatusBadRequest,
			"move must be rock, paper or scissors")
		return
	}

	serverMove := game.RandomMove()
	result := game.Judge(in.Move, serverMove)

	tools.WriteJSON(w, http.StatusOK, map[string]string{
		"player": string(in.Move),
		"server": string(serverMove),
		"result": string(result),
	})
}

// MovesHandler возвращает список допустимых ходов.
func MovesHandler(w http.ResponseWriter, r *http.Request) {
	tools.WriteJSON(w, http.StatusOK, map[string]any{
		"moves": game.Moves,
	})
}

// StatsHandler возвращает результат для пары ходов player vs server.
func StatsHandler(w http.ResponseWriter, r *http.Request) {
	player := game.Object(r.PathValue("player"))
	server := game.Object(r.PathValue("server"))

	if !game.ValidMove(player) {
		tools.WriteError(w, http.StatusBadRequest,
			"player move must be rock, paper or scissors")
		return
	}
	if !game.ValidMove(server) {
		tools.WriteError(w, http.StatusBadRequest,
			"server move must be rock, paper or scissors")
		return
	}

	tools.WriteJSON(w, http.StatusOK, map[string]string{
		"player": string(player),
		"server": string(server),
		"result": string(game.Judge(player, server)),
	})
}
