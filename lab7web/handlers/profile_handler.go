package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goapp/models"
	"goapp/repository"
	"goapp/services"
)

type ProfileHandler struct {
	userRepo     *repository.UserRepo
	fileRepo     *repository.FileRepo
	cacheService *services.CacheService
	minioService *services.MinioService
}

func NewProfileHandler(
	userRepo *repository.UserRepo,
	fileRepo *repository.FileRepo,
	cacheService *services.CacheService,
	minioService *services.MinioService,
) *ProfileHandler {
	return &ProfileHandler{
		userRepo:     userRepo,
		fileRepo:     fileRepo,
		cacheService: cacheService,
		minioService: minioService,
	}
}

// GetProfile возвращает профиль текущего пользователя
// @Summary      Получение профиля
// @Description  Возвращает профиль текущего авторизованного пользователя
// @Tags         Profile
// @Produce      json
// @Success      200 {object} ProfileResponse
// @Failure      401 {object} map[string]interface{}
// @Router       /profile [get]
// @Security     CookieAuth
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	cacheKey := "wp:users:profile:" + userID.(string)

	// Проверка кеша
	var response ProfileResponse
	if h.cacheService.IsEnabled() {
		if err := h.cacheService.Get(cacheKey, &response); err == nil {
			c.JSON(http.StatusOK, response)
			return
		}
	}

	// Загрузка из БД
	user, err := h.userRepo.FindByID(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
		return
	}

	response = h.toProfileResponse(user)

	// Сохраняем в кеш
	if h.cacheService.IsEnabled() {
		h.cacheService.Set(cacheKey, response)
	}

	c.JSON(http.StatusOK, response)
}

// UpdateProfile обновляет профиль текущего пользователя
// @Summary      Обновление профиля
// @Description  Обновляет данные профиля текущего пользователя (displayName, bio, avatarFileId)
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        request body ProfileUpdateInput true "Данные для обновления"
// @Success      200 {object} ProfileResponse
// @Failure      400 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{}
// @Failure      403 {object} map[string]interface{}
// @Router       /profile [post]
// @Security     CookieAuth
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var input ProfileUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Загружаем пользователя
	user, err := h.userRepo.FindByID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Обновляем поля
	if input.DisplayName != "" {
		user.DisplayName = input.DisplayName
	}
	if input.Bio != "" {
		user.Bio = input.Bio
	}
	if input.AvatarFileID != nil && *input.AvatarFileID != "" {
		// Проверяем, что файл принадлежит пользователю
		avatarID, err := primitive.ObjectIDFromHex(*input.AvatarFileID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid avatar file id"})
			return
		}

		file, err := h.fileRepo.FindByIDAndUserID(*input.AvatarFileID, userID.(string))
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "file not found or access denied"})
			return
		}

		// Проверяем что это изображение
		if file.MimeType != "image/jpeg" && file.MimeType != "image/jpg" && file.MimeType != "image/png" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "avatar must be an image"})
			return
		}

		user.AvatarFileID = &avatarID
	}

	// Сохраняем изменения
	if err := h.userRepo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}

	// Инвалидируем кеш
	cacheKey := "wp:users:profile:" + userID.(string)
	h.cacheService.Delete(cacheKey)

	c.JSON(http.StatusOK, h.toProfileResponse(user))
}

func (h *ProfileHandler) toProfileResponse(user *models.User) ProfileResponse {
	resp := ProfileResponse{
		ID:          user.ID.Hex(),
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Bio:         user.Bio,
		CreatedAt:   user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	// Формируем URL для аватара (если есть)
	if user.AvatarFileID != nil {
		avatarURL := fmt.Sprintf("/files/%s", user.AvatarFileID.Hex())
		resp.AvatarURL = &avatarURL
	}

	return resp
}
