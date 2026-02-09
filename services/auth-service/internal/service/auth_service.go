package service

import (
	"auth-service/internal/model"
	"auth-service/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte(config.GetEnv("JWT_SECRET", "supersecretkey"))

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Authenticate(username, password string) (string, error) {
	// Mock authentication logic
	if username == "admin" && password == "password" {
		return s.generateToken(username)
	}
	return "", nil
}

func (s *AuthService) generateToken(username string) (string, error) {
	claims := &model.Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func (s *AuthService) ValidateToken(tokenString string) (*model.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &model.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*model.Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}
