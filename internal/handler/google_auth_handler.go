package handler

import (
	"net/http"

	"blog-forge/internal/config"
	"blog-forge/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GoogleAuthHandler struct {
	googleAuthService *service.GoogleAuthService
	config            *config.Config
}

func NewGoogleAuthHandler(
	googleAuthService *service.GoogleAuthService,
	cfg *config.Config,
) *GoogleAuthHandler {
	return &GoogleAuthHandler{
		googleAuthService: googleAuthService,
		config:            cfg,
	}
}

// Login godoc
// @Summary Redirect to Google login
// @Description Redirect user to Google OAuth consent screen
// @Tags Auth
// @Produce json
// @Success 307 {string} string "Temporary Redirect"
// @Router /auth/google/login [get]
func (h *GoogleAuthHandler) Login(c *gin.Context) {
	state := uuid.NewString()

	// TODO production: save state to Redis/session and verify in callback
	authURL := h.googleAuthService.AuthCodeURL(state)

	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

// Callback godoc
// @Summary Google OAuth callback
// @Description Handle Google OAuth callback, create or link user, then redirect to frontend with JWT token
// @Tags Auth
// @Produce json
// @Param code query string true "Google authorization code"
// @Param state query string false "OAuth state"
// @Success 307 {string} string "Temporary Redirect"
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /auth/google/callback [get]
func (h *GoogleAuthHandler) Callback(c *gin.Context) {
	code := c.Query("code")

	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing google authorization code",
		})
		return
	}

	token, _, err := h.googleAuthService.HandleCallback(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.SetCookie(
		"access_token",
		token,
		60*60, // 1 hour
		"/",
		"localhost", // dev local
		false,       // secure=false khi local HTTP
		false,       // httpOnly=false --> allow JS access for frontend to read token and store in localStorage/sessionStorage
	)
	c.Redirect(http.StatusTemporaryRedirect, h.config.FrontendAuthSuccessURL)
}
