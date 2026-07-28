package service

import (
	"context"
	"testing"

	"dalibra-api/internal/modules/clothing/domain"
)

type fakeRepository struct {
	created    *domain.Clothing
	current    *domain.Clothing
	updated    *domain.Clothing
	listPage   domain.Page
	listFilter domain.ListFilter
	slugExists bool
}

func (f *fakeRepository) Create(_ context.Context, item *domain.Clothing) error {
	item.ID = 1
	f.created = item
	return nil
}

func (f *fakeRepository) GetByID(_ context.Context, _ uint64) (*domain.Clothing, error) {
	if f.current != nil {
		item := *f.current
		item.Images = append([]domain.Image(nil), f.current.Images...)
		return &item, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeRepository) GetBySlug(_ context.Context, _ string) (*domain.Clothing, error) {
	return nil, domain.ErrNotFound
}

func (f *fakeRepository) List(_ context.Context, filter domain.ListFilter) (domain.Page, error) {
	f.listFilter = filter
	if f.listPage.Items != nil {
		f.listPage.Page = filter.Page
		f.listPage.Limit = filter.Limit
		return f.listPage, nil
	}
	return domain.Page{Items: []domain.Clothing{}, Page: filter.Page, Limit: filter.Limit}, nil
}

func (f *fakeRepository) Update(_ context.Context, item *domain.Clothing) error {
	copy := *item
	copy.Images = append([]domain.Image(nil), item.Images...)
	f.updated = &copy
	return nil
}

func (f *fakeRepository) Delete(_ context.Context, _ uint64) error {
	return nil
}

func (f *fakeRepository) SlugExists(_ context.Context, _ string, _ uint64) (bool, error) {
	return f.slugExists, nil
}

func (f *fakeRepository) ListCategories(_ context.Context) ([]domain.Category, error) {
	return []domain.Category{{ID: 20, Name: "Vestidos", Slug: "vestidos"}}, nil
}

func (f *fakeRepository) GetCategory(_ context.Context, id uint64) (*domain.Category, error) {
	if id == 0 {
		return nil, domain.ErrNotFound
	}
	return &domain.Category{ID: id, Name: "Vestidos", Slug: "vestidos"}, nil
}

func (f *fakeRepository) ListStatuses(_ context.Context) ([]domain.Status, error) {
	return []domain.Status{{ID: 1, Name: "Disponible", Slug: "disponible"}}, nil
}

func (f *fakeRepository) GetStatus(_ context.Context, id uint64) (*domain.Status, error) {
	if id == 0 {
		return nil, domain.ErrNotFound
	}
	return &domain.Status{ID: id, Name: "Disponible", Slug: "disponible"}, nil
}

func (f *fakeRepository) ListSizes(_ context.Context) ([]domain.Size, error) {
	return []domain.Size{{ID: 4, Name: "M", Slug: "m"}}, nil
}

func (f *fakeRepository) GetSize(_ context.Context, id uint64) (*domain.Size, error) {
	if id == 0 {
		return nil, domain.ErrNotFound
	}
	return &domain.Size{ID: id, Name: "M", Slug: "m"}, nil
}

func TestCreateGeneratesSlugAndDefaults(t *testing.T) {
	repository := &fakeRepository{}
	clothingService := New(repository)

	item, err := clothingService.Create(context.Background(), validInput())
	if err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}
	if item.Slug != "vestido-terracota" {
		t.Fatalf("Slug = %q, want %q", item.Slug, "vestido-terracota")
	}
	if item.Currency != "MXN" {
		t.Fatalf("Currency = %q, want MXN", item.Currency)
	}
	if !item.Active {
		t.Fatal("Active = false, want true by default")
	}
	if repository.created == nil || repository.created.ID != 1 {
		t.Fatal("repository did not receive and persist the item")
	}
}

func TestCreateReturnsValidationErrors(t *testing.T) {
	clothingService := New(&fakeRepository{})

	_, err := clothingService.Create(context.Background(), UpsertInput{})
	validationError, ok := IsValidationError(err)
	if !ok {
		t.Fatalf("Create() error = %v, want ValidationError", err)
	}
	for _, field := range []string{
		"name", "categoryId", "statusId", "summary", "description",
		"audience", "sizeId", "color", "material", "careInstructions", "images",
	} {
		if _, exists := validationError.Fields[field]; !exists {
			t.Errorf("validation error does not include %q", field)
		}
	}
}

func TestListNormalizesPagination(t *testing.T) {
	repository := &fakeRepository{}
	clothingService := New(repository)

	_, err := clothingService.List(context.Background(), domain.ListFilter{
		Page:  -2,
		Limit: 1000,
	})
	if err != nil {
		t.Fatalf("List() returned error: %v", err)
	}
	if repository.listFilter.Page != 1 {
		t.Errorf("Page = %d, want 1", repository.listFilter.Page)
	}
	if repository.listFilter.Limit != 100 {
		t.Errorf("Limit = %d, want 100", repository.listFilter.Limit)
	}
}

func TestListCatalogOnlyRequestsActiveClothes(t *testing.T) {
	repository := &fakeRepository{
		listPage: domain.Page{Items: []domain.Clothing{{ID: 7, Active: true}}},
	}
	clothingService := New(repository)

	page, err := clothingService.ListCatalog(context.Background(), domain.ListFilter{
		Page:  1,
		Limit: 24,
	})
	if err != nil {
		t.Fatalf("ListCatalog() returned error: %v", err)
	}
	if repository.listFilter.Active == nil || !*repository.listFilter.Active {
		t.Fatal("ListCatalog() did not force the active filter")
	}
	if len(page.Items) != 1 || page.Items[0].ID != 7 {
		t.Fatalf("ListCatalog() items = %#v, want active catalog item", page.Items)
	}
}

func TestPatchUpdatesOnlyProvidedFields(t *testing.T) {
	repository := &fakeRepository{
		current: &domain.Clothing{
			ID:               7,
			Name:             "Vestido terracota",
			Slug:             "vestido-terracota",
			CategoryID:       20,
			Category:         domain.Category{ID: 20, Name: "Vestidos", Slug: "vestidos"},
			StatusID:         1,
			Status:           domain.Status{ID: 1, Name: "Disponible", Slug: "disponible"},
			SizeID:           4,
			Size:             domain.Size{ID: 4, Name: "M", Slug: "m"},
			Summary:          "Volumen suave.",
			Description:      "Vestido midi con escote cuadrado.",
			Audience:         "Mujer",
			Color:            "Terracota",
			Material:         "Algodón",
			CareInstructions: "Lavar a mano.",
			PriceCents:       54900,
			Currency:         "MXN",
			Active:           true,
			Images: []domain.Image{
				{ID: 2, ClothingID: 7, URL: "/uploads/clothes/vestido.jpg", AltText: "Vestido", Position: 0},
			},
		},
	}
	clothingService := New(repository)
	newPrice := int64(59900)

	item, err := clothingService.Patch(context.Background(), 7, PatchInput{
		PriceCents: &newPrice,
	})
	if err != nil {
		t.Fatalf("Patch() returned error: %v", err)
	}
	if item.PriceCents != newPrice {
		t.Fatalf("PriceCents = %d, want %d", item.PriceCents, newPrice)
	}
	if item.Name != repository.current.Name || item.Description != repository.current.Description {
		t.Fatal("Patch() changed fields that were not provided")
	}
	if len(item.Images) != 1 || item.Images[0].URL != repository.current.Images[0].URL {
		t.Fatal("Patch() did not preserve existing images")
	}
	if repository.updated == nil {
		t.Fatal("repository did not receive the patched item")
	}
}

func TestPatchCanDeactivateClothing(t *testing.T) {
	repository := &fakeRepository{
		current: &domain.Clothing{
			ID:               8,
			Name:             "Blusa marfil",
			Slug:             "blusa-marfil",
			CategoryID:       3,
			Category:         domain.Category{ID: 3, Name: "Blusas", Slug: "blusas"},
			StatusID:         1,
			Status:           domain.Status{ID: 1, Name: "Disponible", Slug: "disponible"},
			SizeID:           4,
			Size:             domain.Size{ID: 4, Name: "M", Slug: "m"},
			Summary:          "Diseño ligero.",
			Description:      "Blusa de corte relajado.",
			Audience:         "Mujer",
			Color:            "Marfil",
			Material:         "Algodón",
			CareInstructions: "Lavar a mano.",
			PriceCents:       39900,
			Currency:         "MXN",
			Active:           true,
			Images:           []domain.Image{{URL: "/uploads/clothes/blusa.jpg"}},
		},
	}
	clothingService := New(repository)
	inactive := false

	item, err := clothingService.Patch(context.Background(), 8, PatchInput{Active: &inactive})
	if err != nil {
		t.Fatalf("Patch() returned error: %v", err)
	}
	if item.Active {
		t.Fatal("Active = true, want false")
	}
}

func validInput() UpsertInput {
	return UpsertInput{
		Name:             "Vestido terracota",
		CategoryID:       20,
		StatusID:         1,
		SizeID:           4,
		Summary:          "Volumen suave.",
		Description:      "Vestido midi con escote cuadrado.",
		Audience:         "Mujer",
		Color:            "Terracota",
		Material:         "Algodón",
		CareInstructions: "Lavar a mano.",
		PriceCents:       54900,
		Images: []ImageInput{
			{
				URL:     "/img/clothes/vestido.jpg",
				AltText: "Vestido terracota",
			},
		},
	}
}
