package player

import (
	"fmt"
	"testing"
)

func TestJudge(t *testing.T) {
	tests := []struct {
		player, server gameObject
		want           gameResult
	}{
		{rock, rock, draw},
		{rock, paper, lose},
		{rock, scissors, win},
		{paper, rock, win},
		{paper, paper, draw},
		{paper, scissors, lose},
		{scissors, rock, lose},
		{scissors, paper, win},
		{scissors, scissors, draw},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s_%s", tt.player, tt.server),
			func(t *testing.T) {
				if got := Judge(tt.player, tt.server); got != tt.want {
					t.Errorf("judge(%q, %q) = %q, want %q",
						tt.player, tt.server, got, tt.want)
				}
			})
	}
}

func TestValidMove(t *testing.T) {
	for _, m := range []gameObject{rock, paper, scissors} {
		if !ValidMove(m) {
			t.Errorf("validMove(%q) = false, want true", m)
		}
	}
	for _, m := range []gameObject{"", "apple", "ROCK", "rock "} {
		if ValidMove(m) {
			t.Errorf("validMove(%q) = true, want false", m)
		}
	}
}
