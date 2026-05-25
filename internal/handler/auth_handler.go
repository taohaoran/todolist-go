package handler

import (
	"net/http"

	"todolist-go/internal/dto"
	"todolist-go/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	user, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusConflict, dto.Error(http.StatusConflict, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(user))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	token, user, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Error(http.StatusUnauthorized, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(gin.H{
		"token": token,
		"user":  user,
	}))
}
