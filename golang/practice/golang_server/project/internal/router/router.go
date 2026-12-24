// router содержит рауты веб-севера.
package router

import (
	"net/http"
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
	// Ваш код здесь

	/*
		Вам нужно разобрать тело запроса в game.PlayRequest
		Затем сделать случайный ход и отправить результат.
	*/
}

/*
MovesHandler по адресу /api/moves
пишет список допустимых ходов:

	{"moves":["rock","paper","scissors"]}
*/
func MovesHandler(w http.ResponseWriter, r *http.Request) {
	// Ваш код здесь
}

/*
StatsHandler пишет результат
для пары ходов player vs server,
например, по адресу /api/stats/rock/paper:

	{"player":"rock","result":"lose","server":"paper"}
*/
func StatsHandler(w http.ResponseWriter, r *http.Request) {
	// Ваш код здесь
}
