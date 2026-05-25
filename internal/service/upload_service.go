package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"blog-forge/internal/model"
	"blog-forge/internal/storage"
)

const (
	MaxUploadFiles     = 3
	MaxUploadTotalSize = 30 * 1024 * 1024
	MaxUploadFileSize  = 10 * 1024 * 1024
)

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type UploadService struct {
	r2 *storage.R2Storage
}

func NewUploadService(r2 *storage.R2Storage) *UploadService {
	return &UploadService{r2: r2}
}

func (s *UploadService) CreatePresignedUploadURLs(
	ctx context.Context,
	userID string,
	req model.PresignUploadRequest,
) (*model.PresignUploadResponse, error) {
	if len(req.Files) == 0 {
		return nil, errors.New("no files provided")
	}

	if len(req.Files) > MaxUploadFiles {
		return nil, errors.New("maximum 3 files allowed")
	}

	var totalSize int64
	for _, file := range req.Files {
		totalSize += file.Size

		if file.Size <= 0 {
			return nil, fmt.Errorf("invalid file size: %s", file.Filename)
		}

		if file.Size > MaxUploadFileSize {
			return nil, fmt.Errorf("file %s exceeds 10MB", file.Filename)
		}

		if _, ok := allowedImageTypes[file.ContentType]; !ok {
			return nil, fmt.Errorf("invalid file type: %s", file.ContentType)
		}
	}

	if totalSize > MaxUploadTotalSize {
		return nil, errors.New("total upload size exceeds 30MB")
	}

	uploads := make([]model.PresignUploadItem, 0, len(req.Files))

	for _, file := range req.Files {
		ext := allowedImageTypes[file.ContentType]

		originalExt := strings.ToLower(filepath.Ext(file.Filename))
		if originalExt == ".jpg" || originalExt == ".jpeg" || originalExt == ".png" || originalExt == ".webp" {
			ext = originalExt
			if ext == ".jpeg" {
				ext = ".jpg"
			}
		}

		key := fmt.Sprintf(
			"users/%s/original/%s%s",
			userID,
			uuid.NewString(),
			ext,
		)

		uploadURL, err := s.r2.PresignPutObject(
			ctx,
			key,
			file.ContentType,
			5*time.Minute,
		)
		if err != nil {
			return nil, err
		}

		uploads = append(uploads, model.PresignUploadItem{
			Key:       key,
			UploadURL: uploadURL,
		})
	}

	return &model.PresignUploadResponse{
		Uploads: uploads,
	}, nil
}
