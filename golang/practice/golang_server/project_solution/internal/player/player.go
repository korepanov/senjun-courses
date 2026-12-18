package player

import (
	"crypto/rand"
	"math/big"
	"slices"
)

type PlayRequest struct {
	Move string `json:"move"`
}

var moves = []string{"rock", "paper", "scissors"}

func ValidMove(m string) bool {
	return slices.Contains(moves, m)
}

func RandomMove() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(moves))))
	return moves[n.Int64()]
}

// Judge возвращает "win", "lose" или "draw" с точки зрения игрока.
func Judge(player, server string) string {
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
