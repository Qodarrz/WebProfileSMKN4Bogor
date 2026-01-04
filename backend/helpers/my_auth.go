package helpers

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type JWTClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func GetUserClaims(c echo.Context) *JWTClaims {
	u := c.Get("user")
	if u == nil {
		return nil
	}

	token, ok := u.(*jwt.Token)
	if !ok || token == nil {
		return nil
	}

	if cl, ok := token.Claims.(*JWTClaims); ok {
		return cl
	}

	if mc, ok := token.Claims.(jwt.MapClaims); ok {
		if id, ok := mc["user_id"].(string); ok {
			return &JWTClaims{UserID: id}
		}
	}

	return nil
}

func GenerateEmailVerificationToken(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_EMAIL_SECRET")))
}

func GenerateJWT(userID string) (string, error) {
	now := time.Now()

	claims := JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute * 60)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	parts := strings.Split(signedToken, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("generated token has %d parts, expected 3", len(parts))
	}

	return signedToken, nil
}
