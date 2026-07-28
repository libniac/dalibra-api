package domain

import (
	"context"
	"errors"
)

var (
	ErrInvalidImage  = errors.New("invalid image")
	ErrImageTooLarge = errors.New("image exceeds allowed size")
)

type StoredImage struct {
	URL         string `json:"url"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type Storage interface {
	Save(ctx context.Context, directory, fileName string, data []byte) error
}
