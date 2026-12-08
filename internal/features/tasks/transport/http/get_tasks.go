package tasks_transport_http

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
	core_logger "github.com/jacoby3210/ToDo-App/internal/core/logger"
	core_http_response "github.com/jacoby3210/ToDo-App/internal/core/transport/http/response"
	core_http_utils "github.com/jacoby3210/ToDo-App/internal/core/transport/http/utils"
)

type GetTasksResponse []TaskDTOResponse

func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromNewContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, limit, offset, err := getTasksQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get 'user_id'/'limit'/'offset' query param",
		)
		return
	}

	tasksDomains, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tasks")
		return
	}

	response := GetTasksResponse(tasksDTOFromDomain(tasksDomains))
	responseHandler.JSONResponse(response, http.StatusOK)
}

func getTasksQueryParams(r *http.Request) (*uuid.UUID, *int, *int, error) {
	const (
		limitQueryParam  = "limit"
		offsetQueryParam = "offset"
		userIDQueryParam = "user_id"
	)

	var userID *uuid.UUID
	if param := r.URL.Query().Get(userIDQueryParam); param != "" {
		id, err := uuid.Parse(param)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("invalid 'user_id' query param: %v: %w", err, core_errors.ErrInvalidArgument)
		}
		userID = &id
	}

	limit, err := core_http_utils.GetIntQueryParam(r, limitQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_utils.GetIntQueryParam(r, offsetQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}
	return userID, limit, offset, nil
}
