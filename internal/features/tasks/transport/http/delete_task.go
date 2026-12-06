package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/jacoby3210/ToDo-App/internal/core/logger"
	core_http_response "github.com/jacoby3210/ToDo-App/internal/core/transport/http/response"
	core_http_utils "github.com/jacoby3210/ToDo-App/internal/core/transport/http/utils"
)

func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromNewContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_utils.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to parse task ID path value")
		return
	}

	if err := h.tasksService.DeleteTask(ctx, taskID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete task")
		return
	}

	responseHandler.NoContentResponse()
}
