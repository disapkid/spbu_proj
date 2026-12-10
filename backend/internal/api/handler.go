package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"

	"spbu_proj/internal/api/check_login"
	"spbu_proj/internal/api/get_application_list"
	"spbu_proj/internal/api/get_personal_data"
	"spbu_proj/internal/api/login"
	"spbu_proj/internal/api/patch_application"
	"spbu_proj/internal/api/put_application"
	"spbu_proj/internal/api/register"
	"spbu_proj/internal/domain/dto"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	"spbu_proj/internal/generated"
	checklogin "spbu_proj/internal/usecase/check_login"
	listapplications "spbu_proj/internal/usecase/get_application_list_required"
	getprofile "spbu_proj/internal/usecase/get_personal_data_request"
	patchapplication "spbu_proj/internal/usecase/patch_application_request"
	putapplication "spbu_proj/internal/usecase/put_application_request"
	registeruser "spbu_proj/internal/usecase/register"
	"spbu_proj/internal/usecase/session"
)

type UseCases struct {
	Register          *registeruser.UseCase
	CheckLogin        *checklogin.UseCase
	Sessions          *session.UseCase
	ListApplications  *listapplications.UseCase
	ReadProfile       *getprofile.UseCase
	CreateApplication *putapplication.UseCase
	EditApplication   *patchapplication.UseCase
}

type handler struct {
	register.RegisterHandler
	check_login.CheckLoginHandler
	login.LoginHandler
	get_application_list.GetApplicationListHandler
	get_personal_data.GetPersonalDataHandler
	put_application.PutApplicationHandler
	patch_application.PatchApplicationHandler
}

func NewServer(useCases UseCases) (http.Handler, error) {
	httpHandler := handler{
		RegisterHandler:           register.New(useCases.Register.Register),
		CheckLoginHandler:         check_login.New(useCases.CheckLogin.CheckLogin),
		LoginHandler:              login.New(useCases.Sessions.Login),
		GetApplicationListHandler: get_application_list.New(useCases.ListApplications.GetApplicationList),
		GetPersonalDataHandler:    get_personal_data.New(useCases.ReadProfile.GetPersonalData),
		PutApplicationHandler:     put_application.New(useCases.CreateApplication.PutApplication),
		PatchApplicationHandler:   patch_application.New(useCases.EditApplication.PatchApplication),
	}
	server, err := generated.NewServer(httpHandler, bearerAuth{sessions: useCases.Sessions},
		generated.WithPathPrefix("/api/v1"),
		generated.WithErrorHandler(handleError),
		generated.WithMaxMultipartMemory(1<<20),
	)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.Context().Err(); err != nil {
			handleError(r.Context(), w, r, err)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if r.URL.Path == "/api/v1/auth/check-login" {
				w.Header().Set("Cache-Control", "no-store")
			}
		case http.MethodPut:
			r.Body = http.MaxBytesReader(w, r.Body, model.MaxDocumentsSize+(1<<20))
		case http.MethodPatch:
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		case http.MethodPost:
			r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
			w.Header().Set("Cache-Control", "no-store")
		}
		server.ServeHTTP(w, r)
	}), nil
}

func handleError(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	status, responseErr := http.StatusInternalServerError, domainerrors.ErrInternal
	var securityError *ogenerrors.SecurityError
	var paramsError *ogenerrors.DecodeParamsError
	var paramError *ogenerrors.DecodeParamError
	var requestError *ogenerrors.DecodeRequestError
	var invalid domainerrors.InvalidData
	switch {
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		// Keep the generic error response for interrupted requests.
	case errors.As(err, &securityError) && errors.Is(err, domainerrors.ErrInternal):
		status, responseErr = http.StatusInternalServerError, domainerrors.ErrInternal
	case errors.As(err, &securityError):
		w.Header().Set("WWW-Authenticate", "Bearer")
		status, responseErr = http.StatusUnauthorized, domainerrors.ErrUnauthorized
	case errors.As(err, &paramsError):
		query := r.URL.Query()
		if paramsError.OperationName() == generated.GetApplicationListOperation &&
			strings.TrimSpace(query.Get("userId")) != "" &&
			errors.As(err, &paramError) && paramError.Name == "filter" && !query.Has("filter") {
			status, responseErr = http.StatusNotFound, domainerrors.ErrMissingFilter
		} else {
			status, responseErr = http.StatusBadRequest, domainerrors.ErrInvalidParams
		}
	case errors.As(err, &requestError):
		status, responseErr = http.StatusBadRequest, domainerrors.ErrInvalidRequest
	case errors.Is(err, domainerrors.ErrLoginTaken):
		status, responseErr = http.StatusConflict, domainerrors.ErrLoginTaken
	case errors.Is(err, domainerrors.ErrInvalidCredentials):
		status, responseErr = http.StatusUnauthorized, domainerrors.ErrInvalidCredentials
	case errors.Is(err, domainerrors.ErrForbidden):
		status, responseErr = http.StatusForbidden, domainerrors.ErrForbidden
	case errors.Is(err, domainerrors.ErrProfileNotFound):
		status, responseErr = http.StatusNotFound, domainerrors.ErrProfileNotFound
	case errors.Is(err, domainerrors.ErrApplicationNotFound):
		status, responseErr = http.StatusNotFound, domainerrors.ErrApplicationNotFound
	case errors.As(err, &invalid):
		status, responseErr = http.StatusBadRequest, invalid
	default:
		slog.ErrorContext(ctx, "HTTP server error", "method", r.Method, "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dto.Error(responseErr))
}

var _ generated.Handler = handler{}
