package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/abhaya47/quizapp/internal/auth"
	"github.com/abhaya47/quizapp/internal/ierrors"
	"github.com/abhaya47/quizapp/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Handler struct {
	Pool      *pgxpool.Pool
	JwtSecret string
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, "Request: Insuffiecient Params")
		return
	}
	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: req.Password,
	}
	err := auth.Register(c.Request.Context(), h.Pool, &user)
	if errors.Is(err, ierrors.ErrEmailTaken) {
		c.JSON(http.StatusConflict, "email already taken")
		return
	}
	if err != nil {
		log.Printf("register error: %v", err)
		c.JSON(http.StatusInternalServerError, "Request: Error while registering")
		return
	}
	c.JSON(http.StatusCreated, "User created")
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, "Request: Insuffiecient Params")
		return
	}
	user := models.User{
		Email:        req.Email,
		PasswordHash: req.Password,
	}
	response, err := auth.Login(c.Request.Context(), h.Pool, &user, h.JwtSecret)
	if err != nil {
		log.Printf("login error: %v", err)
		c.JSON(http.StatusUnauthorized, "Login: Login unsuccessful")
		return
	}
	log.Printf("login successful:%v", response)
	c.JSON(http.StatusOK, gin.H{"token": response})
}
