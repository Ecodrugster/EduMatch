package delivery

import (
	"errors"
	"net/http"
	"strings"

	"edumatch/internal/domain"
	"edumatch/internal/service"
	"github.com/gin-gonic/gin"
)

func cleanJoinedMessage(err error) string {
	lines := strings.Split(err.Error(), "\n")
	if len(lines) > 1 {
		return lines[len(lines)-1]
	}
	return err.Error()
}

// SignUpHandler registers a new user with validation and role support
func SignUpHandler(c *gin.Context, us *service.UserService) {
	var in domain.SignUpInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный формат данных запроса", "details": err.Error()})
		return
	}
	id, err := us.Register(c.Request.Context(), in)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": cleanJoinedMessage(err)})
			return
		}
		if errors.Is(err, service.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": cleanJoinedMessage(err)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user_id": id})
}

// LoginHandler authenticates a user and returns JWT tokens
func LoginHandler(c *gin.Context, us *service.UserService) {
	var in domain.SignInInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный формат данных входа", "details": err.Error()})
		return
	}
	access, refresh, err := us.Login(c.Request.Context(), in)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": cleanJoinedMessage(err)})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": access, "refresh_token": refresh})
}

// RefreshInput
type RefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshHandler refreshes an expired access token
func RefreshHandler(c *gin.Context, us *service.UserService) {
	var in RefreshInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Не передан refresh_token", "details": err.Error()})
		return
	}
	newAccess, err := us.RefreshAccess(c.Request.Context(), in.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": newAccess})
}
