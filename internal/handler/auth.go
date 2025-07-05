package handler

import (
	"context"
	"encoding/json"
	"github.com/gorilla/sessions"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/db"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	USER_INFO_URL = "https://www.googleapis.com/oauth2/v2/userinfo"
	SESSION_NAME  = "spydersstack_session"
	SESSION_TIME  = 3600
	HOME_URL      = "http://localhost:8080"
)

// HandleGoogleCallback handles the OAuth2 callback, fetches user profile, and returns user info.
func (h *APIHandler) HandleGoogleCallback(ctx echo.Context, params api.HandleGoogleCallbackParams) error {

	// Exchange authorization code for access token
	token, err := h.OAuthClient.Exchange(context.Background(), params.Code)
	if err != nil {
		log.Errorf("Failed to exchange code for token(google oauth) :  %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Failed to exchange code for token"),
		})
	}

	// Use access token to fetch user profile
	client := h.OAuthClient.Client(context.Background(), token)
	resp, err := client.Get(USER_INFO_URL)
	if err != nil {
		log.Errorf("Failed to fetch user info : %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to fetch user info"),
		})
	}
	defer resp.Body.Close()

	// Decode user info
	var user api.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		log.Errorf("Invalid user info response : %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Invalid user info response"),
		})
	}

	// create session
	req := ctx.Request()
	res := ctx.Response()

	session, err := h.SessionStore.Get(req, SESSION_NAME)
	if err != nil {
		log.Errorf("Failed to create session: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to create session"),
		})
	}

	session.Values[constants.UserEmail] = user.Email
	session.Values[constants.UserName] = user.Name

	//set session expiration
	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   SESSION_TIME,
		HttpOnly: true,
	}

	// Save session
	if err := session.Save(req, res); err != nil {
		log.Errorf("Failed to save session: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to save session"),
		})
	}

	//Create a new user in db if does not exist
	filter := map[string]interface{}{constants.UserEmail: user.Email}
	userDoc, err := h.MongoDBClient.FindOne(h.UserCollection, filter, nil)
	if err != nil {
		log.Errorf("Failed to find user by email: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Database error while finding user"),
		})
	}

	if userDoc == nil {
		newUser := db.User{
			Name:             user.Name,
			Email:            user.Email,
			CreatedTimeStamp: time.Now(),
		}
		_, err := h.MongoDBClient.Insert(h.UserCollection, newUser, nil)
		if err != nil {
			log.Errorf("Failed to create new user: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to create new user"),
			})
		}
	}

	// Return user object to frontend
	frontEndUrl := HOME_URL
	if params.State != nil {
		frontEndUrl = HOME_URL + "/" + *params.State
	}
	return ctx.Redirect(http.StatusFound, frontEndUrl)
}

func (h *APIHandler) LogoutUser(ctx echo.Context) error {
	// Retrieve the session
	session, err := h.SessionStore.Get(ctx.Request(), SESSION_NAME)
	if err != nil {
		log.Errorf("Failed to retrieve session: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to retrieve session"),
		})
	}

	// Clear session values and invalidate cookie
	session.Options.MaxAge = -1

	if err := session.Save(ctx.Request(), ctx.Response()); err != nil {
		log.Errorf("Failed to clear session: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to clear session"),
		})
	}

	return ctx.JSON(http.StatusOK, api.LogoutResponse{
		Message: utils.Pointer("Logout successful"),
	})
}

func (h *APIHandler) GetSessionStatus(ctx echo.Context) error {
	req := ctx.Request()

	session, err := h.SessionStore.Get(req, SESSION_NAME)
	if err != nil {
		log.Errorf("Failed to get session: %v", err)
		return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
			Error: utils.Pointer("User not logged in"),
		})
	}
	name, nameOK := session.Values[constants.UserName].(string)
	email, emailOK := session.Values[constants.UserEmail].(string)

	if !nameOK || !emailOK {
		return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
			Error: utils.Pointer("User not logged in"),
		})
	}

	return ctx.JSON(http.StatusOK, api.User{
		Name:  name,
		Email: email,
	})

}
