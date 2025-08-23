package memory

import "tic-tac-toe/models"

var (
	games = make(map[string]*models.Game)
)

func SaveGame(game *models.Game) {
	games[game.ID] = game
}

func GetGame(ID string) (*models.Game, bool) {
	game, exists := games[ID]
	if exists {
		return game, true
	}
	return nil, false
}
