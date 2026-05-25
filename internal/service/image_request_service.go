package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"blog-forge/internal/model"
	"blog-forge/internal/repository"
	"blog-forge/internal/storage"
)

const (
	CoinPerGeneratedImage = 2
	MaxInputImages        = 3
	MaxGeneratedImages    = 3
)

type ImageRequestService struct {
	imageRepo *repository.ImageRepository
	r2        *storage.R2Storage
	// userRepo dùng để check coin sau
	// queue dùng để enqueue job sau
}

func NewImageRequestService(
	imageRepo *repository.ImageRepository,
	r2 *storage.R2Storage,
) *ImageRequestService {
	return &ImageRequestService{
		imageRepo: imageRepo,
		r2:        r2,
	}
}

func (s *ImageRequestService) CreateImageRequest(
	ctx context.Context,
	userID uint,
	req model.CreateImageRequest,
) (*model.CreateImageRequestResponse, error) {
	if len(req.ImageKeys) == 0 {
		return nil, errors.New("at least 1 image is required")
	}

	if len(req.ImageKeys) > MaxInputImages {
		return nil, errors.New("maximum 3 input images allowed")
	}

	if req.NumImages < 1 || req.NumImages > MaxGeneratedImages {
		return nil, errors.New("numImages must be between 1 and 3")
	}

	coinCost := req.NumImages * CoinPerGeneratedImage

	images := make([]model.Image, 0, len(req.ImageKeys))

	for _, key := range req.ImageKeys {
		if !isUserOriginalImageKey(userID, key) {
			return nil, fmt.Errorf("invalid image key: %s", key)
		}

		size, contentType, err := s.r2.HeadObject(ctx, key)
		if err != nil {
			return nil, fmt.Errorf("image not found in storage: %s", key)
		}

		if size <= 0 {
			return nil, fmt.Errorf("invalid image size: %s", key)
		}

		if !isAllowedImageContentType(contentType) {
			return nil, fmt.Errorf("invalid image content type: %s", contentType)
		}

		images = append(images, model.Image{
			UserID:    userID,
			Type:      "original",
			R2Key:     key,
			MimeType:  contentType,
			SizeBytes: size,
			IsCover:   false,
		})
	}

	imageRequest := &model.ImageRequest{
		UserID:              userID,
		Prompt:              strings.TrimSpace(req.Prompt),
		Status:              "pending",
		InputImageCount:     len(req.ImageKeys),
		GeneratedImageCount: req.NumImages,
		CoinCost:            coinCost,
	}

	if err := s.imageRepo.CreateImageRequestWithImages(imageRequest, images); err != nil {
		return nil, err
	}

	// TODO:
	// 1. check coin balance
	// 2. deduct coin
	// 3. enqueue generate image job

	return &model.CreateImageRequestResponse{
		RequestID: imageRequest.ID,
		Status:    imageRequest.Status,
		CoinCost:  coinCost,
	}, nil
}

func isUserOriginalImageKey(userID uint, key string) bool {
	prefix := "users/" + strconv.FormatUint(uint64(userID), 10) + "/original/"
	return strings.HasPrefix(key, prefix)
}

func isAllowedImageContentType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return true
	default:
		return false
	}
}
