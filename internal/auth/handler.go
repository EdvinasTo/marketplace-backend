package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/auth/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/gin-gonic/gin"
)

type authService interface {
	Register(ctx context.Context, email, password string) (string, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type Handler struct {
	service authService
}

func NewHandler(service authService) *Handler { return &Handler{service: service} }

func (h *Handler) Register(c *gin.Context) {
	var request dto.AuthRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	response, err := h.service.Register(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrInvalidPassword):
			c.Status(http.StatusBadRequest)
		case errors.Is(err, user.ErrEmailAlreadyExists):
			c.Status(http.StatusConflict)
		default:
			c.Status(http.StatusInternalServerError)
		}
		return
	}
	c.JSON(http.StatusCreated, dto.AuthResponse{
		Token: response,
	})
}

func (h *Handler) Login(c *gin.Context) {
	var request dto.AuthRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": ErrInvalidCredentials.Error()})
		return
	}

	response, err := h.service.Login(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusBadRequest, gin.H{"message": ErrInvalidCredentials.Error()})
			return
		}
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, dto.AuthResponse{
		Token: response,
	})
}
