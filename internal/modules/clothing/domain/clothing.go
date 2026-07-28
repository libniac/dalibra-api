package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("clothing item not found")
	ErrConflict = errors.New("clothing item conflicts with existing data")
)

type Clothing struct {
	ID               uint64    `json:"id"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	CategoryID       uint64    `json:"categoryId"`
	Category         Category  `json:"category"`
	StatusID         uint64    `json:"statusId"`
	Status           Status    `json:"status"`
	SizeID           uint64    `json:"sizeId"`
	Size             Size      `json:"size"`
	Summary          string    `json:"summary"`
	Description      string    `json:"description"`
	Audience         string    `json:"audience"`
	Color            string    `json:"color"`
	Material         string    `json:"material"`
	CareInstructions string    `json:"careInstructions"`
	Measurements     string    `json:"measurements"`
	Brand            string    `json:"brand"`
	PriceCents       int64     `json:"priceCents"`
	Currency         string    `json:"currency"`
	Active           bool      `json:"active"`
	Images           []Image   `json:"images"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type Category struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Status struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Size struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Image struct {
	ID         uint64 `json:"id"`
	ClothingID uint64 `json:"clothingId"`
	URL        string `json:"url"`
	AltText    string `json:"altText"`
	Position   int    `json:"position"`
}

type ListFilter struct {
	Search     string
	CategoryID uint64
	StatusID   uint64
	Active     *bool
	Page       int
	Limit      int
}

type Page struct {
	Items      []Clothing
	Page       int
	Limit      int
	Total      int64
	TotalPages int
}

type Repository interface {
	Create(ctx context.Context, clothing *Clothing) error
	GetByID(ctx context.Context, id uint64) (*Clothing, error)
	GetBySlug(ctx context.Context, slug string) (*Clothing, error)
	List(ctx context.Context, filter ListFilter) (Page, error)
	Update(ctx context.Context, clothing *Clothing) error
	Delete(ctx context.Context, id uint64) error
	SlugExists(ctx context.Context, slug string, excludeID uint64) (bool, error)
	ListCategories(ctx context.Context) ([]Category, error)
	GetCategory(ctx context.Context, id uint64) (*Category, error)
	ListStatuses(ctx context.Context) ([]Status, error)
	GetStatus(ctx context.Context, id uint64) (*Status, error)
	ListSizes(ctx context.Context) ([]Size, error)
	GetSize(ctx context.Context, id uint64) (*Size, error)
}
