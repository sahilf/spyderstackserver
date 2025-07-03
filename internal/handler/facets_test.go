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

func TestSearchFacets_Company(t *testing.T) {
	e := echo.New()

	configData, _ := config.LoadConfig()
	mongoDBClient, _ := mongodb.NewMongoDBClient(configData.MongoDBService.Host, configData.MongoDBService.Database,
		configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Timeout*time.Second)

	h := APIHandler{
		MongoDBClient:             mongoDBClient,
		CompanyMetaDataCollection: configData.MongoDBService.Collections[CompanyMetaDataCollectionConfig].Name,
	}

	reqBody := api.FacetSearchRequest{
		FacetType: api.Company,
		Query:     "Am",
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
	assert.LessOrEqual(t, len(*resp.Suggestions), constants.SuggestionsMaxLimit)
}

func TestSearchFacets_Location(t *testing.T) {
	e := echo.New()
	h := APIHandler{}

	// Mock HTTP client or use httptest.Server if FetchLocationSuggestions needs real HTTP
	// For now, assume the endpoint is reachable and returns a known response

	reqBody := api.FacetSearchRequest{
		FacetType: api.Location,
		Query:     "Bengaluru",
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
	// Example: check for a known formatted address
	assert.Contains(t, *resp.Suggestions, "Bengaluru, Karnataka, IN")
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
