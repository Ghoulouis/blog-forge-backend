package service

import (
	"blog-forge/internal/config"
	"blog-forge/internal/model"
	"blog-forge/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"gorm.io/gorm"

	jwtpkg "blog-forge/pkg/jwt"
)

type GoogleAuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
	oauthCfg  *oauth2.Config
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func NewGoogleAuthService(userRepo *repository.UserRepository, jwtSecret string, cfg *config.Config) *GoogleAuthService {
	return &GoogleAuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		oauthCfg: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes: []string{
				"openid",
				"email",
				"profile",
			},
			Endpoint: google.Endpoint,
		},
	}
}

func (s *GoogleAuthService) AuthCodeURL(state string) string {
	return s.oauthCfg.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
	)
}

func (s *GoogleAuthService) HandleCallback(ctx context.Context, code string) (string, *model.User, error) {
	token, err := s.oauthCfg.Exchange(ctx, code)
	if err != nil {
		return "", nil, fmt.Errorf("exchange google code: %w", err)
	}

	googleUser, err := s.fetchGoogleUserInfo(ctx, token)
	if err != nil {
		return "", nil, err
	}

	if googleUser.Email == "" {
		return "", nil, errors.New("google account email is empty")
	}

	if !googleUser.VerifiedEmail {
		return "", nil, errors.New("google account email is not verified")
	}

	user, err := s.findOrCreateGoogleUser(ctx, googleUser)
	if err != nil {
		return "", nil, err
	}

	accessToken, err := jwtpkg.GenerateToken(
		user.ID,
		s.jwtSecret,
	)
	if err != nil {
		return "", nil, fmt.Errorf("create app jwt: %w", err)
	}

	return accessToken, user, nil
}

func (s *GoogleAuthService) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*GoogleUserInfo, error) {
	client := s.oauthCfg.Client(ctx, token)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://www.googleapis.com/oauth2/v2/userinfo",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create google userinfo request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch google userinfo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status: %d", resp.StatusCode)
	}

	var userInfo GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("decode google userinfo: %w", err)
	}

	return &userInfo, nil
}

func (s *GoogleAuthService) findOrCreateGoogleUser(ctx context.Context, gu *GoogleUserInfo) (*model.User, error) {
	user, err := s.userRepo.FindByEmail(gu.Email)
	if err == nil {
		googleID := gu.ID

		user.GoogleID = &googleID
		user.Provider = "google"
		user.Name = gu.Name
		user.AvatarURL = gu.Picture

		if err := s.userRepo.Update(user); err != nil {
			return nil, fmt.Errorf("link google account: %w", err)
		}

		return user, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	googleID := gu.ID

	newUser := &model.User{
		Email:     gu.Email,
		Password:  nil,
		GoogleID:  &googleID,
		Name:      gu.Name,
		AvatarURL: gu.Picture,
		Provider:  "google",
		Role:      "user",
	}

	if err := s.userRepo.Create(newUser); err != nil {
		return nil, fmt.Errorf("create google user: %w", err)
	}

	return newUser, nil
}
