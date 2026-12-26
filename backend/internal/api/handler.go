package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"spbu_proj/internal/api/check_login"
	"spbu_proj/internal/api/delete_application_draft"
	"spbu_proj/internal/api/download_achievement_document"
	"spbu_proj/internal/api/get_achievement_categories"
	"spbu_proj/internal/api/get_application_draft"
	"spbu_proj/internal/api/get_application_list"
	"spbu_proj/internal/api/get_avatar"
	"spbu_proj/internal/api/get_personal_data"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/api/login"
	"spbu_proj/internal/api/patch_admin_application_status"
	"spbu_proj/internal/api/put_application"
	"spbu_proj/internal/api/put_application_draft"
	"spbu_proj/internal/api/put_avatar"
	"spbu_proj/internal/api/register"
	"spbu_proj/internal/api/submit_application_draft"
	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
	"spbu_proj/internal/generated"
	"spbu_proj/internal/usecase/authenticate"
	checklogin "spbu_proj/internal/usecase/check_login"
	deletedraft "spbu_proj/internal/usecase/delete_application_draft"
	downloadevidence "spbu_proj/internal/usecase/download_achievement_document"
	categories "spbu_proj/internal/usecase/get_achievement_categories"
	getdraft "spbu_proj/internal/usecase/get_application_draft"
	listapplications "spbu_proj/internal/usecase/get_application_list"
	getavatar "spbu_proj/internal/usecase/get_avatar"
	getprofile "spbu_proj/internal/usecase/get_personal_data"
	loginuser "spbu_proj/internal/usecase/login"
	patchstatus "spbu_proj/internal/usecase/patch_admin_application_status"
	putapplication "spbu_proj/internal/usecase/put_application"
	putdraft "spbu_proj/internal/usecase/put_application_draft"
	putavatar "spbu_proj/internal/usecase/put_avatar"
	registeruser "spbu_proj/internal/usecase/register"
	submitdraft "spbu_proj/internal/usecase/submit_application_draft"
)

const avatarPath = "/api/v1/personal-data/avatar"

type UseCases struct {
	DownloadAchievementDocument *downloadevidence.UseCase
	SubmitApplicationDraft      *submitdraft.UseCase
	DeleteApplicationDraft      *deletedraft.UseCase
	PutApplication              *putapplication.UseCase
	PutApplicationDraft         *putdraft.UseCase
	GetApplicationDraft         *getdraft.UseCase
	GetAchievementCategories    *categories.UseCase
	GetAvatar                   *getavatar.UseCase
	PutAvatar                   *putavatar.UseCase
	Register                    *registeruser.UseCase
	CheckLogin                  *checklogin.UseCase
	Login                       *loginuser.UseCase
	Authenticate                *authenticate.UseCase
	ListApplications            *listapplications.UseCase
	ReadProfile                 *getprofile.UseCase
	ChangeApplicationStatus     *patchstatus.UseCase
}

type handler struct {
	download_achievement_document.DownloadAchievementDocumentHandler
	submit_application_draft.SubmitApplicationDraftHandler
	delete_application_draft.DeleteApplicationDraftHandler
	put_application.PutApplicationHandler
	put_application_draft.PutApplicationDraftHandler
	get_application_draft.GetApplicationDraftHandler
	get_achievement_categories.GetAchievementCategoriesHandler
	get_avatar.GetAvatarHandler
	register.RegisterHandler
	check_login.CheckLoginHandler
	login.LoginHandler
	get_application_list.GetApplicationListHandler
	get_personal_data.GetPersonalDataHandler
	put_avatar.PutAvatarHandler
	patch_admin_application_status.PatchAdminApplicationStatusHandler
}

func NewServer(useCases UseCases) (http.Handler, error) {
	httpHandler := handler{
		DownloadAchievementDocumentHandler: download_achievement_document.New(useCases.DownloadAchievementDocument.Download),
		SubmitApplicationDraftHandler:      submit_application_draft.New(useCases.SubmitApplicationDraft.Submit),
		DeleteApplicationDraftHandler:      delete_application_draft.New(useCases.DeleteApplicationDraft.Delete),
		PutApplicationHandler:              put_application.New(useCases.PutApplication.Update),
		PutApplicationDraftHandler:         put_application_draft.New(useCases.PutApplicationDraft.Save),
		GetApplicationDraftHandler:         get_application_draft.New(useCases.GetApplicationDraft.Get),
		GetAchievementCategoriesHandler:    get_achievement_categories.New(useCases.GetAchievementCategories.Search),
		GetAvatarHandler:                   get_avatar.New(useCases.GetAvatar.GetAvatar),
		PutAvatarHandler:                   put_avatar.New(useCases.PutAvatar.PutAvatar),
		RegisterHandler:                    register.New(useCases.Register.Register),
		CheckLoginHandler:                  check_login.New(useCases.CheckLogin.CheckLogin),
		LoginHandler:                       login.New(useCases.Login.Login),
		GetApplicationListHandler:          get_application_list.New(useCases.ListApplications.GetApplicationList),
		GetPersonalDataHandler:             get_personal_data.New(useCases.ReadProfile.GetPersonalData),
		PatchAdminApplicationStatusHandler: patch_admin_application_status.New(useCases.ChangeApplicationStatus.PatchAdminApplicationStatus),
	}
	server, err := generated.NewServer(httpHandler, bearerAuth{authenticate: useCases.Authenticate.Authenticate},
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
			if r.URL.Path == "/api/v1/auth/check-login" || r.URL.Path == avatarPath || r.URL.Path == "/api/v1/application-draft" || r.URL.Path == "/api/v1/applications" {
				w.Header().Set("Cache-Control", "no-store")
			}
		case http.MethodPut:
			limit := int64(application.MaxDocumentsSize)
			if r.URL.Path == avatarPath {
				limit = user.MaxAvatarSize
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit+(1<<20))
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
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		// Keep the generic error response for interrupted requests.
	case errors.Is(err, domainerrors.ErrAdminCannotSubmit):
		status, responseErr = http.StatusConflict, domainerrors.ErrAdminCannotSubmit
	case errors.Is(err, domainerrors.ErrApplicationConflict):
		status, responseErr = http.StatusConflict, domainerrors.ErrApplicationConflict
	case errors.As(err, &securityError) && errors.Is(err, domainerrors.ErrForbidden):
		status, responseErr = http.StatusForbidden, domainerrors.ErrForbidden
	case errors.As(err, &securityError) && errors.Is(err, domainerrors.ErrInternal):
		status, responseErr = http.StatusInternalServerError, domainerrors.ErrInternal
	case errors.As(err, &securityError):
		w.Header().Set("WWW-Authenticate", "Bearer")
		status, responseErr = http.StatusUnauthorized, domainerrors.ErrUnauthorized
	case errors.As(err, &paramsError):
		query := r.URL.Query()
		if paramsError.OperationName() == generated.GetApplicationListOperation &&
			errors.As(err, &paramError) && paramError.Name == "filter" && !query.Has("filter") {
			status, responseErr = http.StatusNotFound, domainerrors.ErrMissingFilter
		} else {
			status, responseErr = http.StatusBadRequest, domainerrors.ErrInvalidParams
		}
	case errors.Is(err, domainerrors.ErrAvatarTooLarge) || (r.URL.Path == avatarPath && errors.As(err, &tooLarge)):
		status, responseErr = http.StatusRequestEntityTooLarge, domainerrors.ErrAvatarTooLarge
	case errors.As(err, &requestError):
		status, responseErr = http.StatusBadRequest, domainerrors.ErrInvalidRequest
	case errors.Is(err, domainerrors.ErrDraftConflict):
		status, responseErr = http.StatusConflict, domainerrors.ErrDraftConflict
	case errors.Is(err, domainerrors.ErrLoginTaken):
		status, responseErr = http.StatusConflict, domainerrors.ErrLoginTaken
	case errors.Is(err, domainerrors.ErrInvalidStatusTransition):
		status, responseErr = http.StatusConflict, domainerrors.ErrInvalidStatusTransition
	case errors.Is(err, domainerrors.ErrInvalidCredentials):
		status, responseErr = http.StatusUnauthorized, domainerrors.ErrInvalidCredentials
	case errors.Is(err, domainerrors.ErrForbidden):
		status, responseErr = http.StatusForbidden, domainerrors.ErrForbidden
	case errors.Is(err, domainerrors.ErrAdminForbidden):
		status, responseErr = http.StatusForbidden, domainerrors.ErrAdminForbidden
	case errors.Is(err, domainerrors.ErrProfileNotFound):
		status, responseErr = http.StatusNotFound, domainerrors.ErrProfileNotFound
	case errors.Is(err, domainerrors.ErrDocumentNotFound):
		status, responseErr = http.StatusNotFound, domainerrors.ErrDocumentNotFound
	case errors.Is(err, domainerrors.ErrApplicationNotFound):
		status, responseErr = http.StatusNotFound, domainerrors.ErrApplicationNotFound
	case errors.As(err, &invalid):
		status, responseErr = http.StatusBadRequest, invalid
	default:
		slog.ErrorContext(ctx, "HTTP server error", "method", r.Method, "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response.Error(responseErr))
}

var _ generated.Handler = handler{}
