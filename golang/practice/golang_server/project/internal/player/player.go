// player содержит функционал игры.
package player

type gameObject string
type gameResult string

const (
	rock, paper, scissors gameObject = "rock",
		"paper", "scissors"
	win, lose, draw gameResult = "win",
		"lose", "draw"
)

/*
PlayRequest — это запрос, который
приходит к веб-серверу.

Возможные варианты:

	{"move":"rock"}
	{"move":"paper"}
	{"move":"scissors"}

В эту структуру будет необходимо десериализовать json.
*/
type PlayRequest struct {
	// Ваш код здесь
}

// ValidMove определяет, является ли ход валидным.
func ValidMove(m gameObject) bool {
	// Ваш код здесь
}

// RandomMove генерирует случайный ход.
func RandomMove() gameObject {
	// Ваш код здесь
}

// Judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func Judge(player, server gameObject) gameResult {
	// Ваш код здесь
}
