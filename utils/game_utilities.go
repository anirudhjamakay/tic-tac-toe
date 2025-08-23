package utils

import "tic-tac-toe/models"

func GetPlayerSymbol(game models.Game, id string) rune {
	if game.Player1.ID == id {
		return game.Player1.Symbol
	}
	return game.Player2.Symbol
}
