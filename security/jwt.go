package security

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secretKey            string
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

func NewJWTManager(secretKey string, accessTokenDuration time.Duration, refreshTokenDuration time.Duration) *JWTManager {
	return &JWTManager{secretKey, accessTokenDuration, refreshTokenDuration}
}

func (j *JWTManager) GenerateToken(userID int, email string, tokenType string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
	}

	switch tokenType {
	case "access":
		claims["exp"] = time.Now().Add(j.accessTokenDuration).Unix()
	case "refresh":
		claims["exp"] = time.Now().Add(j.refreshTokenDuration).Unix()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secretKey))
}

func (j *JWTManager) VerifyToken(tokenStr string) (*jwt.Token, error) {
	return jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte(j.secretKey), nil
	})
}
