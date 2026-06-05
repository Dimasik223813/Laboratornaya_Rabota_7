package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goapp/models"
	"goapp/services"
)

// ArticleCreateInput DTO для создания статьи
type ArticleCreateInput struct {
	Title   string `json:"title" binding:"required" example:"Моя первая статья" description:"Заголовок статьи"`
	Content string `json:"content" example:"Текст статьи..." description:"Содержимое статьи"`
	Status  string `json:"status" binding:"required,oneof=draft published" example:"draft" description:"Статус статьи"`
}

// ArticleUpdateInput DTO для обновления статьи
type ArticleUpdateInput struct {
	Title   string `json:"title" example:"Обновленный заголовок" description:"Заголовок статьи"`
	Content string `json:"content" example:"Обновленный текст..." description:"Содержимое статьи"`
	Status  string `json:"status" example:"published" description:"Статус статьи" enums:"draft,published"`
}

// ArticleResponse DTO для ответа
type ArticleResponse struct {
	ID        string `json:"id" example:"507f1f77bcf86cd799439011" description:"ID статьи"`
	Title     string `json:"title" example:"Моя первая статья" description:"Заголовок статьи"`
	Content   string `json:"content" example:"Текст статьи..." description:"Содержимое статьи"`
	Status    string `json:"status" example:"published" description:"Статус статьи"`
	UserID    string `json:"user_id" example:"507f1f77bcf86cd799439012" description:"ID владельца"`
	CreatedAt string `json:"created_at" example:"2024-01-15T12:00:00Z" description:"Дата создания"`
	UpdatedAt string `json:"updated_at" example:"2024-01-15T12:30:00Z" description:"Дата обновления"`
}

// ArticlesListResponse DTO для списка статей с пагинацией
type ArticlesListResponse struct {
	Data  []ArticleResponse `json:"data"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

// CreateArticleHandler godoc
// @Summary      Создание новой статьи
// @Description  Создает новую статью для авторизованного пользователя
// @Tags         Articles
// @Accept       json
// @Produce      json
// @Param        request body ArticleCreateInput true "Данные для создания статьи"
// @Success      201 {object} ArticleResponse "Статья успешно создана"
// @Failure      400 {object} map[string]interface{} "Неверный формат запроса"
// @Failure      401 {object} map[string]interface{} "Не авторизован"
// @Failure      500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router       /api/articles [post]
// @Security     CookieAuth
func CreateArticleHandler(articleService *services.ArticleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input ArticleCreateInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userIDRaw, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		userIDStr, ok := userIDRaw.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id type"})
			return
		}

		userID, err := primitive.ObjectIDFromHex(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		article := &models.Article{
			Title:   input.Title,
			Content: input.Content,
			Status:  input.Status,
			UserID:  userID,
		}

		created, err := articleService.CreateArticle(article)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot create article"})
			return
		}

		c.JSON(http.StatusCreated, ArticleResponse{
			ID:        created.ID.Hex(),
			Title:     created.Title,
			Content:   created.Content,
			Status:    created.Status,
			UserID:    created.UserID.Hex(),
			CreatedAt: created.CreatedAt.Format(time.RFC3339),
			UpdatedAt: created.UpdatedAt.Format(time.RFC3339),
		})
	}
}

// GetArticlesHandler godoc
// @Summary      Получение списка статей пользователя
// @Description  Возвращает все статьи текущего авторизованного пользователя с пагинацией
// @Tags         Articles
// @Produce      json
// @Param        page query int false "Номер страницы" default(1) example(1)
// @Param        limit query int false "Количество записей на странице" default(10) example(10)
// @Success      200 {object} ArticlesListResponse "Список статей"
// @Failure      401 {object} map[string]interface{} "Не авторизован"
// @Failure      500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router       /api/articles [get]
// @Security     CookieAuth
func GetArticlesHandler(articleService *services.ArticleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDRaw, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		userIDStr, ok := userIDRaw.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id type"})
			return
		}

		// Пагинация
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}

		limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
		if err != nil || limit < 1 {
			limit = 10
		}
		if limit > 100 {
			limit = 100
		}

		articles, total, err := articleService.GetArticlesByUser(userIDStr, page, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot fetch articles"})
			return
		}

		response := make([]ArticleResponse, len(articles))
		for i, art := range articles {
			response[i] = ArticleResponse{
				ID:        art.ID.Hex(),
				Title:     art.Title,
				Content:   art.Content,
				Status:    art.Status,
				UserID:    art.UserID.Hex(),
				CreatedAt: art.CreatedAt.Format(time.RFC3339),
				UpdatedAt: art.UpdatedAt.Format(time.RFC3339),
			}
		}

		c.JSON(http.StatusOK, ArticlesListResponse{
			Data:  response,
			Total: total,
			Page:  page,
			Limit: limit,
		})
	}
}

// GetArticleByIDHandler godoc
// @Summary      Получение статьи по ID
// @Description  Возвращает статью по указанному ID (только если пользователь является владельцем)
// @Tags         Articles
// @Produce      json
// @Param        id path string true "ID статьи" example:"507f1f77bcf86cd799439011"
// @Success      200 {object} ArticleResponse "Статья найдена"
// @Failure      401 {object} map[string]interface{} "Не авторизован"
// @Failure      403 {object} map[string]interface{} "Доступ запрещен (не владелец)"
// @Failure      404 {object} map[string]interface{} "Статья не найдена"
// @Failure      500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router       /api/articles/{id} [get]
// @Security     CookieAuth
func GetArticleByIDHandler(articleService *services.ArticleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		userIDRaw, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userIDStr := userIDRaw.(string)

		article, err := articleService.GetArticleByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}

		if article.UserID.Hex() != userIDStr {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		c.JSON(http.StatusOK, ArticleResponse{
			ID:        article.ID.Hex(),
			Title:     article.Title,
			Content:   article.Content,
			Status:    article.Status,
			UserID:    article.UserID.Hex(),
			CreatedAt: article.CreatedAt.Format(time.RFC3339),
			UpdatedAt: article.UpdatedAt.Format(time.RFC3339),
		})
	}
}

// UpdateArticleHandler godoc
// @Summary      Обновление статьи
// @Description  Обновляет существующую статью (только если пользователь является владельцем)
// @Tags         Articles
// @Accept       json
// @Produce      json
// @Param        id path string true "ID статьи" example:"507f1f77bcf86cd799439011"
// @Param        request body ArticleUpdateInput true "Данные для обновления"
// @Success      200 {object} ArticleResponse "Статья успешно обновлена"
// @Failure      400 {object} map[string]interface{} "Неверный формат запроса"
// @Failure      401 {object} map[string]interface{} "Не авторизован"
// @Failure      403 {object} map[string]interface{} "Доступ запрещен (не владелец)"
// @Failure      404 {object} map[string]interface{} "Статья не найдена"
// @Failure      500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router       /api/articles/{id} [put]
// @Security     CookieAuth
func UpdateArticleHandler(articleService *services.ArticleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		userIDRaw, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userIDStr := userIDRaw.(string)

		var input ArticleUpdateInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		article, err := articleService.GetArticleByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}

		if article.UserID.Hex() != userIDStr {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		// Собираем только измененные поля
		updateData := make(map[string]interface{})
		if input.Title != "" {
			updateData["title"] = input.Title
		}
		if input.Content != "" {
			updateData["content"] = input.Content
		}
		if input.Status != "" {
			updateData["status"] = input.Status
		}

		if len(updateData) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
			return
		}

		updated, err := articleService.UpdateArticle(article, updateData)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot update article"})
			return
		}

		c.JSON(http.StatusOK, ArticleResponse{
			ID:        updated.ID.Hex(),
			Title:     updated.Title,
			Content:   updated.Content,
			Status:    updated.Status,
			UserID:    updated.UserID.Hex(),
			CreatedAt: updated.CreatedAt.Format(time.RFC3339),
			UpdatedAt: updated.UpdatedAt.Format(time.RFC3339),
		})
	}
}

// DeleteArticleHandler godoc
// @Summary      Удаление статьи
// @Description  Удаляет статью (soft delete) (только если пользователь является владельцем)
// @Tags         Articles
// @Produce      json
// @Param        id path string true "ID статьи" example:"507f1f77bcf86cd799439011"
// @Success      200 {object} map[string]interface{} "Статья успешно удалена"
// @Failure      401 {object} map[string]interface{} "Не авторизован"
// @Failure      403 {object} map[string]interface{} "Доступ запрещен (не владелец)"
// @Failure      404 {object} map[string]interface{} "Статья не найдена"
// @Failure      500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router       /api/articles/{id} [delete]
// @Security     CookieAuth
func DeleteArticleHandler(articleService *services.ArticleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		userIDRaw, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userIDStr := userIDRaw.(string)

		article, err := articleService.GetArticleByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}

		if article.UserID.Hex() != userIDStr {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		if err := articleService.DeleteArticle(article); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot delete article"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "article deleted successfully"})
	}
}
