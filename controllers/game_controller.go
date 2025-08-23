package controllers

import (
	"encoding/json"
	"net/http"
	"tic-tac-toe/memory"
	"tic-tac-toe/models"
	"tic-tac-toe/utils"

	"github.com/beego/beego/v2/server/web"
	"github.com/google/uuid"
)

type GameController struct {
	web.Controller
}

type CreateGame struct {
	PlayerName string `json:"player_name"`
}

type JoinGame struct {
	GameID     string `json:"game_id"`
	PlayerName string `json:"player_name"`
}

type MakeMove struct {
	GameID     string `json:"game_id"`
	PlayerName string `json:"player_name"`
	Row        int    `json:"row"`
	Column     int    `json:"column"`
}

func (d *GameController) CreateGame() {
	var reqBody CreateGame
	if err := json.Unmarshal(d.Ctx.Input.CopyBody(1<<20), &reqBody); err != nil {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{"error": "Invalid request body"}
		d.ServeJSON()
		return
	}

	game := models.Game{
		ID:      uuid.NewString(),
		Player1: models.Player{ID: reqBody.PlayerName, Symbol: 'X'},
		State:   [3][3]rune{},
		Status:  "waiting",
	}

	memory.SaveGame(&game)

	d.Data["json"] = game
	d.ServeJSON()
}

func (d *GameController) JoinGame() {
	//check if the game exists
	//check the status of game
	//check duplicate name for second player
	//add the player to game object and change the status of game

	var reqBody JoinGame

	if err := json.Unmarshal(d.Ctx.Input.CopyBody(1<<20), &reqBody); err != nil {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Invalid Request Body",
		}
		d.ServeJSON()
		return
	}

	//Check if the game exists or not

	game, exists := memory.GetGame(reqBody.GameID)
	if !exists {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Invalid Game ID",
		}
		d.ServeJSON()
		return
	}

	//check the status of game
	if game.Status != "waiting" {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "game is finished or inprogress",
		}
		d.ServeJSON()
		return
	}

	//Check for the second player name

	if game.Player1.ID == reqBody.PlayerName {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Choose other name",
		}
		d.ServeJSON()
		return
	}

	game.Player2.ID = reqBody.PlayerName
	game.Player2.Symbol = 'O'
	game.Status = "in_progress"
	game.Turn = game.Player1.ID

	memory.SaveGame(game)

	d.Data["json"] = game
	d.ServeJSON()
}

func (d *GameController) MakeMove() {
	//Arguments : game id , player id , x_coord, y_coord
	var body MakeMove

	if err := json.Unmarshal(d.Ctx.Input.CopyBody(1<<20), &body); err != nil {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Invalid Request Body",
		}
		d.ServeJSON()
		return
	}

	game, exists := memory.GetGame(body.GameID)
	//check if game id is valid
	if !exists {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Invalid Game ID",
		}
		d.ServeJSON()
		return
	}

	//check if game is still in progress
	if game.Status != "inprogress" {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Game is completed or not yet started",
		}
		d.ServeJSON()
		return
	}
	//check if player has access to make a move
	if game.Player1.ID != body.GameID && game.Player2.ID != body.GameID {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Invalid player name",
		}
		d.ServeJSON()
		return
	}
	//check if it is his turn
	if game.Turn != body.PlayerName {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Not your turn",
		}
		d.ServeJSON()
		return
	}

	row := body.Row
	column := body.Column
	//check if cell is empty and valid
	if row > 2 || row < 0 || column > 2 || column < 0 || game.State[row][column] == 0 {
		d.Ctx.Output.SetStatus(http.StatusBadRequest)
		d.Data["json"] = map[string]string{
			"error": "Game is completed or not yet started",
		}
		d.ServeJSON()
		return
	}

	//make the move
	game.State[row][column] = utils.GetPlayerSymbol(*game, body.PlayerName)
	//check for wins and draws

}

func (d *GameController) GameState() {

}
