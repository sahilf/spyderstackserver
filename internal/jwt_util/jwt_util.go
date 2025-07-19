package jwt_util

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"spyderstack-backend/internal/constants"
	"time"
)

const (
	JWTIssuedAt = "iat"
	JWTExpiry   = "exp"
)

// GenerateJWT generates a signed JWT for the given email
func GenerateJWT(name string, email string, expiry time.Duration, jwtSecret string) (string, error) {
	// Define claims
	claims := jwt.MapClaims{
		constants.UserName:  name,
		constants.UserEmail: email,
		JWTExpiry:           time.Now().Add(expiry * time.Second).Unix(), // expiration time
		JWTIssuedAt:         time.Now().Unix(),                           // issued at
	}

	// Create jwt_util with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	var jwtSecretKey = []byte(jwtSecret)
	// Sign the jwt_util with your secret
	return token.SignedString(jwtSecretKey)
}

// VerifyJWT checks if the JWT is valid and not expired
func VerifyJWT(tokenString string, secret string) bool {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	return err == nil && token.Valid
}

func ParseJWTClaims(tokenString, secret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}
