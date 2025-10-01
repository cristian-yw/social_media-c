package handlers

import (
	"final_test/internals/models"
	"final_test/internals/pkg"
	repository "final_test/internals/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	UserRepo *repository.UserRepository
	HashCfg  *pkg.HashConfig
}

func NewAuthHandler(repo *repository.UserRepository, cfg *pkg.HashConfig) *AuthHandler {
	return &AuthHandler{UserRepo: repo, HashCfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
		Name     string `json:"name" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	encodedHash, err := h.HashCfg.GenHash(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}
	user := &models.User{
		Email:    req.Email,
		Password: encodedHash,
		Name:     req.Name,
	}
	if err := h.UserRepo.Create(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Register email"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Register Success",
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.UserRepo.FindByEmail(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
		return
	}

	ok, err := h.HashCfg.ComparePasswordAndHash(req.Password, user.Password)
	if err != nil || !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid password"})
		return
	}
	token, err := pkg.NewJWTClaims(user.ID, user.Email).GenToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Login Successfully",
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
		"token": token,
	})
}
