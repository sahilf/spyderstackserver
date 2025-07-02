package handler

import (
	"bytes"
	"encoding/json"
	"github.com/gorilla/sessions"
	"net/http"
	"net/http/httptest"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/config"
	"spyderstack-backend/pkg/mongodb"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestSearchJobs_Success(t *testing.T) {
	e := echo.New()

	configData, err := config.LoadConfig()
	assert.Nil(t, err)
	mongoDBClient, _ := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database,
		configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Timeout*time.Second)

	secret := ""

	store := sessions.NewCookieStore([]byte(secret))

	h := APIHandler{
		MongoDBClient:  mongoDBClient,
		JobsCollection: CompanyMetaDataCollectionConfig,
		SessionStore:   store,
	}

	reqBody := api.JobSearchRequest{
		Title:           ptrString("Engineer"),
		Companies:       &[]string{"Amazon"},
		ExperienceLevel: (*api.JobSearchRequestExperienceLevel)(ptrString("Experienced")),
		DatePosted:      ptrInt(86400),
		Limit:           ptrInt(20),
		Offset:          ptrInt(0),
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/search-jobs", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err = h.SearchJobs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var jobs []api.JobSearchResponse
	json.Unmarshal(rec.Body.Bytes(), &jobs)
	assert.LessOrEqual(t, len(jobs), 20)
}

func TestSearchJobs_BindError(t *testing.T) {
	e := echo.New()
	h := APIHandler{}

	req := httptest.NewRequest(http.MethodPost, "/search-jobs", bytes.NewReader([]byte("invalid-json")))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err := h.SearchJobs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSearchJobs_Unauthorized(t *testing.T) {
	e := echo.New()
	configData, err := config.LoadConfig()
	assert.Nil(t, err)
	mongoDBClient, _ := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database,
		configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Timeout*time.Second)

	secret := ""

	store := sessions.NewCookieStore([]byte(secret))

	h := APIHandler{
		MongoDBClient:  mongoDBClient,
		JobsCollection: CompanyMetaDataCollectionConfig,
		SessionStore:   store,
	}

	reqBody := api.JobSearchRequest{
		Offset: ptrInt(10), // triggers session check
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/search-jobs", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err = h.SearchJobs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func ptrString(s string) *string { return &s }
func ptrInt(i int) *int          { return &i }
