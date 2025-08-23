package models

type Player struct {
	ID     string
	Symbol rune
}

type Game struct {
	ID      string //game id
	Player1 Player
	Player2 Player
	State   [3][3]rune //state of board game
	Turn    string     //players turn
	Status  string     //status of the game: Inprogress/Win/draw
	Winner  string     //player id who won the game
}
