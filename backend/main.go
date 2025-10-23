package main

import (
	"github.com/gin-gonic/gin"
	"github.com/nikhilthakur8/signa/backend/routes"
)

func main() {
	r := gin.Default()
	routes.AuthRoutes(r)
	routes.UserRoutes(r)
	r.Run(":3000")
}
