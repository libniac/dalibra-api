package repository

import (
	"time"

	"dalibra-api/internal/modules/clothing/domain"

	"gorm.io/gorm"
)

type clothingModel struct {
	ID               uint64                `gorm:"primaryKey;autoIncrement"`
	Name             string                `gorm:"size:160;not null"`
	Slug             string                `gorm:"size:180;not null;uniqueIndex"`
	LegacyCategory   string                `gorm:"column:category;size:100;not null;index"`
	CategoryID       uint64                `gorm:"not null;default:25;index"`
	Category         clothingCategoryModel `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	StatusID         uint64                `gorm:"not null;default:1;index"`
	Status           clothingStatusModel   `gorm:"foreignKey:StatusID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	LegacySize       string                `gorm:"column:size;size:40;not null;default:Única"`
	SizeID           uint64                `gorm:"not null;default:9;index"`
	Size             clothingSizeModel     `gorm:"foreignKey:SizeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Summary          string                `gorm:"size:280;not null"`
	Description      string                `gorm:"type:text;not null"`
	Audience         string                `gorm:"size:20;not null;default:Unisex"`
	Color            string                `gorm:"size:100;not null;default:No especificado"`
	Material         string                `gorm:"size:255;not null;default:No especificado"`
	CareInstructions string                `gorm:"type:text;not null"`
	Measurements     string                `gorm:"type:text;not null"`
	Brand            string                `gorm:"size:120;not null"`
	PriceCents       int64                 `gorm:"not null"`
	Currency         string                `gorm:"size:3;not null;default:MXN"`
	Stock            int                   `gorm:"not null;default:1"`
	Active           bool                  `gorm:"not null;default:true;index"`
	Images           []clothingImageModel  `gorm:"foreignKey:ClothingID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}

func (clothingModel) TableName() string {
	return "clothes"
}

type clothingImageModel struct {
	ID         uint64 `gorm:"primaryKey;autoIncrement"`
	ClothingID uint64 `gorm:"not null;index"`
	URL        string `gorm:"size:1024;not null"`
	AltText    string `gorm:"size:255;not null"`
	Position   int    `gorm:"not null;default:0"`
}

type clothingCategoryModel struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement"`
	Name     string `gorm:"size:100;not null;uniqueIndex"`
	Slug     string `gorm:"size:120;not null;uniqueIndex"`
	Position int    `gorm:"not null;default:0"`
}

func (clothingCategoryModel) TableName() string {
	return "clothes_categories"
}

type clothingStatusModel struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement"`
	Name     string `gorm:"size:40;not null;uniqueIndex"`
	Slug     string `gorm:"size:60;not null;uniqueIndex"`
	Position int    `gorm:"not null;default:0"`
}

func (clothingStatusModel) TableName() string {
	return "clothes_status"
}

type clothingSizeModel struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement"`
	Name     string `gorm:"size:40;not null;uniqueIndex"`
	Slug     string `gorm:"size:60;not null;uniqueIndex"`
	Position int    `gorm:"not null;default:0"`
}

func (clothingSizeModel) TableName() string {
	return "clothes_sizes"
}

func (clothingImageModel) TableName() string {
	return "clothing_images"
}

func modelFromDomain(item *domain.Clothing) clothingModel {
	model := clothingModel{
		ID:               item.ID,
		Name:             item.Name,
		Slug:             item.Slug,
		LegacyCategory:   item.Category.Name,
		CategoryID:       item.CategoryID,
		StatusID:         item.StatusID,
		LegacySize:       item.Size.Name,
		SizeID:           item.SizeID,
		Summary:          item.Summary,
		Description:      item.Description,
		Audience:         item.Audience,
		Color:            item.Color,
		Material:         item.Material,
		CareInstructions: item.CareInstructions,
		Measurements:     item.Measurements,
		Brand:            item.Brand,
		PriceCents:       item.PriceCents,
		Currency:         item.Currency,
		Stock:            1,
		Active:           item.Active,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
		Images:           make([]clothingImageModel, 0, len(item.Images)),
	}
	for _, image := range item.Images {
		model.Images = append(model.Images, clothingImageModel{
			ID:         image.ID,
			ClothingID: item.ID,
			URL:        image.URL,
			AltText:    image.AltText,
			Position:   image.Position,
		})
	}
	return model
}

func domainFromModel(model clothingModel) domain.Clothing {
	item := domain.Clothing{
		ID:               model.ID,
		Name:             model.Name,
		Slug:             model.Slug,
		CategoryID:       model.CategoryID,
		Category:         domain.Category{ID: model.Category.ID, Name: model.Category.Name, Slug: model.Category.Slug},
		StatusID:         model.StatusID,
		Status:           domain.Status{ID: model.Status.ID, Name: model.Status.Name, Slug: model.Status.Slug},
		SizeID:           model.SizeID,
		Size:             domain.Size{ID: model.Size.ID, Name: model.Size.Name, Slug: model.Size.Slug},
		Summary:          model.Summary,
		Description:      model.Description,
		Audience:         model.Audience,
		Color:            model.Color,
		Material:         model.Material,
		CareInstructions: model.CareInstructions,
		Measurements:     model.Measurements,
		Brand:            model.Brand,
		PriceCents:       model.PriceCents,
		Currency:         model.Currency,
		Active:           model.Active,
		CreatedAt:        model.CreatedAt,
		UpdatedAt:        model.UpdatedAt,
		Images:           make([]domain.Image, 0, len(model.Images)),
	}
	for _, image := range model.Images {
		item.Images = append(item.Images, domain.Image{
			ID:         image.ID,
			ClothingID: image.ClothingID,
			URL:        image.URL,
			AltText:    image.AltText,
			Position:   image.Position,
		})
	}
	return item
}
