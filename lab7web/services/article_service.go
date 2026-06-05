package services

import (
	"fmt"
	"goapp/models"
	"goapp/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type ArticleService struct {
	repo  *repository.ArticleRepo
	cache *CacheService
}

func NewArticleService(repo *repository.ArticleRepo, cache *CacheService) *ArticleService {
	return &ArticleService{
		repo:  repo,
		cache: cache,
	}
}

func (s *ArticleService) generateListCacheKey(userID string, page, limit int) string {
	return fmt.Sprintf("wp:items:user:%s:list:page:%d:limit:%d", userID, page, limit)
}

func (s *ArticleService) generateItemCacheKey(id string) string {
	return fmt.Sprintf("wp:items:detail:%s", id)
}

func (s *ArticleService) CreateArticle(article *models.Article) (*models.Article, error) {
	if err := s.repo.Create(article); err != nil {
		return nil, err
	}

	if s.cache != nil && s.cache.IsEnabled() {
		pattern := fmt.Sprintf("wp:items:user:%s:list:*", article.UserID.Hex())
		s.cache.DeleteByPattern(pattern)
	}

	return article, nil
}

func (s *ArticleService) GetArticleByID(id string) (*models.Article, error) {
	cacheKey := s.generateItemCacheKey(id)

	if s.cache != nil && s.cache.IsEnabled() {
		var article models.Article
		if err := s.cache.Get(cacheKey, &article); err == nil {
			return &article, nil
		}
	}

	article, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if s.cache != nil && s.cache.IsEnabled() {
		s.cache.Set(cacheKey, article)
	}

	return article, nil
}

func (s *ArticleService) GetArticlesByUser(userID string, page, limit int) ([]models.Article, int64, error) {
	cacheKey := s.generateListCacheKey(userID, page, limit)

	if s.cache != nil && s.cache.IsEnabled() {
		var cached struct {
			Articles []models.Article `json:"articles"`
			Total    int64            `json:"total"`
		}
		if err := s.cache.Get(cacheKey, &cached); err == nil {
			return cached.Articles, cached.Total, nil
		}
	}

	articles, total, err := s.repo.FindByUserID(userID, int64(page), int64(limit))
	if err != nil {
		return nil, 0, err
	}

	if s.cache != nil && s.cache.IsEnabled() {
		cachedData := struct {
			Articles []models.Article `json:"articles"`
			Total    int64            `json:"total"`
		}{
			Articles: articles,
			Total:    total,
		}
		s.cache.Set(cacheKey, cachedData)
	}

	return articles, total, nil
}

func (s *ArticleService) UpdateArticle(article *models.Article, data map[string]interface{}) (*models.Article, error) {
	update := bson.M{}
	if title, ok := data["title"].(string); ok && title != "" {
		update["title"] = title
		article.Title = title
	}
	if content, ok := data["content"].(string); ok && content != "" {
		update["content"] = content
		article.Content = content
	}
	if status, ok := data["status"].(string); ok && status != "" {
		update["status"] = status
		article.Status = status
	}

	if len(update) == 0 {
		return article, nil
	}

	if err := s.repo.Update(article.ID.Hex(), update); err != nil {
		return nil, err
	}

	if s.cache != nil && s.cache.IsEnabled() {
		s.cache.Delete(s.generateItemCacheKey(article.ID.Hex()))
		pattern := fmt.Sprintf("wp:items:user:%s:list:*", article.UserID.Hex())
		s.cache.DeleteByPattern(pattern)
	}

	return article, nil
}

func (s *ArticleService) DeleteArticle(article *models.Article) error {
	if err := s.repo.Delete(article.ID.Hex()); err != nil {
		return err
	}

	if s.cache != nil && s.cache.IsEnabled() {
		s.cache.Delete(s.generateItemCacheKey(article.ID.Hex()))
		pattern := fmt.Sprintf("wp:items:user:%s:list:*", article.UserID.Hex())
		s.cache.DeleteByPattern(pattern)
	}

	return nil
}
