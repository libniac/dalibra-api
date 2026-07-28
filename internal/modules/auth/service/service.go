package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"dalibra-api/internal/modules/auth/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	Secret   string
	Issuer   string
	Audience string
	TokenTTL time.Duration
}

type BootstrapInput struct {
	Name     string
	Email    string
	Password string
}

type LoginResult struct {
	AccessToken string
	ExpiresIn   int64
	User        domain.User
}

type Claims struct {
	Role domain.Role `json:"role"`
	jwt.RegisteredClaims
}

type Service struct {
	repository domain.Repository
	config     Config
	dummyHash  []byte
}

func New(repository domain.Repository, config Config) *Service {
	dummyHash, _ := bcrypt.GenerateFromPassword(
		[]byte("dalibra-invalid-password"),
		bcrypt.DefaultCost,
	)
	return &Service{
		repository: repository,
		config:     config,
		dummyHash:  dummyHash,
	}
}

func (s *Service) BootstrapAdmin(
	ctx context.Context,
	input BootstrapInput,
) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = normalizeEmail(input.Email)

	if input.Email == "" && input.Password == "" {
		return nil
	}
	if err := validateNewUser(input.Name, input.Email, input.Password); err != nil {
		return fmt.Errorf("invalid bootstrap administrator: %w", err)
	}

	if _, err := s.repository.GetByEmail(ctx, input.Email); err == nil {
		return nil
	} else if !errors.Is(err, domain.ErrUserNotFound) {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("hash administrator password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(passwordHash),
		Role:         domain.RoleAdmin,
		Active:       true,
	}
	if err := s.repository.Create(ctx, user); err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			return nil
		}
		return err
	}
	return nil
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (LoginResult, error) {
	email = normalizeEmail(email)
	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return LoginResult{}, domain.ErrInvalidCredentials
	}
	if !user.Active {
		return LoginResult{}, domain.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return LoginResult{}, domain.ErrInvalidCredentials
	}

	token, err := s.issueToken(*user)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{
		AccessToken: token,
		ExpiresIn:   int64(s.config.TokenTTL.Seconds()),
		User:        *user,
	}, nil
}

func (s *Service) Authenticate(
	ctx context.Context,
	tokenString string,
) (*domain.User, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, domain.ErrUnauthorized
			}
			return []byte(s.config.Secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.config.Issuer),
		jwt.WithAudience(s.config.Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid || claims.Subject == "" {
		return nil, domain.ErrUnauthorized
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, domain.ErrUnauthorized
	}

	user, err := s.repository.GetByID(ctx, claims.Subject)
	if err != nil || !user.Active || user.Role != claims.Role {
		return nil, domain.ErrUnauthorized
	}
	return user, nil
}

func (s *Service) issueToken(user domain.User) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			Subject:   user.ID,
			Audience:  jwt.ClaimStrings{s.config.Audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.config.TokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.NewString(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.config.Secret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signedToken, nil
}

func validateNewUser(name, email, password string) error {
	if name == "" || len(name) > 140 {
		return errors.New("name is required and must be at most 140 characters")
	}
	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email || len(email) > 254 {
		return errors.New("email is invalid")
	}
	if len(password) < 10 || len([]byte(password)) > 72 {
		return errors.New("password must contain between 10 and 72 bytes")
	}
	return nil
}

func normalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
