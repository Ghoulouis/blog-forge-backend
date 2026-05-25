package model

import "time"

type CreateImageRequest struct {
	ImageKeys []string `json:"imageKeys" binding:"required"`
	NumImages int      `json:"numImages" binding:"required,min=1,max=3"`
	Prompt    string   `json:"prompt" binding:"max=1000"`
}

type ImageRequest struct {
	ID                  uint       `json:"id" gorm:"primaryKey"`
	UserID              uint       `json:"userId"`
	Prompt              string     `json:"prompt"`
	Status              string     `json:"status"`
	InputImageCount     int        `json:"inputImageCount"`
	GeneratedImageCount int        `json:"generatedImageCount"`
	CoinCost            int        `json:"coinCost"`
	ErrorMessage        string     `json:"errorMessage"`
	CreatedAt           time.Time  `json:"createdAt"`
	CompletedAt         *time.Time `json:"completedAt"`
}

type Image struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"userId"`
	RequestID uint      `json:"requestId"`
	Type      string    `json:"type"` // original | generated
	R2Key     string    `json:"r2Key"`
	MimeType  string    `json:"mimeType"`
	SizeBytes int64     `json:"sizeBytes"`
	IsCover   bool      `json:"isCover"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateImageRequestResponse struct {
	RequestID uint   `json:"requestId"`
	Status    string `json:"status"`
	CoinCost  int    `json:"coinCost"`
}

const (
	ImageRequestStatusPending    = "pending"
	ImageRequestStatusProcessing = "processing"
	ImageRequestStatusCompleted  = "completed"
	ImageRequestStatusFailed     = "failed"

	ImageTypeOriginal  = "original"
	ImageTypeGenerated = "generated"
)

type GenerateImagePayload struct {
	RequestID uint `json:"requestId"`
	UserID    uint `json:"userId"`
}
