package handler

import (
	"crypto/rand"
	"database/sql"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB *sql.DB

	// 認証情報とセッションはこのサーバープロセス内でのみ有効。
	mu       sync.RWMutex
	users    map[string][]byte
	sessions map[string]time.Time
	key      []byte
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{
		DB:       db,
		users:    make(map[string][]byte),
		sessions: make(map[string]time.Time),
		key:      []byte(os.Getenv("JWT_SECRET")),
	}
}

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type credentials struct {
	Email    string `json:"email" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) configured(c *gin.Context) bool {
	// HS256 には 256 ビット以上の鍵が必要。
	if len(h.key) < 32 || strings.TrimSpace(string(h.key)) == "" {
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication unavailable"})
		return false
	}
	return true
}

func readCredentials(c *gin.Context) (credentials, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var req credentials
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return credentials{}, false
	}
	return req, true
}

func (h *AuthHandler) Register(c *gin.Context) {
	if !h.configured(c) {
		return
	}
	req, ok := readCredentials(c)
	if !ok {
		return
	}
	if len([]rune(req.Password)) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password must contain at least 8 characters"})
		return
	}

	var existingID int
	err := h.DB.QueryRowContext(c.Request.Context(), "SELECT id FROM users WHERE email = ?", req.Email).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}
	if err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	_, err = h.DB.ExecContext(c.Request.Context(), "INSERT INTO users (name, email, role_id) VALUES (?, ?, ?)",
		req.Email, req.Email, 2)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user to database"})
		return
	}
	h.mu.Lock()
	h.users[req.Email] = hashed
	h.mu.Unlock()
	c.JSON(http.StatusOK, gin.H{"message": "User created successfully"})
}

func (h *AuthHandler) Login(c *gin.Context) {
	if !h.configured(c) {
		return
	}
	req, ok := readCredentials(c)
	if !ok {
		return
	}
	h.mu.RLock()
	hashed, exists := h.users[req.Email]
	h.mu.RUnlock()
	if !exists || bcrypt.CompareHashAndPassword(hashed, []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	now := time.Now()
	expires := now.Add(5 * time.Minute)
	claims := &Claims{
		Username: req.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        rand.Text(),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(h.key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create token"})
		return
	}

	h.mu.Lock()
	for id, expiry := range h.sessions {
		if !expiry.After(now) {
			delete(h.sessions, id)
		}
	}
	h.sessions[claims.ID] = expires
	h.mu.Unlock()
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"token": signed})
}

// Authenticate と Logout では同じセッション ID を参照する。JWT 本文は保存しない。
func (h *AuthHandler) Authenticate(c *gin.Context) {
	if !h.configured(c) {
		return
	}
	scheme, encoded, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || encoded == "" || len(encoded) > 4096 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
		return
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(encoded, claims, func(*jwt.Token) (any, error) {
		return h.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithStrictDecoding())
	if err != nil || !token.Valid || claims.ID == "" || claims.Username == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}
	h.mu.RLock()
	expiry, active := h.sessions[claims.ID]
	h.mu.RUnlock()
	if !active || !expiry.After(time.Now()) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}
	c.Set("username", claims.Username)
	c.Set("sessionID", claims.ID)
	c.Header("Cache-Control", "no-store")
	c.Next()
}

func (h *AuthHandler) Logout(c *gin.Context) {
	id := c.GetString("sessionID")
	if id == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}
	h.mu.Lock()
	delete(h.sessions, id)
	h.mu.Unlock()
	c.JSON(http.StatusOK, gin.H{"message": "Successfully logged out"})
}

func (h *AuthHandler) Profile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "This is a protected route", "username": c.GetString("username")})
}
