package main

import (
	_ "tic-tac-toe/routers"

	"github.com/beego/beego/v2/server/web"
)

func main() {
	web.BConfig.Listen.HTTPAddr = "localhost"
	web.BConfig.Listen.HTTPPort = 8080
	web.Run()
}
