package handler

import (
	"github.com/gorilla/sessions"
	"spyderstack-backend/internal/oauth"
	"spyderstack-backend/pkg/mongodb"
)

type APIHandler struct {
	UserCollection            string
	JobsCollection            string
	CompanyMetaDataCollection string
	MongoDBClient             mongodb.DbClient
	SessionStore              *sessions.CookieStore
	OAuthClient               oauth.OAuthClient
}
