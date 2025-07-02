package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/config"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/pkg/mongodb"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

const (
	CompanyMetaDataCollectionConfig = "companyMetaData"
)

func SetUpMongoDBClient() mongodb.DbClient {
	configData, _ := config.LoadConfig()
	mongoDBClient, _ := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database,
		configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Timeout*time.Second)

	return mongoDBClient
}

func TestSearchFacets_Success(t *testing.T) {
	e := echo.New()
	mockDB := SetUpMongoDBClient()

	h := APIHandler{
		MongoDBClient:             mockDB,
		CompanyMetaDataCollection: CompanyMetaDataCollectionConfig,
	}

	reqBody := api.FacetSearchRequest{
		FacetType: api.Company,
		Query:     "A",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/search-facets", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err := h.SearchFacets(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp api.FacetSearchResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)

	assert.NotNil(t, resp.Suggestions)
	assert.Contains(t, *resp.Suggestions, "Amazon")
	//assert.Containsf(t, *resp.Suggestions, "Amadeus")
	assert.LessOrEqual(t, len(*resp.Suggestions), constants.SuggestionsMaxLimit)
}

func TestSearchFacets_InvalidFacetType(t *testing.T) {
	e := echo.New()
	h := APIHandler{}

	reqBody := `{"facetType": "invalid", "query": "Ama"}`
	req := httptest.NewRequest(http.MethodPost, "/search-facets", bytes.NewReader([]byte(reqBody)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err := h.SearchFacets(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSearchFacets_BindError(t *testing.T) {
	e := echo.New()
	h := APIHandler{}

	req := httptest.NewRequest(http.MethodPost, "/search-facets", bytes.NewReader([]byte("invalid-json")))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err := h.SearchFacets(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
