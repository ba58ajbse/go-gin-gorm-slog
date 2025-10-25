package main

import (
	"github.com/gin-gonic/gin"

	"go-gin-sample/database"
	"go-gin-sample/handlers"
	slogger "go-gin-sample/logger"
	"go-gin-sample/middleware"
)

func main() {
	// initialize structured slog (JSON) from environment and get logger
	lg := slogger.Init(0)

	r := gin.New()

	// DBへの接続処理
	db := database.DBConnection()
	_db, err := db.DB()
	if err != nil {
		panic(err)
	}
	defer _db.Close()

	r.Use(gin.Recovery(), middleware.Logging(lg))

	userHandler := handlers.NewUserHandler(db)

	// テスト用のエンドポイント
	r.GET("/users", userHandler.ListUsers)
	r.GET("/users/:id", userHandler.GetUser)

	r.Run(":8080")
}
