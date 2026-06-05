package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goapp/config"
	"goapp/models"
	"goapp/repository"
	"goapp/services"
)

type FileHandler struct {
	fileRepo     *repository.FileRepo
	userRepo     *repository.UserRepo
	minioService *services.MinioService
	cacheService *services.CacheService
}

func NewFileHandler(
	fileRepo *repository.FileRepo,
	userRepo *repository.UserRepo,
	minioService *services.MinioService,
	cacheService *services.CacheService,
) *FileHandler {
	return &FileHandler{
		fileRepo:     fileRepo,
		userRepo:     userRepo,
		minioService: minioService,
		cacheService: cacheService,
	}
}

// UploadFile загружает файл в MinIO
func (h *FileHandler) UploadFile(c *gin.Context) {
	log.Println("=== UPLOAD FILE REQUEST RECEIVED ===")

	// Проверяем авторизацию
	userID, exists := c.Get("currentUser")
	if !exists {
		log.Println("ERROR: User not authorized")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	log.Printf("User ID: %s", userID)

	// Получаем файл из формы
	fileHeader, err := c.FormFile("file")
	if err != nil {
		log.Printf("ERROR getting file: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "file is required",
			"details": "Please send file with field name 'file'",
		})
		return
	}

	log.Printf("File received: %s, size: %d bytes, type: %s",
		fileHeader.Filename,
		fileHeader.Size,
		fileHeader.Header.Get("Content-Type"))

	// Валидация размера файла
	maxSize := config.MaxFileSize()
	if fileHeader.Size > maxSize {
		log.Printf("ERROR: File too large: %d > %d", fileHeader.Size, maxSize)
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": fmt.Sprintf("file size exceeds limit (%d bytes)", maxSize),
		})
		return
	}

	// Валидация MIME типа
	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	allowedTypes := config.AllowedMimeTypes()
	allowed := false
	for _, t := range allowedTypes {
		if mimeType == t {
			allowed = true
			break
		}
	}

	if !allowed {
		log.Printf("ERROR: File type not allowed: %s", mimeType)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   fmt.Sprintf("file type %s is not allowed", mimeType),
			"allowed": allowedTypes,
		})
		return
	}

	// Загружаем файл в MinIO
	log.Println("Uploading to MinIO...")
	uploadResult, err := h.minioService.UploadFile(fileHeader, userID.(string))
	if err != nil {
		log.Printf("ERROR uploading to MinIO: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to upload file",
			"details": err.Error(),
		})
		return
	}
	log.Printf("Uploaded to MinIO. ObjectKey: %s", uploadResult.ObjectKey)

	// Сохраняем метаданные в БД
	userObjectID, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		log.Printf("ERROR parsing user ID: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id"})
		return
	}

	file := &models.File{
		UserID:       userObjectID,
		OriginalName: fileHeader.Filename,
		ObjectKey:    uploadResult.ObjectKey,
		Size:         uploadResult.Size,
		MimeType:     uploadResult.MimeType,
		Bucket:       h.minioService.GetBucket(),
	}

	if err := h.fileRepo.Create(file); err != nil {
		log.Printf("ERROR saving metadata to DB: %v", err)
		// Откатываем загрузку в MinIO
		h.minioService.DeleteFile(uploadResult.ObjectKey)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to save file metadata",
			"details": err.Error(),
		})
		return
	}
	log.Printf("File metadata saved. File ID: %s", file.ID.Hex())

	// Инвалидируем кеш
	cacheKey := fmt.Sprintf("wp:files:user:%s:list", userID.(string))
	h.cacheService.Delete(cacheKey)

	c.JSON(http.StatusCreated, FileResponse{
		ID:           file.ID.Hex(),
		OriginalName: file.OriginalName,
		Size:         file.Size,
		MimeType:     file.MimeType,
		CreatedAt:    file.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// DownloadFile скачивает файл
func (h *FileHandler) DownloadFile(c *gin.Context) {
	fileID := c.Param("fileId")
	userID, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	log.Printf("Download file request: fileID=%s, userID=%s", fileID, userID)

	// Получаем метаданные файла
	file, err := h.fileRepo.FindByIDAndUserID(fileID, userID.(string))
	if err != nil {
		log.Printf("ERROR file not found: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	// Получаем поток из MinIO
	stream, err := h.minioService.GetFileStream(file.ObjectKey)
	if err != nil {
		log.Printf("ERROR getting file stream: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}
	defer stream.Close()

	// Устанавливаем заголовки
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.OriginalName))
	c.Header("Content-Length", strconv.FormatInt(file.Size, 10))

	// Отправляем поток
	c.DataFromReader(http.StatusOK, file.Size, file.MimeType, stream, nil)
}

// DeleteFile удаляет файл
func (h *FileHandler) DeleteFile(c *gin.Context) {
	fileID := c.Param("fileId")
	userID, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	log.Printf("Delete file request: fileID=%s, userID=%s", fileID, userID)

	// Проверяем владение
	file, err := h.fileRepo.FindByIDAndUserID(fileID, userID.(string))
	if err != nil {
		log.Printf("ERROR file not found: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	// Удаляем из MinIO
	if err := h.minioService.DeleteFile(file.ObjectKey); err != nil {
		log.Printf("WARNING: Failed to delete from MinIO: %v", err)
		// Продолжаем, удаляем из БД
	}

	// Soft delete в БД
	if err := h.fileRepo.Delete(fileID); err != nil {
		log.Printf("ERROR deleting from DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file"})
		return
	}

	// Инвалидируем кеш
	cacheKeyMeta := fmt.Sprintf("wp:files:%s:meta", fileID)
	cacheKeyList := fmt.Sprintf("wp:files:user:%s:list", userID.(string))
	h.cacheService.Delete(cacheKeyMeta)
	h.cacheService.Delete(cacheKeyList)

	log.Printf("File deleted successfully: %s", fileID)
	c.Status(http.StatusNoContent)
}

// GetUserFiles возвращает список файлов пользователя
func (h *FileHandler) GetUserFiles(c *gin.Context) {
	userID, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	log.Printf("Get user files request: userID=%s", userID)

	cacheKey := fmt.Sprintf("wp:files:user:%s:list", userID.(string))

	// Проверка кеша
	var files []models.File
	if h.cacheService.IsEnabled() {
		if err := h.cacheService.Get(cacheKey, &files); err == nil {
			log.Printf("Returning %d files from cache", len(files))
			c.JSON(http.StatusOK, h.toFileResponses(files))
			return
		}
	}

	// Загрузка из БД
	files, err := h.fileRepo.GetFilesByUserID(userID.(string))
	if err != nil {
		log.Printf("ERROR getting files from DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get files"})
		return
	}

	log.Printf("Found %d files in DB", len(files))

	// Сохраняем в кеш
	if h.cacheService.IsEnabled() {
		h.cacheService.Set(cacheKey, files, 300)
	}

	c.JSON(http.StatusOK, h.toFileResponses(files))
}

func (h *FileHandler) toFileResponses(files []models.File) []FileResponse {
	responses := make([]FileResponse, len(files))
	for i, f := range files {
		responses[i] = FileResponse{
			ID:           f.ID.Hex(),
			OriginalName: f.OriginalName,
			Size:         f.Size,
			MimeType:     f.MimeType,
			CreatedAt:    f.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	return responses
}
