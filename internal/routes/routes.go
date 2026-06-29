package routes

import (
	"github.com/abhaya47/quizapp/internal/handler"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, h *handler.Handler, appPort string) {
	router.POST("/register", h.Register)
	router.POST("/login", h.Login)
	router.Run(":" + appPort)
}
