package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleUserProfile(c *gin.Context) {
	userData, _ := c.Get("user")
	c.JSON(http.StatusOK, userData)
}
