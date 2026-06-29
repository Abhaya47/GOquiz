package main

import (
	"log"

	"github.com/abhaya47/quizapp/config"
	"github.com/abhaya47/quizapp/internal/db"
	"github.com/abhaya47/quizapp/internal/handler"
	"github.com/abhaya47/quizapp/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("%v", err)
	}
	pool, err := db.Connect(cfg.DSN())
	if err != nil {
		log.Fatalf("%v", err)
	}
	h := handler.Handler{
		Pool:      pool,
		JwtSecret: cfg.JWTSecret,
	}
	router := gin.Default()
	routes.SetupRoutes(router, &h, cfg.AppPort)
}
