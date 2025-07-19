package main

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"log"
	"path/filepath"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/config"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/handler"
	"spyderstack-backend/internal/oauth"
	"spyderstack-backend/internal/session_manager"
	serverLog "spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/mongodb"
	"spyderstack-backend/pkg/redis"
	"time"
)

const (
	UserCollectionConfig            = "users"
	JobsCollectionConfig            = "jobs"
	CompanyMetaDataCollectionConfig = "companyMetaData"
	Port                            = "8080"
)

func main() {

	configData, err := config.LoadConfig()

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	serverLog.NewLogger(serverLog.LoggerConfig{
		EnableCloudLogging: configData.LogService.EnableCloudLogging,
		CloudEndpoint:      configData.LogService.CloudEndpoint,
		AuthToken:          configData.LogService.AuthToken,
		Level:              configData.LogService.Level,
		Compress:           configData.LogService.Compress,
		LogMaxSizeMB:       configData.LogService.MaxSizeMB,
		LogMaxBackups:      configData.LogService.MaxBackups,
		LogMaxAgeDays:      configData.LogService.MaxAgeDays,
	})

	absLogPath, _ := filepath.Abs(`.logs/app.log`)
	serverLog.Infof("Absolute path of log file: ", absLogPath)

	redisClient, err := redis.NewRedisClient(configData.RedisService.Host, configData.RedisService.Port, configData.RedisService.Password)
	if err != nil {
		log.Fatalf("Failed to connect to redis server %v", err)
	}

	mongoDBConnectionTimeout := configData.MongoDBService.Collections[JobsCollectionConfig].Timeout * time.Second
	mongoDBClient, err := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database, mongoDBConnectionTimeout)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	var googleOAuthConfig = &oauth2.Config{
		ClientID:     configData.GoogleService.ClientID,
		ClientSecret: configData.GoogleService.ClientSecret,
		RedirectURL:  configData.GoogleService.RedirectURL,
		Endpoint:     google.Endpoint,
	}

	sessionManager := &session_manager.SessionManager{
		AccessTokenSecret:  configData.JWTService.Tokens[constants.AccessToken].Secret,
		AccessTokenExpiry:  configData.JWTService.Tokens[constants.AccessToken].Expiry * time.Second,
		RefreshTokenSecret: configData.JWTService.Tokens[constants.RefreshToken].Secret,
		RefreshTokenExpiry: configData.JWTService.Tokens[constants.RefreshToken].Expiry * time.Second,
		RedisClient:        redisClient,
	}

	handler := &handler.APIHandler{
		UserCollection:            configData.MongoDBService.Collections[UserCollectionConfig].Name,
		JobsCollection:            configData.MongoDBService.Collections[JobsCollectionConfig].Name,
		CompanyMetaDataCollection: configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Name,
		SessionManager:            sessionManager,
		MongoDBClient:             mongoDBClient,
		RedisClient:               redisClient,
		OAuthClient:               &oauth.GoogleOAuthWrapper{Config: googleOAuthConfig},
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	api.RegisterHandlers(e, handler)

	if err := e.Start(":" + Port); err != nil {
		serverLog.Errorf(fmt.Sprintf("Failed to start server: %v", err))
	}
}
