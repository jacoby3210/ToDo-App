package users_transport_http

import (
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/jacoby3210/ToDo-App/internal/core/domain"
	core_logger "github.com/jacoby3210/ToDo-App/internal/core/logger"
	core_http_request "github.com/jacoby3210/ToDo-App/internal/core/transport/http/request"
	core_http_response "github.com/jacoby3210/ToDo-App/internal/core/transport/http/response"
	core_http_types "github.com/jacoby3210/ToDo-App/internal/core/transport/http/types"
	core_http_utils "github.com/jacoby3210/ToDo-App/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number"`
}

func (r PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("full_name cannot be null")
		}

		fullNameLength := utf8.RuneCountInString(*r.FullName.Value)
		if fullNameLength < 3 || fullNameLength > 100 {
			return fmt.Errorf("full_name must contain between 3 and 100 characters")
		}
	}

	if r.PhoneNumber.Set && r.PhoneNumber.Value != nil {
		phoneNumberLength := utf8.RuneCountInString(*r.PhoneNumber.Value)
		if phoneNumberLength < 10 || phoneNumberLength > 15 {
			return fmt.Errorf("phone_number must contain between 10 and 15 characters")
		}
	}

	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromNewContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, err := core_http_utils.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to parse user ID path value")
		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userPatch := userPatchFromRequest(request)
	user, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")
		return
	}

	response := PatchUserResponse(userDTOFromDomain(user))
	responseHandler.JSONResponse(response, http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		FullName:    request.FullName.ToDomain(),
		PhoneNumber: request.PhoneNumber.ToDomain(),
	}
}
