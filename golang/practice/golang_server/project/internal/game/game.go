// player содержит функционал игры.
package game

type Object string
type Result string

const (
	rock, paper, scissors Object = "rock",
		"paper", "scissors"
	win, lose, draw Result = "win",
		"lose", "draw"
)

/*
PlayRequest — это запрос, который
приходит к веб-серверу.
*/
type PlayRequest struct {
	// Ваш код здесь
}

// ValidMove определяет, является ли ход валидным.
func ValidMove(m Object) bool {
	// Ваш код здесь
}

// RandomMove генерирует случайный ход.
func RandomMove() Object {
	// Ваш код здесь
}

// Judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func Judge(player, server Object) Result {
	// Ваш код здесь
}
