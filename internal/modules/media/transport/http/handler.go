package mediahttp

import (
	"net/http"

	"dalibra-api/internal/modules/media/service"
	"dalibra-api/internal/shared/httpx"
)

type Handler struct {
	service         *service.Service
	maxRequestBytes int64
}

type dataResponse struct {
	Data any `json:"data"`
}

func NewHandler(service *service.Service, maxImageBytes int64) *Handler {
	return &Handler{
		service:         service,
		maxRequestBytes: maxImageBytes + (1 << 20),
	}
}

func (h *Handler) Register(
	mux *http.ServeMux,
	requireAdmin func(http.Handler) http.Handler,
) {
	mux.Handle(
		"POST /api/v1/uploads/clothes",
		requireAdmin(http.HandlerFunc(h.uploadClothingImage)),
	)
}

func (h *Handler) uploadClothingImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestBytes)
	if err := r.ParseMultipartForm(h.maxRequestBytes); err != nil {
		httpx.Error(
			w,
			http.StatusRequestEntityTooLarge,
			"image_too_large",
			"The image exceeds the allowed size.",
			nil,
		)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		httpx.Error(
			w,
			http.StatusBadRequest,
			"image_required",
			"An image file is required.",
			nil,
		)
		return
	}
	defer file.Close()

	image, err := h.service.UploadClothingImage(r.Context(), file)
	if err != nil {
		switch {
		case service.IsImageTooLarge(err):
			httpx.Error(
				w,
				http.StatusRequestEntityTooLarge,
				"image_too_large",
				"The image exceeds the allowed size.",
				nil,
			)
		case service.IsInvalidImage(err):
			httpx.Error(
				w,
				http.StatusUnprocessableEntity,
				"invalid_image",
				"Only JPG, PNG and WebP images are allowed.",
				nil,
			)
		default:
			httpx.Error(
				w,
				http.StatusInternalServerError,
				"upload_failed",
				"The image could not be stored.",
				nil,
			)
		}
		return
	}

	httpx.JSON(w, http.StatusCreated, dataResponse{Data: image})
}
