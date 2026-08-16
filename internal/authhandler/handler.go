package authhandler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sup25/scrubix/internal/auth"
)

type Handler struct {
	pool      *pgxpool.Pool
	jwtSecret string
	env       string
}

func NewHandler(pool *pgxpool.Pool, jwtSecret string, env string) *Handler {
	return &Handler{pool: pool, jwtSecret: jwtSecret, env: env}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	TeamName string `json:"team_name" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	UserID   string `json:"user_id"`
	TeamID   string `json:"team_id"`
	TeamName string `json:"team_name"`
	Role     string `json:"role"`
	Email    string `json:"email"`
}

func (h *Handler) setAuthCookie(c *gin.Context, token string, maxAge int) {
	secure := h.env == "production"

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("scrubix_token", token, maxAge, "/", "", secure, true)

}

// Register handles: POST /v1/register
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := auth.RegisterUser(c.Request.Context(), h.pool, auth.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		TeamName: req.TeamName,
	})
	if err != nil {
		// Postgres unique_violation code is 23505 — catch duplicate email cleanly

		if isUniqueViolation(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "an account with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to register: " + err.Error()})
		return
	}

	token, err := auth.GenerateToken(result.UserID, result.TeamName, result.TeamID, result.Role, result.Email, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	h.setAuthCookie(c, token, 60*60*24*7)

	c.JSON(http.StatusCreated, AuthResponse{
		UserID:   result.UserID,
		TeamID:   result.TeamID,
		TeamName: result.TeamName,
		Role:     result.Role,
		Email:    result.Email,
	})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := auth.AuthenticateUser(c.Request.Context(), h.pool, auth.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	token, err := auth.GenerateToken(result.UserID, result.TeamName, result.TeamID, result.Role, result.Email, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	h.setAuthCookie(c, token, 60*60*24*7)

	c.JSON(http.StatusOK, AuthResponse{
		UserID:   result.UserID,
		TeamID:   result.TeamID,
		TeamName: result.TeamName,
		Role:     result.Role,
		Email:    result.Email,
	})
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, _ := c.Get("team_id")
	teamName, _ := c.Get("team_name")
	role, _ := c.Get("role")
	email, _ := c.Get("email")

	c.JSON(http.StatusOK, gin.H{
		"user_id":   userID,
		"team_id":   teamID,
		"team_name": teamName,
		"role":      role,
		"email":     email,
	})
}

func (h *Handler) Logout(c *gin.Context) {
	h.setAuthCookie(c, "", -1)

	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
