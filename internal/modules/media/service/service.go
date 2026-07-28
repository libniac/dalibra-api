package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"dalibra-api/internal/modules/media/domain"
)

const clothingDirectory = "clothes"

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Service struct {
	storage       domain.Storage
	maxImageBytes int64
}

func New(storage domain.Storage, maxImageBytes int64) *Service {
	return &Service{
		storage:       storage,
		maxImageBytes: maxImageBytes,
	}
}

func (s *Service) UploadClothingImage(
	ctx context.Context,
	source io.Reader,
) (domain.StoredImage, error) {
	data, err := io.ReadAll(io.LimitReader(source, s.maxImageBytes+1))
	if err != nil {
		return domain.StoredImage{}, fmt.Errorf("read image: %w", err)
	}
	if int64(len(data)) > s.maxImageBytes {
		return domain.StoredImage{}, domain.ErrImageTooLarge
	}
	if len(data) == 0 {
		return domain.StoredImage{}, domain.ErrInvalidImage
	}

	contentType := strings.ToLower(http.DetectContentType(data))
	extension, allowed := allowedImageTypes[contentType]
	if !allowed {
		return domain.StoredImage{}, domain.ErrInvalidImage
	}

	token, err := randomToken()
	if err != nil {
		return domain.StoredImage{}, err
	}
	fileName := token + extension
	if err := s.storage.Save(ctx, clothingDirectory, fileName, data); err != nil {
		return domain.StoredImage{}, err
	}

	return domain.StoredImage{
		URL:         filepath.ToSlash("/uploads/" + clothingDirectory + "/" + fileName),
		FileName:    fileName,
		ContentType: contentType,
		Size:        int64(len(data)),
	}, nil
}

func randomToken() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate image name: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}

func IsInvalidImage(err error) bool {
	return errors.Is(err, domain.ErrInvalidImage)
}

func IsImageTooLarge(err error) bool {
	return errors.Is(err, domain.ErrImageTooLarge)
}
