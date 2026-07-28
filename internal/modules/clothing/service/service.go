package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"dalibra-api/internal/modules/clothing/domain"
)

var nonSlugCharacter = regexp.MustCompile(`[^a-z0-9]+`)

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

type ImageInput struct {
	URL      string
	AltText  string
	Position int
}

type UpsertInput struct {
	Name             string
	Slug             string
	CategoryID       uint64
	StatusID         uint64
	SizeID           uint64
	Summary          string
	Description      string
	Audience         string
	Color            string
	Material         string
	CareInstructions string
	Measurements     string
	Brand            string
	PriceCents       int64
	Currency         string
	Active           *bool
	Images           []ImageInput
}

type PatchInput struct {
	Name             *string
	Slug             *string
	CategoryID       *uint64
	StatusID         *uint64
	SizeID           *uint64
	Summary          *string
	Description      *string
	Audience         *string
	Color            *string
	Material         *string
	CareInstructions *string
	Measurements     *string
	Brand            *string
	PriceCents       *int64
	Currency         *string
	Active           *bool
	Images           *[]ImageInput
}

type Service struct {
	repository domain.Repository
}

func New(repository domain.Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, input UpsertInput) (*domain.Clothing, error) {
	item, err := s.itemFromInput(input, 0)
	if err != nil {
		return nil, err
	}
	if err := s.hydrateCatalogValues(ctx, item); err != nil {
		return nil, err
	}
	exists, err := s.repository.SlugExists(ctx, item.Slug, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: slug already exists", domain.ErrConflict)
	}
	if err := s.repository.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) GetByID(ctx context.Context, id uint64) (*domain.Clothing, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *Service) GetBySlug(ctx context.Context, slug string) (*domain.Clothing, error) {
	return s.repository.GetBySlug(ctx, strings.TrimSpace(slug))
}

func (s *Service) List(ctx context.Context, filter domain.ListFilter) (domain.Page, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 12
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	filter.Search = strings.TrimSpace(filter.Search)
	return s.repository.List(ctx, filter)
}

func (s *Service) ListCatalog(ctx context.Context, filter domain.ListFilter) (domain.Page, error) {
	active := true
	filter.Active = &active
	return s.List(ctx, filter)
}

func (s *Service) ListCategories(ctx context.Context) ([]domain.Category, error) {
	return s.repository.ListCategories(ctx)
}

func (s *Service) ListStatuses(ctx context.Context) ([]domain.Status, error) {
	return s.repository.ListStatuses(ctx)
}

func (s *Service) ListSizes(ctx context.Context) ([]domain.Size, error) {
	return s.repository.ListSizes(ctx)
}

func (s *Service) Update(ctx context.Context, id uint64, input UpsertInput) (*domain.Clothing, error) {
	if _, err := s.repository.GetByID(ctx, id); err != nil {
		return nil, err
	}
	item, err := s.itemFromInput(input, id)
	if err != nil {
		return nil, err
	}
	if err := s.hydrateCatalogValues(ctx, item); err != nil {
		return nil, err
	}
	exists, err := s.repository.SlugExists(ctx, item.Slug, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: slug already exists", domain.ErrConflict)
	}
	if err := s.repository.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) Patch(ctx context.Context, id uint64, input PatchInput) (*domain.Clothing, error) {
	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	active := current.Active
	merged := UpsertInput{
		Name:             current.Name,
		Slug:             current.Slug,
		CategoryID:       current.CategoryID,
		StatusID:         current.StatusID,
		SizeID:           current.SizeID,
		Summary:          current.Summary,
		Description:      current.Description,
		Audience:         current.Audience,
		Color:            current.Color,
		Material:         current.Material,
		CareInstructions: current.CareInstructions,
		Measurements:     current.Measurements,
		Brand:            current.Brand,
		PriceCents:       current.PriceCents,
		Currency:         current.Currency,
		Active:           &active,
		Images:           imageInputsFromDomain(current.Images),
	}

	if input.Name != nil {
		merged.Name = *input.Name
	}
	if input.Slug != nil {
		merged.Slug = *input.Slug
	}
	if input.CategoryID != nil {
		merged.CategoryID = *input.CategoryID
	}
	if input.StatusID != nil {
		merged.StatusID = *input.StatusID
	}
	if input.SizeID != nil {
		merged.SizeID = *input.SizeID
	}
	if input.Summary != nil {
		merged.Summary = *input.Summary
	}
	if input.Description != nil {
		merged.Description = *input.Description
	}
	if input.Audience != nil {
		merged.Audience = *input.Audience
	}
	if input.Color != nil {
		merged.Color = *input.Color
	}
	if input.Material != nil {
		merged.Material = *input.Material
	}
	if input.CareInstructions != nil {
		merged.CareInstructions = *input.CareInstructions
	}
	if input.Measurements != nil {
		merged.Measurements = *input.Measurements
	}
	if input.Brand != nil {
		merged.Brand = *input.Brand
	}
	if input.PriceCents != nil {
		merged.PriceCents = *input.PriceCents
	}
	if input.Currency != nil {
		merged.Currency = *input.Currency
	}
	if input.Active != nil {
		merged.Active = input.Active
	}
	if input.Images != nil {
		merged.Images = *input.Images
	}

	return s.Update(ctx, id, merged)
}

func (s *Service) Delete(ctx context.Context, id uint64) error {
	return s.repository.Delete(ctx, id)
}

func (s *Service) itemFromInput(input UpsertInput, id uint64) (*domain.Clothing, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	input.Summary = strings.TrimSpace(input.Summary)
	input.Description = strings.TrimSpace(input.Description)
	input.Audience = strings.TrimSpace(input.Audience)
	input.Color = strings.TrimSpace(input.Color)
	input.Material = strings.TrimSpace(input.Material)
	input.CareInstructions = strings.TrimSpace(input.CareInstructions)
	input.Measurements = strings.TrimSpace(input.Measurements)
	input.Brand = strings.TrimSpace(input.Brand)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))

	if input.Slug == "" {
		input.Slug = slugify(input.Name)
	}
	if input.Currency == "" {
		input.Currency = "MXN"
	}

	fields := make(map[string]string)
	if input.Name == "" {
		fields["name"] = "is required"
	} else if len(input.Name) > 160 {
		fields["name"] = "must be at most 160 characters"
	}
	if input.Slug == "" {
		fields["slug"] = "could not be generated"
	} else if len(input.Slug) > 180 {
		fields["slug"] = "must be at most 180 characters"
	}
	if input.CategoryID == 0 {
		fields["categoryId"] = "is required"
	}
	if input.StatusID == 0 {
		fields["statusId"] = "is required"
	}
	if input.SizeID == 0 {
		fields["sizeId"] = "is required"
	}
	if input.Summary == "" {
		fields["summary"] = "is required"
	} else if len(input.Summary) > 280 {
		fields["summary"] = "must be at most 280 characters"
	}
	if input.Description == "" {
		fields["description"] = "is required"
	}
	switch input.Audience {
	case "Mujer", "Hombre", "Unisex":
	default:
		fields["audience"] = "must be Mujer, Hombre or Unisex"
	}
	if input.Color == "" {
		fields["color"] = "is required"
	} else if len(input.Color) > 100 {
		fields["color"] = "must be at most 100 characters"
	}
	if input.Material == "" {
		fields["material"] = "is required"
	} else if len(input.Material) > 255 {
		fields["material"] = "must be at most 255 characters"
	}
	if input.CareInstructions == "" {
		fields["careInstructions"] = "is required"
	}
	if len(input.Brand) > 120 {
		fields["brand"] = "must be at most 120 characters"
	}
	if input.PriceCents < 0 {
		fields["priceCents"] = "must be zero or greater"
	}
	if len(input.Currency) != 3 {
		fields["currency"] = "must be a three-letter code"
	}
	if len(input.Images) == 0 {
		fields["images"] = "at least one image is required"
	} else if len(input.Images) > 8 {
		fields["images"] = "at most eight images are allowed"
	}

	images := make([]domain.Image, 0, len(input.Images))
	for index, image := range input.Images {
		image.URL = strings.TrimSpace(image.URL)
		image.AltText = strings.TrimSpace(image.AltText)
		if !validImageURL(image.URL) {
			fields[fmt.Sprintf("images.%d.url", index)] = "must be an absolute URL or root-relative path"
		}
		position := image.Position
		if position < 0 {
			position = index
		}
		images = append(images, domain.Image{
			URL:      image.URL,
			AltText:  image.AltText,
			Position: position,
		})
	}

	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	active := true
	if input.Active != nil {
		active = *input.Active
	}
	return &domain.Clothing{
		ID:               id,
		Name:             input.Name,
		Slug:             input.Slug,
		CategoryID:       input.CategoryID,
		StatusID:         input.StatusID,
		SizeID:           input.SizeID,
		Summary:          input.Summary,
		Description:      input.Description,
		Audience:         input.Audience,
		Color:            input.Color,
		Material:         input.Material,
		CareInstructions: input.CareInstructions,
		Measurements:     input.Measurements,
		Brand:            input.Brand,
		PriceCents:       input.PriceCents,
		Currency:         input.Currency,
		Active:           active,
		Images:           images,
	}, nil
}

func (s *Service) hydrateCatalogValues(ctx context.Context, item *domain.Clothing) error {
	category, err := s.repository.GetCategory(ctx, item.CategoryID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return &ValidationError{Fields: map[string]string{"categoryId": "does not exist"}}
		}
		return err
	}
	status, err := s.repository.GetStatus(ctx, item.StatusID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return &ValidationError{Fields: map[string]string{"statusId": "does not exist"}}
		}
		return err
	}
	size, err := s.repository.GetSize(ctx, item.SizeID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return &ValidationError{Fields: map[string]string{"sizeId": "does not exist"}}
		}
		return err
	}
	item.Category = *category
	item.Status = *status
	item.Size = *size
	return nil
}

func slugify(value string) string {
	var builder strings.Builder
	for _, character := range strings.ToLower(strings.TrimSpace(value)) {
		switch character {
		case 'á', 'à', 'ä', 'â':
			character = 'a'
		case 'é', 'è', 'ë', 'ê':
			character = 'e'
		case 'í', 'ì', 'ï', 'î':
			character = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			character = 'o'
		case 'ú', 'ù', 'ü', 'û':
			character = 'u'
		case 'ñ':
			character = 'n'
		}
		if unicode.IsLetter(character) || unicode.IsDigit(character) || unicode.IsSpace(character) || character == '-' {
			builder.WriteRune(character)
		}
	}
	return strings.Trim(nonSlugCharacter.ReplaceAllString(builder.String(), "-"), "-")
}

func validImageURL(value string) bool {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return true
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func imageInputsFromDomain(images []domain.Image) []ImageInput {
	inputs := make([]ImageInput, 0, len(images))
	for _, image := range images {
		inputs = append(inputs, ImageInput{
			URL:      image.URL,
			AltText:  image.AltText,
			Position: image.Position,
		})
	}
	return inputs
}

func IsValidationError(err error) (*ValidationError, bool) {
	var validationError *ValidationError
	if errors.As(err, &validationError) {
		return validationError, true
	}
	return nil, false
}
