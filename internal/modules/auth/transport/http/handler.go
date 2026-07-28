package authhttp

import (
	"errors"
	"net/http"

	"dalibra-api/internal/modules/auth/domain"
	"dalibra-api/internal/modules/auth/service"
	"dalibra-api/internal/shared/httpx"
)

type Handler struct {
	service    *service.Service
	middleware *Middleware
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginData struct {
	AccessToken string      `json:"accessToken"`
	TokenType   string      `json:"tokenType"`
	ExpiresIn   int64       `json:"expiresIn"`
	User        domain.User `json:"user"`
}

type dataResponse struct {
	Data any `json:"data"`
}

func NewHandler(service *service.Service, middleware *Middleware) *Handler {
	return &Handler{service: service, middleware: middleware}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.Handle(
		"GET /api/v1/auth/me",
		h.middleware.RequireAdmin(http.HandlerFunc(h.me)),
	)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		httpx.Error(
			w,
			http.StatusBadRequest,
			"invalid_json",
			"Request body is not valid JSON.",
			nil,
		)
		return
	}

	result, err := h.service.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			httpx.Error(
				w,
				http.StatusUnauthorized,
				"invalid_credentials",
				"Email or password is incorrect.",
				nil,
			)
			return
		}
		httpx.Error(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"An unexpected error occurred.",
			nil,
		)
		return
	}

	httpx.JSON(w, http.StatusOK, dataResponse{Data: loginData{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   result.ExpiresIn,
		User:        result.User,
	}})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := CurrentUser(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: user})
}
