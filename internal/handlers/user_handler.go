package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userSvc services.UserService
}

func NewUserHandler(userSvc services.UserService) *UserHandler {
	return &UserHandler{
		userSvc: userSvc,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var input services.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	user, err := h.userSvc.CreateUser(input)
	if err != nil {
		if (errors.Is(err, services.ErrEmailAlreadyExists)) ||
			(errors.Is(err, services.ErrInvalidUserInput)) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Printf("Error400: %v\n", err) // replace with better logger
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		log.Printf("Error500: %v\n", err) // replace with better logger
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"data":    user,
	})
}

func (h *UserHandler) GetUserByEmail(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Got no email parameter"})
		return
	}

	user, err := h.userSvc.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			log.Printf("Error404: %v", err)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	value, exists := c.Get("authUserID")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized user, action forbidden"})
		return
	}
	userIdParam := value.(string)
	id, err := strconv.ParseUint(userIdParam, 10, 64)

	user, err := h.userSvc.GetUserByID(uint(id))
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			log.Printf("Error404: %v", err)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}
