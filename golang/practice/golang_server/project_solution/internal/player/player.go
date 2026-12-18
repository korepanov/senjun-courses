// player содержит функционал игры.
package player

import (
	"math/rand"
	"slices"
)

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
*/
type PlayRequest struct {
	Move gameObject `json:"move"`
}

var moves = []gameObject{rock, paper, scissors}

// ValidMove определяет, является ли ход валидным.
func ValidMove(m gameObject) bool {
	return slices.Contains(moves, m)
}

// RandomMove генерирует случайный ход.
func RandomMove() gameObject {
	return moves[rand.Intn(len(moves))]
}

// Judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func Judge(player, server gameObject) gameResult {
	if player == server {
		return draw
	}
	// Пары, где игрок побеждает:
	// rock>scissors, scissors>paper, paper>rock
	wins := map[gameObject]gameObject{
		rock:     scissors,
		scissors: paper,
		paper:    rock,
	}
	if wins[player] == server {
		return win
	}
	return lose
}
