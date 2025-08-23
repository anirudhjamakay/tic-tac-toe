package routers

import (
	"tic-tac-toe/controllers"

	"github.com/beego/beego/v2/server/web"
)

func init() {
	web.Router("/tic-tac-toe/create", &controllers.GameController{}, "post:CreateGame")
	web.Router("/tic-tac-toe/join", &controllers.GameController{}, "post:JoinGame")
	web.Router("tic-tac-toe/move", &controllers.GameController{}, "post:MakeMove")
	web.Router("tic-tac-toe/state", &controllers.GameController{}, "get:GameState")
}
