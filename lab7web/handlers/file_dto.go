package handlers

import "mime/multipart"

// FileUploadInput DTO для загрузки файла
type FileUploadInput struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}

// FileResponse DTO для ответа
type FileResponse struct {
	ID           string `json:"id"`
	OriginalName string `json:"originalName"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mimeType"`
	CreatedAt    string `json:"createdAt"`
}

// ProfileUpdateInput DTO для обновления профиля
type ProfileUpdateInput struct {
	DisplayName  string  `json:"displayName,omitempty"`
	Bio          string  `json:"bio,omitempty"`
	AvatarFileID *string `json:"avatarFileId,omitempty"`
}

// ProfileResponse DTO для ответа
type ProfileResponse struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	DisplayName string  `json:"displayName,omitempty"`
	Bio         string  `json:"bio,omitempty"`
	AvatarURL   *string `json:"avatarUrl,omitempty"`
	CreatedAt   string  `json:"createdAt"`
}
