package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/nikhilthakur8/signa/backend/models"
	"github.com/nikhilthakur8/signa/backend/utils"
	"github.com/nikhilthakur8/signa/backend/validators"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

var validate *validator.Validate = validator.New()

func HandleLogin(c *gin.Context) {
	ctx := c.Request.Context()

	var loginInput validators.LoginInput

	// Bind and Validate Input
	if err := c.ShouldBindJSON(&loginInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(loginInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed"})
		return
	}

	// Authentication Logic Here
	loginInput.Email = strings.TrimSpace(loginInput.Email)
	var user models.User
	err := utils.GetCollection("users").FindOne(ctx, bson.M{"email": loginInput.Email}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginInput.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	generateToken, err := utils.SignToken(loginInput.Email)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.SetCookie("SIGNA_TOKEN", generateToken, 3600*24*7, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": generateToken})
}

func HandleRegister(c *gin.Context) {
	ctx := c.Request.Context()
	var registerInput validators.RegisterInput

	// Bind and Validate Input
	if err := c.ShouldBindJSON(&registerInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if err := validate.Struct(registerInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed"})
		return
	}

	// Authentication Logic Here
	registerInput.Email = strings.TrimSpace(registerInput.Email)

	var existingUser models.User
	err := utils.GetCollection("users").FindOne(ctx, bson.M{"email": registerInput.Email}).Decode(&existingUser)

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerInput.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	_, err = utils.GetCollection("users").InsertOne(ctx, bson.M{
		"email":      registerInput.Email,
		"password":   string(hashedPassword),
		"firstName":  registerInput.FirstName,
		"lastName":   registerInput.LastName,
		"createdAt":  time.Now(),
		"updatedAt":  time.Now(),
		"isVerified": false,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	generateToken, err := utils.SignToken(registerInput.Email)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("SIGNA_TOKEN", generateToken, 3600*24*7, "/", "", false, true)

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully", "token": generateToken})
}
