package handler

import (
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
)

func (h *APIHandler) SearchFacets(ctx echo.Context) error {
	var facetSearchRequest api.FacetSearchRequest
	if err := ctx.Bind(&facetSearchRequest); err != nil {
		log.Errorf("Failed to bind search facets payload: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid search facets request payload"),
		})
	}

	var fieldName string
	switch facetSearchRequest.FacetType {
	case api.Company:
		fieldName = constants.JobCompanyName
	case api.Location:
		fieldName = constants.JobLocation
	default:
		log.Errorf("Invalid facet search type: %v", facetSearchRequest.FacetType)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid facet type. Must be 'company' or 'location'."),
		})
	}

	filter := map[string]interface{}{
		fieldName: bson.M{
			"$regex":   "^" + facetSearchRequest.Query,
			"$options": "i", // case-insensitive
		},
	}

	results, err := h.MongoDBClient.Distinct(h.CompanyMetaDataCollection, fieldName, filter, nil)
	if err != nil {
		log.Errorf("Failed to get distinct %s values: %v", fieldName, err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to fetch suggestions"),
		})
	}

	// Convert results to []string
	suggestions := []string{}
	count := 0
	for _, r := range results {
		if str, ok := r.(string); ok {
			suggestions = append(suggestions, str)
			count++
			if count >= constants.SuggestionsMaxLimit {
				break
			}
		}
	}

	return ctx.JSON(http.StatusOK, api.FacetSearchResponse{
		Suggestions: &suggestions,
	})

}
