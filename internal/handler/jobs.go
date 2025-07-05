package handler

import (
	"encoding/json"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/pkg/log"
	"spyderstack-backend/pkg/utils"
	"time"
)

func (h *APIHandler) SearchJobs(ctx echo.Context) error {
	var jobSearchRequest api.JobSearchRequest
	if err := ctx.Bind(&jobSearchRequest); err != nil {
		log.Errorf("Failed to bind search jobs request payload: %v", err)
		return ctx.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: utils.Pointer("Invalid jobs search request payload"),
		})
	}

	offset := int64(*jobSearchRequest.Offset)

	if offset > 0 {
		session, err := h.SessionStore.Get(ctx.Request(), SESSION_NAME)
		if err != nil || session.Values[constants.UserEmail] == nil {
			return ctx.JSON(http.StatusUnauthorized, api.ErrorResponse{
				Error: utils.Pointer("Please log in to see more jobs."),
			})
		}
	}

	opts := options.Find()
	if jobSearchRequest.Limit != nil {
		opts.SetLimit(int64(*jobSearchRequest.Limit))
	}
	if jobSearchRequest.Offset != nil {
		opts.SetSkip(offset)
	}
	opts.SetSort(bson.D{{Key: constants.JobCreatedTimestamp, Value: -1}})

	filter := map[string]interface{}{}

	if jobSearchRequest.Title != nil && *jobSearchRequest.Title != "" {
		filter[constants.JobTitle] = bson.M{
			"$regex":   *jobSearchRequest.Title,
			"$options": "i",
		}
	}

	if jobSearchRequest.Companies != nil && len(*jobSearchRequest.Companies) > 0 {
		filter[constants.JobCompanyName] = bson.M{"$in": *jobSearchRequest.Companies}
	}

	if jobSearchRequest.Locations != nil && len(*jobSearchRequest.Locations) > 0 {
		filter[constants.JobLocation] = bson.M{"$in": *jobSearchRequest.Locations}
	}

	if jobSearchRequest.ExperienceLevel != nil && *jobSearchRequest.ExperienceLevel != "" {
		filter[constants.JobExperienceLevel] = *jobSearchRequest.ExperienceLevel
	}

	if jobSearchRequest.DatePosted != nil && *jobSearchRequest.DatePosted > 0 {
		t := time.Now().Add(-time.Duration(*jobSearchRequest.DatePosted) * time.Second)
		filter[constants.JobCreatedTimestamp] = bson.M{"$gte": t}

	}

	if jobSearchRequest.JobExtracted != nil && *jobSearchRequest.JobExtracted > 0 {
		t := time.Now().Add(-time.Duration(*jobSearchRequest.JobExtracted) * time.Second)
		filter[constants.JobExtractedTimestamp] = bson.M{"$gte": t}
	}
	count := int64(0)
	if offset == 0 {
		var err error
		count, err = h.MongoDBClient.Count(h.JobsCollection, filter, nil)
		if err != nil {
			log.Errorf("Failed to count jobs: %v", err)
			return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
				Error: utils.Pointer("Failed to count jobs"),
			})
		}
	}

	docs, err := h.MongoDBClient.Find(h.JobsCollection, filter, nil, opts)
	if err != nil {
		log.Errorf("Failed to find jobs documents: %v", err)
		return ctx.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: utils.Pointer("Failed to fetch jobs"),
		})
	}

	jobs := make([]api.Job, 0, len(docs))
	for _, doc := range docs {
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

	response := api.JobSearchResponse{
		TotalCount: int(count),
		Jobs:       jobs,
	}

	return ctx.JSON(http.StatusOK, response)

}
