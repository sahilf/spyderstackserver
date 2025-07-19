package handler

import (
	"spyderstack-backend/internal/oauth"
	"spyderstack-backend/pkg/mongodb"
	"spyderstack-backend/pkg/redis"
	"time"
)

type APIHandler struct {
	UserCollection            string
	JobsCollection            string
	CompanyMetaDataCollection string
	AccessTokenSecret         string
	AccessTokenExpiry         time.Duration
	RefreshTokenSecret        string
	RefreshTokenExpiry        time.Duration
	MongoDBClient             mongodb.DbClient
	RedisClient               redis.RedisClient
	OAuthClient               oauth.OAuthClient
}
