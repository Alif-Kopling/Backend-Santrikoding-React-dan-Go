package helpers

import (
	"github.com/golang-jwt/jwt/v5"
	"project/backend-api/config"
	"time"
)

var jwtKey = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

func GenerateJWT(username string) string {
	expirationTime := time.Now().Add(60 * time.Minute)
	claims := &jwt.RegisteredClaims{
		Subject:   username,
		ExpiresAt: jwt.NewNumericDate(expirationTime),
	}

	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtKey)
	return token
}
