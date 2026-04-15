package jwt

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	pb "agrodrone/api/gen/users"
	"agrodrone/internal/models"
	"agrodrone/pkg/config"

	"github.com/golang-jwt/jwt"
)

var (
	ErrInvalidTokenClaim = errors.New("invalid token claims")
)

type JWTManager struct {
	secretKey            string
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

type UserClaims struct {
	jwt.StandardClaims
	ID    uint64      `json:"id"`
	Email string      `json:"email"`
	Role  pb.UserRole `json:"role"`
}

func NewJWTManager(cfg config.JWTConfig) *JWTManager {
	return &JWTManager{
		cfg.JwtSecret,
		cfg.AccessTokenDuration,
		cfg.RefreshTokenDuration,
	}
}

func (manager *JWTManager) Generate(user *models.User) (string, error) {
	claims := UserClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().UTC().Add(manager.accessTokenDuration).Unix(),
		},
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(manager.secretKey))
}

func (manager *JWTManager) GenerateRefreshToken() (string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}

	refreshToken := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(manager.refreshTokenDuration)

	return refreshToken, expiresAt, nil
}

func (manager *JWTManager) Verify(accessToken string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(
		accessToken,
		&UserClaims{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected token signing method")
			}

			return []byte(manager.secretKey), nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok {
		return nil, ErrInvalidTokenClaim
	}

	if time.Now().UTC().Unix() > claims.ExpiresAt {
		return nil, fmt.Errorf("token expired")
	}

	return claims, nil
}
