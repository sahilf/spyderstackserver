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

const (
	JobsCollectionConfig = "jobs"
)

func TestSearchJobs_Success(t *testing.T) {
	e := echo.New()

	configData, err := config.LoadConfig()
	assert.Nil(t, err)
	mongoDBClient, _ := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database,
		configData.MongoDBService.Collections[JobsCollectionConfig].Timeout*time.Second)

	h := APIHandler{
		MongoDBClient:  mongoDBClient,
		JobsCollection: JobsCollectionConfig,
	}

	searchJobsParams := api.SearchJobsParams{
		Title:      ptrString("Engineer"),
		DatePosted: ptrInt(86400),
		Limit:      20,
		Offset:     0,
	}

	req := httptest.NewRequest(http.MethodGet, "/search-jobs", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err = h.JobsSearch(ctx, searchJobsParams)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var jobs []api.JobSearchResponse
	json.Unmarshal(rec.Body.Bytes(), &jobs)
	assert.LessOrEqual(t, len(jobs), 20)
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

	err = h.JobsSearch(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func ptrString(s string) *string { return &s }
func ptrInt(i int) *int          { return &i }
