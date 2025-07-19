package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/db"
	"spyderstack-backend/internal/session_manager"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const ()

// HandleGoogleCallback handles the OAuth2 callback, fetches user profile, and returns user info.
func (h *APIHandler) HandleGoogleCallback(ctx echo.Context, params api.HandleGoogleCallbackParams) error {

	// User cancelled sign-in or code is missing
	if params.Code == nil || *params.Code == "" {
		log.Infof("User cancelled sign-in or code is missing in Google OAuth callback")
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}

	// Exchange authorization code for access oauthToken
	oauthToken, err := h.OAuthClient.Exchange(context.Background(), *params.Code)
	if err != nil {
		log.Errorf("Failed to exchange code for oauthToken(google oauth) :  %v", err)
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}

	// Use oauthToken to fetch user profile
	client := h.OAuthClient.Client(context.Background(), oauthToken)
	resp, err := client.Get(constants.UserInfoUrl)
	if err != nil {
		log.Errorf("Failed to fetch user info from google : %v", err)
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}
	defer resp.Body.Close()

	// Decode user info
	var user api.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		log.Errorf("Invalid user info response from google : %v", err)
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}

	//Create a new user in db if does not exist
	filter := map[string]interface{}{constants.UserEmail: user.Email}
	userDoc, err := h.MongoDBClient.FindOne(h.UserCollection, filter, nil)
	if err != nil {
		log.Errorf("Failed to find user by email %s in MongoDB: %v", user.Email, err)
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}
	if userDoc == nil {
		newUser := db.User{
			Name:             user.Name,
			Email:            user.Email,
			CreatedTimeStamp: time.Now(),
		}
		_, err := h.MongoDBClient.Insert(h.UserCollection, newUser, nil)
		if err != nil {
			log.Errorf("Failed to create new user in mongodb: %v", err)
			return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
		}
	}

	err = h.SessionManager.CreateUserSession(user.Name, user.Email, ctx)
	if err != nil {
		log.Errorf("Failed to create user session: %v", err)
		return ctx.Redirect(http.StatusTemporaryRedirect, constants.HomeUrl)
	}

	cookies := ctx.Cookies()
	var cookieHeader string
	for _, c := range cookies {
		log.Infof("Cookie Header: %v %v", c.Name, c.Value)
		cookieHeader += fmt.Sprintf("%s=%s; ", c.Name, c.Value)
	}
	cookieHeader = strings.TrimRight(cookieHeader, "; ")
	log.Infof("Use this Cookie header in Postman: %s", cookieHeader)

	frontEndUrl := constants.HomeUrl
	if params.State != nil {
		frontEndUrl = constants.HomeUrl + "/" + *params.State
	}

	return ctx.Redirect(http.StatusFound, frontEndUrl)
}

// GetSessionStatus checks if the access jwt_util is valid and returns user info
func (h *APIHandler) GetSessionStatus(ctx echo.Context) error {

	user := api.User{}
	user, sessionValidated, err := h.SessionManager.ValidateSession(ctx)

	if !sessionValidated {

		if err != nil {
			log.Errorf("Failed to validate session: %v", err)
		}

		return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
			Error: utils.Pointer("Session is not valid or has expired. Please login again."),
		})
	}
	return ctx.JSON(http.StatusOK, user)
}

// LogoutUser clears access and refresh token cookies
func (h *APIHandler) LogoutUser(ctx echo.Context) error {
	refreshToken, err := ctx.Cookie(constants.RefreshToken)
	if err != nil {

		if !errors.Is(err, http.ErrNoCookie) {
			log.Errorf("Unexpected error retrieving refresh token cookie: %v", err)
		}
		return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
			Error: utils.Pointer("Failed to logout user"),
		})

	}

	err = h.RedisClient.Del(refreshToken.Value) // Remove refresh token from Redis
	if err != nil {
		log.Errorf("Failed to delete refresh token from Redis: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to logout user"),
		})
	}

	session_manager.SetSessionCookie(ctx, constants.AccessToken, "", -1)
	session_manager.SetSessionCookie(ctx, constants.RefreshToken, "", -1)

	return ctx.JSON(http.StatusOK, api.LogoutResponse{
		Message: utils.Pointer("Logout successful"),
	})
}
