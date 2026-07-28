package authhttp

import (
	"context"
	"net/http"
	"strings"

	"dalibra-api/internal/modules/auth/domain"
	"dalibra-api/internal/modules/auth/service"
	"dalibra-api/internal/shared/httpx"
)

type contextKey string

const authenticatedUserKey contextKey = "authenticated-user"

type Middleware struct {
	service *service.Service
}

func NewMiddleware(service *service.Service) *Middleware {
	return &Middleware{service: service}
}

func (m *Middleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			writeUnauthorized(w)
			return
		}

		user, err := m.service.Authenticate(r.Context(), token)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		if user.Role != domain.RoleAdmin {
			httpx.Error(
				w,
				http.StatusForbidden,
				"forbidden",
				"You do not have permission to perform this action.",
				nil,
			)
			return
		}

		ctx := context.WithValue(r.Context(), authenticatedUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func CurrentUser(ctx context.Context) (*domain.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(*domain.User)
	return user, ok
}

func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	if strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return parts[1], true
}

func writeUnauthorized(w http.ResponseWriter) {
	httpx.Error(
		w,
		http.StatusUnauthorized,
		"unauthorized",
		"A valid access token is required.",
		nil,
	)
}
