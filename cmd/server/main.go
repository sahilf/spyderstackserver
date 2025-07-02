package main

import (
	"fmt"
	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"log"
	"path/filepath"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/config"
	"spyderstack-backend/internal/handler"
	"spyderstack-backend/internal/oauth"
	serverLog "spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/mongodb"
	"time"
)

const (
	CommandLineMessage              = ""
	UserCollectionConfig            = "users"
	JobsCollectionConfig            = "jobs"
	CompanyMetaDataCollectionConfig = "companyMetaData"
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

	mongoDBConnectionTimeout := configData.MongoDBService.Collections[JobsCollectionConfig].Timeout * time.Second
	mongoDBClient, err := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database, mongoDBConnectionTimeout)
	if err != nil {

		serverLog.Errorf(fmt.Sprintf("Failed to connect to MongoDB: %v", err))
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	var googleOAuthConfig = &oauth2.Config{
		ClientID:     configData.GoogleService.ClientID,
		ClientSecret: configData.GoogleService.ClientSecret,
		RedirectURL:  configData.GoogleService.RedirectURL,
		Endpoint:     google.Endpoint,
	}

	store := sessions.NewCookieStore([]byte(configData.GoogleService.CookieSecret))

	handler := &handler.APIHandler{
		UserCollection:            configData.MongoDBService.Collections[UserCollectionConfig].Name,
		JobsCollection:            configData.MongoDBService.Collections[JobsCollectionConfig].Name,
		CompanyMetaDataCollection: configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Name,
		MongoDBClient:             mongoDBClient,
		SessionStore:              store,
		OAuthClient:               &oauth.GoogleOAuthWrapper{Config: googleOAuthConfig},
	}

	api.RegisterHandlers(e, handler)

	port := "8080"
	if err := e.Start(":" + port); err != nil {
		serverLog.Errorf(fmt.Sprintf("Failed to start server: %v", err))
	}
}
