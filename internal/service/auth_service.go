package service

import (
	"errors"

	"blog-forge/internal/model"
	"blog-forge/internal/repository"
	jwtpkg "blog-forge/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo  *repository.UserRepository
	JWTSecret string
}

func NewAuthService(
	userRepo *repository.UserRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		UserRepo:  userRepo,
		JWTSecret: jwtSecret,
	}
}

func (s *AuthService) Register(req *model.RegisterRequest) error {
	_, err := s.UserRepo.FindByEmail(req.Email)

	if err == nil {
		return errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}
	hashedPasswordStr := string(hashedPassword)
	user := model.User{
		Email:    req.Email,
		Password: &hashedPasswordStr,
	}

	return s.UserRepo.Create(&user)
}

func (s *AuthService) Login(req *model.LoginRequest) (string, error) {
	user, err := s.UserRepo.FindByEmail(req.Email)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if user.Password == nil {
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(*user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	token, err := jwtpkg.GenerateToken(
		user.ID,
		s.JWTSecret,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}
