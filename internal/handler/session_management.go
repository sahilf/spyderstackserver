package handler

import (
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/jwt_util"
)

func (h *APIHandler) CreateUserSession(name string, email string, ctx echo.Context) error {

	newAccessToken, err := jwt_util.GenerateJWT(
		name,
		email,
		h.AccessTokenExpiry,
		h.AccessTokenSecret,
	)

	if err != nil {
		return err
	}
	newRefreshToken, err := jwt_util.GenerateJWT(
		name,
		email,
		h.RefreshTokenExpiry,
		h.RefreshTokenSecret,
	)
	if err != nil {
		return err
	}
	err = h.RedisClient.SetEx(
		fmt.Sprintf("%s:%s", constants.RefreshToken, newRefreshToken),
		email,
		h.RefreshTokenExpiry,
	)

	if err != nil {
		return err
	}
	SetSessionCookie(ctx, constants.AccessToken, newAccessToken, int(h.AccessTokenExpiry.Seconds()))
	SetSessionCookie(ctx, constants.RefreshToken, newRefreshToken, int(h.RefreshTokenExpiry.Seconds()))

	return nil

}

// ValidateSession Returns (name, email, error). Sets new tokens if refresh is used.
func (h *APIHandler) ValidateSession(ctx echo.Context) (api.User, bool, error) {

	user := api.User{}
	accessToken, err := ctx.Cookie(constants.AccessToken)

	if err != nil || !jwt_util.VerifyJWT(accessToken.Value, h.AccessTokenSecret) {

		refreshToken, err := ctx.Cookie(constants.RefreshToken)
		if err != nil {
			return user, false, nil
		}

		email, err := h.RedisClient.Get(fmt.Sprintf("%s:%s", constants.RefreshToken, refreshToken.Value))
		if err != nil {
			return user, false, err
		} else if email == "" {
			return user, false, nil
		}

		claims, err := jwt_util.ParseJWTClaims(refreshToken.Value, h.RefreshTokenSecret)
		if err != nil {
			return user, false, err
		}

		name, ok := claims[constants.UserName].(string)
		if !ok {
			return user, false, errors.New("invalid name in token claims")
		}
		err = h.CreateUserSession(name, email, ctx)
		if err != nil {
			return user, false, err
		}

		user.Email = email
		user.Name = name
		return user, true, nil
	}

	claims, err := jwt_util.ParseJWTClaims(accessToken.Value, h.AccessTokenSecret)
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
