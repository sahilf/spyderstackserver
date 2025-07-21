package session_manager

import (
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/jwt_util"
	"spyderstack-backend/pkg/redis"
	"time"
)

type SessionManager struct {
	AccessTokenSecret  string
	AccessTokenExpiry  time.Duration
	RefreshTokenSecret string
	RefreshTokenExpiry time.Duration
	RedisClient        redis.RedisClient
}

func (s *SessionManager) CreateUserSession(name string, email string, ctx echo.Context) error {

	newAccessToken, err := jwt_util.GenerateJWT(
		name,
		email,
		s.AccessTokenExpiry,
		s.AccessTokenSecret,
	)

	if err != nil {
		return err
	}
	newRefreshToken, err := jwt_util.GenerateJWT(
		name,
		email,
		s.RefreshTokenExpiry,
		s.RefreshTokenSecret,
	)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("%s:%s", constants.RefreshToken, newRefreshToken)
	err = s.RedisClient.SetEx(
		key,
		email,
		s.RefreshTokenExpiry,
	)

	if err != nil {
		return err
	}
	SetSessionCookie(ctx, constants.AccessToken, newAccessToken, int(s.AccessTokenExpiry.Seconds()))
	SetSessionCookie(ctx, constants.RefreshToken, newRefreshToken, int(s.RefreshTokenExpiry.Seconds()))

	return nil

}

// ValidateSession Returns (name, email, error). Sets new tokens if refresh is used.
func (s *SessionManager) ValidateSession(ctx echo.Context) (api.User, bool, error) {

	user := api.User{}
	accessToken, err := ctx.Cookie(constants.AccessToken)

	if err != nil || !jwt_util.VerifyJWT(accessToken.Value, s.AccessTokenSecret) {

		refreshToken, err := ctx.Cookie(constants.RefreshToken)
		if err != nil {
			return user, false, nil
		}

		if !jwt_util.VerifyJWT(refreshToken.Value, s.RefreshTokenSecret) {
			return user, false, errors.New("invalid refresh token")
		}

		key := fmt.Sprintf("%s:%s", constants.RefreshToken, refreshToken.Value)
		email, err := s.RedisClient.Get(key)
		if err != nil {
			return user, false, err
		} else if email == "" {
			return user, false, nil
		}

		claims, err := jwt_util.ParseJWTClaims(refreshToken.Value, s.RefreshTokenSecret)
		if err != nil {
			return user, false, err
		}

		name, ok := claims[constants.UserName].(string)
		if !ok {
			return user, false, errors.New("invalid name in token claims")
		}
		err = s.CreateUserSession(name, email, ctx)
		if err != nil {
			return user, false, err
		}

		user.Email = email
		user.Name = name
		return user, true, nil
	}

	claims, err := jwt_util.ParseJWTClaims(accessToken.Value, s.AccessTokenSecret)
	if err != nil {
		return user, false, err
	}

	email, ok := claims[constants.UserEmail].(string)
	if !ok {
		return user, false, errors.New("invalid email in token claims")
	}

	name, ok := claims[constants.UserName].(string)
	if !ok {
		return user, false, errors.New("invalid name in token claims")
	}

	user.Email = email
	user.Name = name

	return user, true, nil
}

func (s *SessionManager) ClearSession(ctx echo.Context) error {

	refreshToken, err := ctx.Cookie(constants.RefreshToken)
	if err != nil {
		if !errors.Is(err, http.ErrNoCookie) {
			return err
		}
		return nil
	}

	key := fmt.Sprintf("%s:%s", constants.RefreshToken, refreshToken.Value)
	err = s.RedisClient.Del(key)
	if err != nil {
		return err
	}
	SetSessionCookie(ctx, constants.AccessToken, "", -1)
	SetSessionCookie(ctx, constants.RefreshToken, "", -1)

	return nil
}

func SetSessionCookie(ctx echo.Context, name, value string, maxAge int) {
	ctx.SetCookie(&http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   false, // Set to true in production for HTTPS
		SameSite: http.SameSiteLaxMode,
	})
}
