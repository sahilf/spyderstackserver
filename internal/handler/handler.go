package handler

import (
	"spyderstack-backend/internal/oauth"
	"spyderstack-backend/internal/session_manager"
	"spyderstack-backend/pkg/mongodb"
	"spyderstack-backend/pkg/redis"
)

type APIHandler struct {
	UserCollection            string
	JobsCollection            string
	CompanyMetaDataCollection string
	SessionManager            *session_manager.SessionManager
	MongoDBClient             mongodb.DbClient
	RedisClient               redis.RedisClient
	OAuthClient               oauth.OAuthClient
}
