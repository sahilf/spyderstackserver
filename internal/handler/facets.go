package handler

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson"
	"net/http"
	"net/url"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
)

const (
	GEOCODING_API_URL = "https://hiring.cafe/api/searchLocation?query=%s"
)

func (h *APIHandler) SearchFacets(ctx echo.Context) error {
	var facetSearchRequest api.FacetSearchRequest
	if err := ctx.Bind(&facetSearchRequest); err != nil {
		log.Errorf("Failed to bind search facets payload: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid search facets request payload"),
		})
	}

	var (
		suggestions []string
		err         error
	)
	switch facetSearchRequest.FacetType {
	case api.Company:
		suggestions, err = h.FetchCompanySuggestions(facetSearchRequest)
		if err != nil {
			log.Errorf("Failed to fetch company suggestions: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to fetch suggestions for company"),
			})
		}
	case api.Location:
		suggestions, err = h.FetchLocationSuggestions(facetSearchRequest)
		if err != nil {
			log.Errorf("Failed to fetch location suggestions: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to fetch location suggestions"),
			})
		}
	default:
		log.Errorf("Invalid facet search type: %v", facetSearchRequest.FacetType)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid facet type. Must be 'company' or 'location'."),
		})
	}

	return ctx.JSON(http.StatusOK, api.FacetSearchResponse{
		Suggestions: &suggestions,
	})

}

func (h *APIHandler) FetchCompanySuggestions(facetSearchRequest api.FacetSearchRequest) ([]string, error) {
	filter := map[string]interface{}{
		constants.JobCompanyName: bson.M{
			"$regex":   "^" + facetSearchRequest.Query,
			"$options": "i", // case-insensitive
		},
	}

	results, err := h.MongoDBClient.Distinct(h.CompanyMetaDataCollection, constants.JobCompanyName, filter, nil)
	if err != nil {
		return nil, err
	}
	suggestions := make([]string, 0)
	for _, r := range results {
		if str, ok := r.(string); ok {
			suggestions = append(suggestions, str)
			if len(suggestions) >= constants.SuggestionsMaxLimit {
				break
			}
		}
	}
	return suggestions, nil
}

func (h *APIHandler) FetchLocationSuggestions(facetSearchRequest api.FacetSearchRequest) ([]string, error) {

	geocodeURL := fmt.Sprintf(
		GEOCODING_API_URL,
		url.QueryEscape(facetSearchRequest.Query),
	)

	resp, err := http.Get(geocodeURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch location suggestions from google geocoding api: %w", err)
	}
	defer resp.Body.Close()

	var result []struct {
		PlaceDetail struct {
			FormattedAddress string `json:"formatted_address"`
		} `json:"placeDetail"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	suggestions := make([]string, 0, len(result))
	for _, r := range result {
		if r.PlaceDetail.FormattedAddress != "" {
			suggestions = append(suggestions, r.PlaceDetail.FormattedAddress)
			if len(suggestions) >= constants.SuggestionsMaxLimit {
				break
			}
		}
	}

	return suggestions, nil
}
