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
	GeocodingApiUrl = "https://hiring.cafe/api/searchLocation?query=%s"
)

func (h *APIHandler) SearchFacets(ctx echo.Context, searchFacetsParams api.SearchFacetsParams) error {

	if err := ctx.Bind(&searchFacetsParams); err != nil {
		log.Errorf("Failed to bind search facets parameters: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid search facets request parameters"),
		})
	}

	var (
		suggestions []string
		err         error
	)
	switch searchFacetsParams.FacetType {
	case api.Company:
		suggestions, err = h.FetchCompanySuggestions(searchFacetsParams)
		if err != nil {
			log.Errorf("Failed to fetch company suggestions: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to fetch suggestions for company"),
			})
		}
	case api.Location:
		suggestions, err = h.FetchLocationSuggestions(searchFacetsParams)
		if err != nil {
			log.Errorf("Failed to fetch location suggestions: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to fetch location suggestions"),
			})
		}
	default:
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer(fmt.Sprintf("Invalid facet type. Must be %s or %s", api.Company, api.Location)),
		})
	}

	return ctx.JSON(http.StatusOK, api.FacetSearchResponse{
		Suggestions: &suggestions,
	})

}

func (h *APIHandler) FetchCompanySuggestions(searchFacetsParams api.SearchFacetsParams) ([]string, error) {
	filter := map[string]interface{}{
		constants.CompanyName: bson.M{
			"$regex":   "^" + searchFacetsParams.Query,
			"$options": "i", // case-insensitive
		},
	}

	results, err := h.MongoDBClient.Distinct(h.CompanyMetaDataCollection, constants.CompanyName, filter, nil)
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

func (h *APIHandler) FetchLocationSuggestions(searchFacetsParams api.SearchFacetsParams) ([]string, error) {

	geocodeURL := fmt.Sprintf(
		GeocodingApiUrl,
		url.QueryEscape(searchFacetsParams.Query),
	)

	resp, err := http.Get(geocodeURL)
	if err != nil {
		return nil, err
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
