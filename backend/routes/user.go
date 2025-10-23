package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nikhilthakur8/signa/backend/controllers"
	"github.com/nikhilthakur8/signa/backend/middlewares"
)

func UserRoutes(routes *gin.Engine) {
	UserRoutes := routes.Group("/user")
	UserRoutes.Use(middlewares.Authenticate())
	UserRoutes.GET("/profile", controllers.HandleUserProfile)
}
