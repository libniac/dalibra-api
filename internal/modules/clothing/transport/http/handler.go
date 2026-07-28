package clothinghttp

import (
	"bytes"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"dalibra-api/internal/modules/clothing/catalogpdf"
	"dalibra-api/internal/modules/clothing/domain"
	"dalibra-api/internal/modules/clothing/service"
	"dalibra-api/internal/shared/httpx"
)

type Handler struct {
	service      *service.Service
	pdfGenerator *catalogpdf.Generator
}

type upsertRequest struct {
	Name             string         `json:"name"`
	Slug             string         `json:"slug"`
	CategoryID       uint64         `json:"categoryId"`
	StatusID         uint64         `json:"statusId"`
	SizeID           uint64         `json:"sizeId"`
	Summary          string         `json:"summary"`
	Description      string         `json:"description"`
	Audience         string         `json:"audience"`
	Color            string         `json:"color"`
	Material         string         `json:"material"`
	CareInstructions string         `json:"careInstructions"`
	Measurements     string         `json:"measurements"`
	Brand            string         `json:"brand"`
	PriceCents       int64          `json:"priceCents"`
	Currency         string         `json:"currency"`
	Active           *bool          `json:"active"`
	Images           []imageRequest `json:"images"`
}

type patchRequest struct {
	Name             *string         `json:"name"`
	Slug             *string         `json:"slug"`
	CategoryID       *uint64         `json:"categoryId"`
	StatusID         *uint64         `json:"statusId"`
	SizeID           *uint64         `json:"sizeId"`
	Summary          *string         `json:"summary"`
	Description      *string         `json:"description"`
	Audience         *string         `json:"audience"`
	Color            *string         `json:"color"`
	Material         *string         `json:"material"`
	CareInstructions *string         `json:"careInstructions"`
	Measurements     *string         `json:"measurements"`
	Brand            *string         `json:"brand"`
	PriceCents       *int64          `json:"priceCents"`
	Currency         *string         `json:"currency"`
	Active           *bool           `json:"active"`
	Images           *[]imageRequest `json:"images"`
}

type imageRequest struct {
	URL      string `json:"url"`
	AltText  string `json:"altText"`
	Position int    `json:"position"`
}

type dataResponse struct {
	Data any `json:"data"`
}

type listResponse struct {
	Data []domain.Clothing `json:"data"`
	Meta listMeta          `json:"meta"`
}

type listMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

type catalogItemResponse struct {
	ID           uint64          `json:"id"`
	Name         string          `json:"name"`
	Slug         string          `json:"slug"`
	Description  string          `json:"description"`
	Category     domain.Category `json:"category"`
	Status       domain.Status   `json:"status"`
	Size         domain.Size     `json:"size"`
	Audience     string          `json:"audience"`
	PriceCents   int64           `json:"priceCents"`
	Currency     string          `json:"currency"`
	PrimaryImage *domain.Image   `json:"primaryImage"`
}

type catalogResponse struct {
	Data []catalogItemResponse `json:"data"`
	Meta listMeta              `json:"meta"`
}

func NewHandler(service *service.Service, pdfGenerator *catalogpdf.Generator) *Handler {
	return &Handler{service: service, pdfGenerator: pdfGenerator}
}

func (h *Handler) Register(
	mux *http.ServeMux,
	requireAdmin func(http.Handler) http.Handler,
) {
	mux.HandleFunc("GET /api/v1/catalog", h.catalog)
	mux.HandleFunc("GET /api/v1/catalog.pdf", h.catalogPDF)
	mux.HandleFunc("GET /api/v1/clothes", h.list)
	mux.HandleFunc("GET /api/v1/clothes/categories", h.listCategories)
	mux.HandleFunc("GET /api/v1/clothes/statuses", h.listStatuses)
	mux.HandleFunc("GET /api/v1/clothes/sizes", h.listSizes)
	mux.HandleFunc("GET /api/v1/clothes/{id}", h.getByID)
	mux.HandleFunc("GET /api/v1/clothes/slug/{slug}", h.getBySlug)
	mux.Handle(
		"POST /api/v1/clothes",
		requireAdmin(http.HandlerFunc(h.create)),
	)
	mux.Handle(
		"PUT /api/v1/clothes/{id}",
		requireAdmin(http.HandlerFunc(h.update)),
	)
	mux.Handle(
		"PATCH /api/v1/clothes/{id}",
		requireAdmin(http.HandlerFunc(h.patch)),
	)
	mux.Handle(
		"DELETE /api/v1/clothes/{id}",
		requireAdmin(http.HandlerFunc(h.delete)),
	)
}

func (h *Handler) catalogPDF(w http.ResponseWriter, r *http.Request) {
	page, err := h.service.ListCatalog(r.Context(), domain.ListFilter{
		Page:  1,
		Limit: 100,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	var document bytes.Buffer
	if err := h.pdfGenerator.Generate(&document, page.Items); err != nil {
		httpx.Error(
			w,
			http.StatusInternalServerError,
			"catalog_pdf_failed",
			"The catalog PDF could not be generated.",
			nil,
		)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="catalogo-dalibra.pdf"`)
	w.Header().Set("Content-Length", strconv.Itoa(document.Len()))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(document.Bytes())
}

func (h *Handler) catalog(w http.ResponseWriter, r *http.Request) {
	filter := domain.ListFilter{
		Search:     r.URL.Query().Get("search"),
		CategoryID: queryUint64(r, "categoryId"),
		StatusID:   queryUint64(r, "statusId"),
		Page:       queryInt(r, "page", 1),
		Limit:      queryInt(r, "limit", 24),
	}
	page, err := h.service.ListCatalog(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	items := make([]catalogItemResponse, 0, len(page.Items))
	for _, item := range page.Items {
		var primaryImage *domain.Image
		if len(item.Images) > 0 {
			image := item.Images[0]
			primaryImage = &image
		}
		items = append(items, catalogItemResponse{
			ID:           item.ID,
			Name:         item.Name,
			Slug:         item.Slug,
			Description:  item.Summary,
			Category:     item.Category,
			Status:       item.Status,
			Size:         item.Size,
			Audience:     item.Audience,
			PriceCents:   item.PriceCents,
			Currency:     item.Currency,
			PrimaryImage: primaryImage,
		})
	}

	httpx.JSON(w, http.StatusOK, catalogResponse{
		Data: items,
		Meta: listMeta{
			Page:       page.Page,
			Limit:      page.Limit,
			Total:      page.Total,
			TotalPages: page.TotalPages,
		},
	})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var request upsertRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body is not valid JSON.", nil)
		return
	}

	item, err := h.service.Create(r.Context(), request.toInput())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, dataResponse{Data: item})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	filter := domain.ListFilter{
		Search:     r.URL.Query().Get("search"),
		CategoryID: queryUint64(r, "categoryId"),
		StatusID:   queryUint64(r, "statusId"),
		Page:       queryInt(r, "page", 1),
		Limit:      queryInt(r, "limit", 12),
	}
	if activeValue := strings.TrimSpace(r.URL.Query().Get("active")); activeValue != "" {
		active, err := strconv.ParseBool(activeValue)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid_query", "The active filter must be true or false.", nil)
			return
		}
		filter.Active = &active
	}

	page, err := h.service.List(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, listResponse{
		Data: page.Items,
		Meta: listMeta{
			Page:       page.Page,
			Limit:      page.Limit,
			Total:      page.Total,
			TotalPages: page.TotalPages,
		},
	})
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.ListCategories(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: categories})
}

func (h *Handler) listStatuses(w http.ResponseWriter, r *http.Request) {
	statuses, err := h.service.ListStatuses(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: statuses})
}

func (h *Handler) listSizes(w http.ResponseWriter, r *http.Request) {
	sizes, err := h.service.ListSizes(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: sizes})
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	item, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: item})
}

func (h *Handler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_slug", "A slug is required.", nil)
		return
	}
	item, err := h.service.GetBySlug(r.Context(), slug)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: item})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var request upsertRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body is not valid JSON.", nil)
		return
	}
	item, err := h.service.Update(r.Context(), id, request.toInput())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: item})
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var request patchRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body is not valid JSON.", nil)
		return
	}
	item, err := h.service.Patch(r.Context(), id, request.toInput())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dataResponse{Data: item})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (request upsertRequest) toInput() service.UpsertInput {
	images := make([]service.ImageInput, 0, len(request.Images))
	for _, image := range request.Images {
		images = append(images, service.ImageInput{
			URL:      image.URL,
			AltText:  image.AltText,
			Position: image.Position,
		})
	}
	return service.UpsertInput{
		Name:             request.Name,
		Slug:             request.Slug,
		CategoryID:       request.CategoryID,
		StatusID:         request.StatusID,
		SizeID:           request.SizeID,
		Summary:          request.Summary,
		Description:      request.Description,
		Audience:         request.Audience,
		Color:            request.Color,
		Material:         request.Material,
		CareInstructions: request.CareInstructions,
		Measurements:     request.Measurements,
		Brand:            request.Brand,
		PriceCents:       request.PriceCents,
		Currency:         request.Currency,
		Active:           request.Active,
		Images:           images,
	}
}

func (request patchRequest) toInput() service.PatchInput {
	var images *[]service.ImageInput
	if request.Images != nil {
		mappedImages := make([]service.ImageInput, 0, len(*request.Images))
		for _, image := range *request.Images {
			mappedImages = append(mappedImages, service.ImageInput{
				URL:      image.URL,
				AltText:  image.AltText,
				Position: image.Position,
			})
		}
		images = &mappedImages
	}
	return service.PatchInput{
		Name:             request.Name,
		Slug:             request.Slug,
		CategoryID:       request.CategoryID,
		StatusID:         request.StatusID,
		SizeID:           request.SizeID,
		Summary:          request.Summary,
		Description:      request.Description,
		Audience:         request.Audience,
		Color:            request.Color,
		Material:         request.Material,
		CareInstructions: request.CareInstructions,
		Measurements:     request.Measurements,
		Brand:            request.Brand,
		PriceCents:       request.PriceCents,
		Currency:         request.Currency,
		Active:           request.Active,
		Images:           images,
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "The clothing ID must be a positive integer.", nil)
		return 0, false
	}
	return id, true
}

func queryInt(r *http.Request, key string, fallback int) int {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func queryUint64(r *http.Request, key string) uint64 {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func writeServiceError(w http.ResponseWriter, err error) {
	if validationError, ok := service.IsValidationError(err); ok {
		httpx.Error(w, http.StatusUnprocessableEntity, "validation_failed", "Some fields are invalid.", validationError.Fields)
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Clothing item was not found.", nil)
	case errors.Is(err, domain.ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "A clothing item with that slug already exists.", nil)
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
	}
}
