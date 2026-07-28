package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"dalibra-api/internal/modules/auth/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userRepositoryFake struct {
	usersByID    map[string]domain.User
	usersByEmail map[string]domain.User
}

func newUserRepositoryFake() *userRepositoryFake {
	return &userRepositoryFake{
		usersByID:    make(map[string]domain.User),
		usersByEmail: make(map[string]domain.User),
	}
}

func (r *userRepositoryFake) Create(
	_ context.Context,
	user *domain.User,
) error {
	if _, exists := r.usersByEmail[user.Email]; exists {
		return domain.ErrEmailAlreadyExists
	}
	r.usersByID[user.ID] = *user
	r.usersByEmail[user.Email] = *user
	return nil
}

func (r *userRepositoryFake) GetByID(
	_ context.Context,
	id string,
) (*domain.User, error) {
	user, exists := r.usersByID[id]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	return &user, nil
}

func (r *userRepositoryFake) GetByEmail(
	_ context.Context,
	email string,
) (*domain.User, error) {
	user, exists := r.usersByEmail[email]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	return &user, nil
}

func newTestService(repository domain.Repository) *Service {
	return New(repository, Config{
		Secret:   "test-secret-with-at-least-thirty-two-characters",
		Issuer:   "dalibra-api-test",
		Audience: "dalibra-partner-test",
		TokenTTL: time.Hour,
	})
}

func TestBootstrapAdminAndLogin(t *testing.T) {
	repository := newUserRepositoryFake()
	authService := newTestService(repository)

	err := authService.BootstrapAdmin(context.Background(), BootstrapInput{
		Name:     "Admin Dalibra",
		Email:    "ADMIN@DALIBRA.LOCAL",
		Password: "SecurePass2026!",
	})
	if err != nil {
		t.Fatalf("BootstrapAdmin() error = %v", err)
	}

	user := repository.usersByEmail["admin@dalibra.local"]
	if _, err := uuid.Parse(user.ID); err != nil {
		t.Fatalf("user ID = %q, want UUID: %v", user.ID, err)
	}
	if len(user.ID) != 36 {
		t.Fatalf("user ID length = %d, want 36", len(user.ID))
	}
	if user.PasswordHash == "SecurePass2026!" {
		t.Fatal("password was stored without hashing")
	}
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte("SecurePass2026!"),
	); err != nil {
		t.Fatalf("stored password hash does not match: %v", err)
	}

	result, err := authService.Login(
		context.Background(),
		"admin@dalibra.local",
		"SecurePass2026!",
	)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.AccessToken == "" {
		t.Fatal("Login() returned an empty access token")
	}

	authenticatedUser, err := authService.Authenticate(
		context.Background(),
		result.AccessToken,
	)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if authenticatedUser.ID != user.ID {
		t.Fatalf("authenticated user ID = %q, want %q", authenticatedUser.ID, user.ID)
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	repository := newUserRepositoryFake()
	authService := newTestService(repository)
	if err := authService.BootstrapAdmin(context.Background(), BootstrapInput{
		Name:     "Admin Dalibra",
		Email:    "admin@dalibra.local",
		Password: "SecurePass2026!",
	}); err != nil {
		t.Fatalf("BootstrapAdmin() error = %v", err)
	}

	_, err := authService.Login(
		context.Background(),
		"admin@dalibra.local",
		"incorrect-password",
	)
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestAuthenticateRejectsInvalidToken(t *testing.T) {
	authService := newTestService(newUserRepositoryFake())

	_, err := authService.Authenticate(context.Background(), "not-a-token")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}
