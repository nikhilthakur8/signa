package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nikhilthakur8/signa/backend/models"
	"github.com/nikhilthakur8/signa/backend/utils"
	"go.mongodb.org/mongo-driver/bson"
)

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("SIGNA_TOKEN")
		if err != nil || token == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		userEmail, err := utils.VerifyToken(token)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		var userData models.User

		if err := utils.GetCollection("users").FindOne(c.Request.Context(), bson.M{
			"email": userEmail,
		}).Decode(&userData); err != nil && userData != (models.User{}) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}
		c.Set("user", userData)
		c.Next()
	}
}
