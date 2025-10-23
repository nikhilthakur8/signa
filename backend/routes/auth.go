package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nikhilthakur8/signa/backend/controllers"
)

func AuthRoutes(routes *gin.Engine) {
	authRoutes := routes.Group("/auth")
	authRoutes.POST("/login", controllers.HandleLogin)
	authRoutes.POST("/register", controllers.HandleRegister)
}
