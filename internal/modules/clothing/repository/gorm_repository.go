package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"dalibra-api/internal/modules/clothing/domain"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GORMRepository struct {
	db *gorm.DB
}

func NewGORMRepository(db *gorm.DB) *GORMRepository {
	return &GORMRepository{db: db}
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&clothingCategoryModel{},
		&clothingStatusModel{},
		&clothingSizeModel{},
	); err != nil {
		return err
	}
	if err := seedCatalogs(db); err != nil {
		return err
	}
	if err := db.AutoMigrate(&clothingModel{}, &clothingImageModel{}); err != nil {
		return err
	}
	return backfillClothes(db)
}

func (r *GORMRepository) Create(ctx context.Context, item *domain.Clothing) error {
	model := modelFromDomain(item)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return translateError(err)
	}
	created := domainFromModel(model)
	*item = created
	return nil
}

func (r *GORMRepository) GetByID(ctx context.Context, id uint64) (*domain.Clothing, error) {
	var model clothingModel
	err := r.withImages(r.db.WithContext(ctx)).
		First(&model, id).
		Error
	if err != nil {
		return nil, translateError(err)
	}
	item := domainFromModel(model)
	return &item, nil
}

func (r *GORMRepository) GetBySlug(ctx context.Context, slug string) (*domain.Clothing, error) {
	var model clothingModel
	err := r.withImages(r.db.WithContext(ctx)).
		Where("slug = ?", slug).
		First(&model).
		Error
	if err != nil {
		return nil, translateError(err)
	}
	item := domainFromModel(model)
	return &item, nil
}

func (r *GORMRepository) List(ctx context.Context, filter domain.ListFilter) (domain.Page, error) {
	query := r.db.WithContext(ctx).Model(&clothingModel{})
	if filter.Search != "" {
		search := "%" + strings.TrimSpace(filter.Search) + "%"
		query = query.Where("name LIKE ? OR summary LIKE ? OR description LIKE ?", search, search, search)
	}
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.StatusID > 0 {
		query = query.Where("status_id = ?", filter.StatusID)
	}
	if filter.Active != nil {
		query = query.Where("active = ?", *filter.Active)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return domain.Page{}, fmt.Errorf("count clothes: %w", err)
	}

	var models []clothingModel
	offset := (filter.Page - 1) * filter.Limit
	err := r.withImages(query).
		Order("created_at DESC").
		Offset(offset).
		Limit(filter.Limit).
		Find(&models).
		Error
	if err != nil {
		return domain.Page{}, fmt.Errorf("list clothes: %w", err)
	}

	items := make([]domain.Clothing, 0, len(models))
	for _, model := range models {
		items = append(items, domainFromModel(model))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.Limit)))
	}
	return domain.Page{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *GORMRepository) Update(ctx context.Context, item *domain.Clothing) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing clothingModel
		if err := tx.First(&existing, item.ID).Error; err != nil {
			return translateError(err)
		}

		result := tx.Model(&clothingModel{}).
			Where("id = ?", item.ID).
			Updates(map[string]any{
				"name":              item.Name,
				"slug":              item.Slug,
				"category":          item.Category.Name,
				"category_id":       item.CategoryID,
				"status_id":         item.StatusID,
				"size":              item.Size.Name,
				"size_id":           item.SizeID,
				"summary":           item.Summary,
				"description":       item.Description,
				"audience":          item.Audience,
				"color":             item.Color,
				"material":          item.Material,
				"care_instructions": item.CareInstructions,
				"measurements":      item.Measurements,
				"brand":             item.Brand,
				"price_cents":       item.PriceCents,
				"currency":          item.Currency,
				"stock":             1,
				"active":            item.Active,
			})
		if result.Error != nil {
			return translateError(result.Error)
		}

		if err := tx.Where("clothing_id = ?", item.ID).Delete(&clothingImageModel{}).Error; err != nil {
			return fmt.Errorf("replace clothing images: %w", err)
		}
		if len(item.Images) > 0 {
			images := make([]clothingImageModel, 0, len(item.Images))
			for _, image := range item.Images {
				images = append(images, clothingImageModel{
					ClothingID: item.ID,
					URL:        image.URL,
					AltText:    image.AltText,
					Position:   image.Position,
				})
			}
			if err := tx.Create(&images).Error; err != nil {
				return fmt.Errorf("create clothing images: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	updated, err := r.GetByID(ctx, item.ID)
	if err != nil {
		return err
	}
	*item = *updated
	return nil
}

func (r *GORMRepository) Delete(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Delete(&clothingModel{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete clothing: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *GORMRepository) SlugExists(ctx context.Context, slug string, excludeID uint64) (bool, error) {
	query := r.db.WithContext(ctx).Model(&clothingModel{}).Where("slug = ?", slug)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, fmt.Errorf("check slug: %w", err)
	}
	return count > 0, nil
}

func (r *GORMRepository) ListCategories(ctx context.Context) ([]domain.Category, error) {
	var models []clothingCategoryModel
	if err := r.db.WithContext(ctx).Order("position ASC, name ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list clothing categories: %w", err)
	}
	categories := make([]domain.Category, 0, len(models))
	for _, model := range models {
		categories = append(categories, domain.Category{
			ID: model.ID, Name: model.Name, Slug: model.Slug,
		})
	}
	return categories, nil
}

func (r *GORMRepository) GetCategory(ctx context.Context, id uint64) (*domain.Category, error) {
	var model clothingCategoryModel
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, translateError(err)
	}
	return &domain.Category{ID: model.ID, Name: model.Name, Slug: model.Slug}, nil
}

func (r *GORMRepository) ListStatuses(ctx context.Context) ([]domain.Status, error) {
	var models []clothingStatusModel
	if err := r.db.WithContext(ctx).Order("position ASC, id ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list clothing statuses: %w", err)
	}
	statuses := make([]domain.Status, 0, len(models))
	for _, model := range models {
		statuses = append(statuses, domain.Status{
			ID: model.ID, Name: model.Name, Slug: model.Slug,
		})
	}
	return statuses, nil
}

func (r *GORMRepository) GetStatus(ctx context.Context, id uint64) (*domain.Status, error) {
	var model clothingStatusModel
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, translateError(err)
	}
	return &domain.Status{ID: model.ID, Name: model.Name, Slug: model.Slug}, nil
}

func (r *GORMRepository) ListSizes(ctx context.Context) ([]domain.Size, error) {
	var models []clothingSizeModel
	if err := r.db.WithContext(ctx).Order("position ASC, id ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list clothing sizes: %w", err)
	}
	sizes := make([]domain.Size, 0, len(models))
	for _, model := range models {
		sizes = append(sizes, domain.Size{
			ID: model.ID, Name: model.Name, Slug: model.Slug,
		})
	}
	return sizes, nil
}

func (r *GORMRepository) GetSize(ctx context.Context, id uint64) (*domain.Size, error) {
	var model clothingSizeModel
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, translateError(err)
	}
	return &domain.Size{ID: model.ID, Name: model.Name, Slug: model.Slug}, nil
}

func (r *GORMRepository) withImages(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Category").
		Preload("Status").
		Preload("Size").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC, id ASC")
		})
}

func seedCatalogs(db *gorm.DB) error {
	categories := []clothingCategoryModel{
		{ID: 1, Name: "Abrigos", Slug: "abrigos", Position: 1},
		{ID: 2, Name: "Blazers", Slug: "blazers", Position: 2},
		{ID: 3, Name: "Blusas", Slug: "blusas", Position: 3},
		{ID: 4, Name: "Bodys", Slug: "bodys", Position: 4},
		{ID: 5, Name: "Camisas", Slug: "camisas", Position: 5},
		{ID: 6, Name: "Camisetas y playeras", Slug: "camisetas-playeras", Position: 6},
		{ID: 7, Name: "Chalecos", Slug: "chalecos", Position: 7},
		{ID: 8, Name: "Conjuntos", Slug: "conjuntos", Position: 8},
		{ID: 9, Name: "Faldas", Slug: "faldas", Position: 9},
		{ID: 10, Name: "Jeans", Slug: "jeans", Position: 10},
		{ID: 11, Name: "Jumpsuits y overoles", Slug: "jumpsuits-overoles", Position: 11},
		{ID: 12, Name: "Leggings", Slug: "leggings", Position: 12},
		{ID: 13, Name: "Pantalones", Slug: "pantalones", Position: 13},
		{ID: 14, Name: "Ropa deportiva", Slug: "ropa-deportiva", Position: 14},
		{ID: 15, Name: "Shorts", Slug: "shorts", Position: 15},
		{ID: 16, Name: "Suéteres y tejidos", Slug: "sueteres-tejidos", Position: 16},
		{ID: 17, Name: "Sudaderas", Slug: "sudaderas", Position: 17},
		{ID: 18, Name: "Tops", Slug: "tops", Position: 18},
		{ID: 19, Name: "Trajes", Slug: "trajes", Position: 19},
		{ID: 20, Name: "Vestidos", Slug: "vestidos", Position: 20},
		{ID: 21, Name: "Calzado", Slug: "calzado", Position: 21},
		{ID: 22, Name: "Bolsos", Slug: "bolsos", Position: 22},
		{ID: 23, Name: "Accesorios", Slug: "accesorios", Position: 23},
		{ID: 24, Name: "Ropa interior", Slug: "ropa-interior", Position: 24},
		{ID: 25, Name: "Otros", Slug: "otros", Position: 25},
	}
	statuses := []clothingStatusModel{
		{ID: 1, Name: "Disponible", Slug: "disponible", Position: 1},
		{ID: 2, Name: "Apartado", Slug: "apartado", Position: 2},
		{ID: 3, Name: "Vendido", Slug: "vendido", Position: 3},
	}
	sizes := []clothingSizeModel{
		{ID: 1, Name: "XXCH (XXS)", Slug: "xxch-xxs", Position: 1},
		{ID: 2, Name: "XCH (XS)", Slug: "xch-xs", Position: 2},
		{ID: 3, Name: "CH (S)", Slug: "ch-s", Position: 3},
		{ID: 4, Name: "M", Slug: "m", Position: 4},
		{ID: 5, Name: "G (L)", Slug: "g-l", Position: 5},
		{ID: 6, Name: "XG (XL)", Slug: "xg-xl", Position: 6},
		{ID: 7, Name: "XXG (XXL)", Slug: "xxg-xxl", Position: 7},
		{ID: 8, Name: "3XG (3XL)", Slug: "3xg-3xl", Position: 8},
		{ID: 9, Name: "Unitalla", Slug: "unitalla", Position: 9},
		{ID: 10, Name: "Otra", Slug: "otra", Position: 10},
	}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "slug", "position"}),
	}).Create(&categories).Error; err != nil {
		return fmt.Errorf("seed clothing categories: %w", err)
	}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "slug", "position"}),
	}).Create(&statuses).Error; err != nil {
		return fmt.Errorf("seed clothing statuses: %w", err)
	}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "slug", "position"}),
	}).Create(&sizes).Error; err != nil {
		return fmt.Errorf("seed clothing sizes: %w", err)
	}
	return nil
}

func backfillClothes(db *gorm.DB) error {
	updates := map[string]any{
		"stock": 1,
	}
	if err := db.Model(&clothingModel{}).Where("stock <> 1").Updates(updates).Error; err != nil {
		return fmt.Errorf("normalize single-item stock: %w", err)
	}
	defaults := map[string]any{
		"audience":          "Unisex",
		"size":              "Única",
		"color":             "No especificado",
		"material":          "No especificado",
		"care_instructions": "Consultar cuidados de la prenda.",
	}
	for column, value := range defaults {
		if err := db.Model(&clothingModel{}).Where(column+" = '' OR "+column+" IS NULL").Update(column, value).Error; err != nil {
			return fmt.Errorf("backfill clothing %s: %w", column, err)
		}
	}
	aliases := map[uint64][]string{
		5:  {"camisa", "camisas"},
		6:  {"basicos", "básicos", "playera", "playeras", "camiseta", "camisetas"},
		8:  {"conjunto", "conjuntos"},
		14: {"activewear", "ropa deportiva"},
		16: {"tejidos", "sueter", "suéter", "suéteres"},
		20: {"vestido", "vestidos"},
	}
	for categoryID, values := range aliases {
		if err := db.Model(&clothingModel{}).
			Where("LOWER(category) IN ?", values).
			Update("category_id", categoryID).Error; err != nil {
			return fmt.Errorf("backfill clothing category: %w", err)
		}
	}
	sizeAliases := map[uint64][]string{
		1: {"xxch", "xxs"},
		2: {"xch", "xs"},
		3: {"ch", "s"},
		4: {"m", "mediana"},
		5: {"g", "l", "grande"},
		6: {"xg", "xl"},
		7: {"xxg", "xxl"},
		8: {"3xg", "3xl"},
		9: {"única", "unica", "unitalla"},
	}
	for sizeID, values := range sizeAliases {
		if err := db.Model(&clothingModel{}).
			Where("LOWER(size) IN ?", values).
			Update("size_id", sizeID).Error; err != nil {
			return fmt.Errorf("backfill clothing size: %w", err)
		}
	}
	return nil
}

func translateError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	var mysqlErr *driver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return domain.ErrConflict
	}
	return err
}
