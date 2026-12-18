package main

import (
	"log"

	"github.com/CXeon/xiangqi/app"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(app.ScreenWidth, app.ScreenHeight)
	ebiten.SetWindowTitle("中国象棋")

	game, err := app.NewGame()
	if err != nil {
		log.Fatalf("初始化游戏失败: %v", err)
	}
	defer game.Close()

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
