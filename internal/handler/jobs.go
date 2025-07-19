package handler

import (
	"encoding/base64"
	"encoding/json"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
	"strings"
	"time"
)

func (h *APIHandler) JobsSearch(ctx echo.Context, jobsSearchParams api.JobsSearchParams) error {

	if err := ctx.Bind(&jobsSearchParams); err != nil {
		log.Errorf("Failed to bind search jobs request parameters: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid jobs search request parameters"),
		})
	}

	offset := jobsSearchParams.Offset
	if offset > 0 {
		_, validSession, err := h.SessionManager.ValidateSession(ctx)

		if err != nil {
			log.Errorf("Failed to check if session is valid: %v", err)
		}
		if !validSession {
			return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
				Error: utils.Pointer("Please log in to see more jobs."),
			})
		}
	}

	opts := options.Find()
	opts.SetLimit(int64(jobsSearchParams.Limit))
	opts.SetSkip(int64(offset))
	opts.SetSort(bson.D{{Key: constants.JobCreatedTimestamp, Value: -1}})

	filter := CreateFilterFromParams(
		jobsSearchParams.Title,
		jobsSearchParams.Company,
		jobsSearchParams.Location,
		(*string)(jobsSearchParams.ExperienceLevel),
		jobsSearchParams.DatePosted,
		jobsSearchParams.JobExtracted,
		jobsSearchParams.GroupByType,
		jobsSearchParams.GroupByValue)

	log.Infof("Filter for jobs search: %v", filter)

	jobDocs, err := h.MongoDBClient.Find(h.JobsCollection, filter, nil, opts)
	if err != nil {
		log.Errorf("Failed to find jobs documents: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to fetch jobs"),
		})
	}

	jobs := make([]api.Job, 0, len(jobDocs))
	for _, doc := range jobDocs {
		jobByte, err := json.Marshal(doc)
		if err != nil {
			log.Errorf("Failed to marshal doc: %v", err)
			continue
		}
		var job api.Job
		if err := json.Unmarshal(jobByte, &job); err != nil {
			log.Errorf("Failed to unmarshal doc into Job: %v", err)
			continue
		}

		jobs = append(jobs, job)
	}

	response := api.JobsSearchResponse{
		Jobs: jobs,
	}

	return ctx.JSON(http.StatusOK, response)
}

func (h *APIHandler) JobsCount(ctx echo.Context, jobsCountParams api.JobsCountParams) error {

	if err := ctx.Bind(&jobsCountParams); err != nil {
		log.Errorf("Failed to bind search jobs count  parameters: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid jobs count request parameters"),
		})
	}

	filter := CreateFilterFromParams(
		jobsCountParams.Title,
		jobsCountParams.Company,
		jobsCountParams.Location,
		(*string)(jobsCountParams.ExperienceLevel),
		jobsCountParams.DatePosted,
		jobsCountParams.JobExtracted,
		nil,
		nil)

	count, err := h.MongoDBClient.Count(h.JobsCollection, filter, nil)
	if err != nil {
		log.Errorf("Failed to count jobs: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to count jobs"),
		})
	}

	jobDocs, err := h.MongoDBClient.Find(h.JobsCollection, filter, nil)
	if err != nil {
		log.Errorf("Failed to find jobs documents: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to fetch jobs"),
		})
	}

	var (
		companyCount  = make(map[string]int)
		locationCount = make(map[string]int)
	)

	for _, doc := range jobDocs {
		jobByte, err := json.Marshal(doc)
		if err != nil {
			log.Errorf("Failed to marshal doc: %v", err)
			continue
		}
		var job api.Job
		if err := json.Unmarshal(jobByte, &job); err != nil {
			log.Errorf("Failed to unmarshal doc into Job: %v", err)
			continue
		}

		companyCount[job.CompanyName]++
		locationCount[job.Location]++
	}

	response := api.JobsCountResponse{
		TotalCount: int(count),
		GroupBy: map[string]map[string]int{
			constants.CompanyName: companyCount,
			constants.JobLocation: locationCount,
		},
	}

	return ctx.JSON(http.StatusOK, response)
}

func CreateFilterFromParams(title *string, company *string, location *string, experienceLevel *string, datePosted *int, jobExtracted *int, groupByType *string, groupByValue *string) map[string]interface{} {
	filter := make(map[string]interface{})

	if title != nil && *title != "" {
		filter[constants.JobTitle] = bson.M{
			"$regex":   *title,
			"$options": "i",
		}
	}

	if company != nil && *company != "" {
		companies, err := DecodeString(*company)
		if err == nil && len(companies) > 0 {
			filter[constants.CompanyName] = bson.M{"$in": companies}
		}
	}

	if location != nil && *location != "" {
		locations, err := DecodeString(*location)
		if err == nil && len(locations) > 0 {
			filter[constants.JobLocation] = bson.M{"$in": locations}
		}
	}

	if experienceLevel != nil && *experienceLevel != "" {
		filter[constants.JobExperienceLevel] = *experienceLevel
	}

	if datePosted != nil && *datePosted > 0 {
		t := time.Now().Add(-time.Duration(*datePosted) * time.Second)
		filter[constants.JobCreatedTimestamp] = bson.M{"$gte": t}
	}

	if jobExtracted != nil && *jobExtracted > 0 {
		t := time.Now().Add(-time.Duration(*jobExtracted) * time.Second)
		filter[constants.JobExtractedTimestamp] = bson.M{"$gte": t}
	}

	if groupByType != nil && groupByValue != nil {
		switch *groupByType {
		case constants.CompanyName:
			filter[constants.CompanyName] = bson.M{"$in": []string{*groupByValue}}
		case constants.JobLocation:
			filter[constants.JobLocation] = bson.M{"$in": []string{*groupByValue}}
		default:
			log.Errorf("Invalid group by type: %s", *groupByType)
		}
	}

	return filter
}

func DecodeString(input string) ([]string, error) {
	decoded, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return nil, err
	}
	values := strings.Split(string(decoded), ",")
	for i := range values {
		values[i] = strings.TrimSpace(values[i])
	}
	return values, nil
}
