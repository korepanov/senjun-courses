// game содержит функционал игры.
package game

import (
	"math/rand"
	"slices"
)

/*
Object — объект игры:

	rock, paper, scissors
*/
type Object string

/*
Result — результат игры с точки зрения игрока:

	win, lose, draw
*/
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
	Move Object `json:"move"`
}

// Допустимые ходы.
var Moves = []Object{rock, paper, scissors}

// ValidMove определяет, является ли ход валидным.
func ValidMove(m Object) bool {
	return slices.Contains(Moves, m)
}

// RandomMove генерирует случайный ход.
func RandomMove() Object {
	return Moves[rand.Intn(len(Moves))]
}

// Judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func Judge(player, server Object) Result {
	if player == server {
		return draw
	}
	// Пары, где игрок побеждает:
	// rock>scissors, scissors>paper, paper>rock
	wins := map[Object]Object{
		rock:     scissors,
		scissors: paper,
		paper:    rock,
	}
	if wins[player] == server {
		return win
	}
	return lose
}
