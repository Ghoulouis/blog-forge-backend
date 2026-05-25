package model

type PresignUploadFileRequest struct {
	Filename    string `json:"filename" binding:"required"`
	Size        int64  `json:"size" binding:"required"`
	ContentType string `json:"contentType" binding:"required"`
}

type PresignUploadRequest struct {
	Files []PresignUploadFileRequest `json:"files" binding:"required"`
}

type PresignUploadItem struct {
	Key       string `json:"key"`
	UploadURL string `json:"uploadUrl"`
}

type PresignUploadResponse struct {
	Uploads []PresignUploadItem `json:"uploads"`
}
