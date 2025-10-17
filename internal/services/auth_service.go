package services

import (
	"errors"
	"net/http"
	"project-2/internal/config"
	"project-2/internal/models"
	"project-2/internal/repository"
	"project-2/pkg/auth"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {
	s := AuthService{
		repo: repo,
	}
	return &s
}

func (s *AuthService) LoginUser(req models.LoginUser) models.Response {
	user, err := s.repo.LoginUser(req.Email)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: http.StatusUnauthorized,
		}
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return models.Response{
			Error:  err,
			Status: http.StatusUnauthorized,
		}
	}
	access_token, refresh_token := auth.CreateRefreshAccsessToken(user.Id, "user")
	return models.Response{
		Status: http.StatusOK,
		Data: models.LoginResponse{
			AccessToken:  access_token,
			RefreshToken: refresh_token,
		},
	}
}

func (s *AuthService) UserRefreshToken(authorization string) *models.Response {
	if authorization == "" {
		return &models.Response{
			Error:  errors.New("not found refresh token"),
			Status: http.StatusNotFound,
		}
	}
	bearer := strings.Split("Bearer", authorization)

	if len(bearer) < 2 {
		return &models.Response{
			Error:  errors.New("not found refresh token"),
			Status: http.StatusNotFound,
		}
	}
	token := bearer[1]
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(t *jwt.Token) (any, error) {
			return []byte(config.Cfg.REFRESH_KEY), nil
		})
	if err != nil {
		return &models.Response{
			Error:  err,
			Status: http.StatusForbidden,
		}
	}
	accessToken, refreshToken := auth.CreateRefreshAccsessToken(int(claims["id"].(float64)), "user")
	return &models.Response{
		Status: 200,
		Data: models.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}
}
