package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	"goapp/config"
	"goapp/models"
	"goapp/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users  *repository.UserRepo
	tokens *repository.TokenRepo
	cache  *CacheService
}

func NewAuthService(userRepo *repository.UserRepo, tokenRepo *repository.TokenRepo, cache *CacheService) *AuthService {
	return &AuthService{
		users:  userRepo,
		tokens: tokenRepo,
		cache:  cache,
	}
}

func (s *AuthService) GetUserRepo() *repository.UserRepo {
	return s.users
}

func (s *AuthService) ValidateAccessToken(tokenStr string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return config.JwtAccessSecret(), nil
	})

	if err != nil {
		log.Printf("Token parse error: %v", err)
		return nil, err
	}

	if !token.Valid {
		log.Printf("Token is invalid")
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		log.Printf("Invalid claims type")
		return nil, errors.New("invalid claims")
	}

	if exp, ok := claims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		if expTime.Before(time.Now()) {
			log.Printf("Token expired at %v", expTime)
			return nil, errors.New("token expired")
		}
	}

	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		log.Printf("No user ID in token")
		return nil, errors.New("user id not found in token")
	}

	log.Printf("Token validated for user: %s", userID)
	return token, nil
}

func (s *AuthService) Register(email, password string) (*models.User, error) {
	if _, err := s.users.FindByEmail(email); err == nil {
		return nil, errors.New("user already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:    email,
		Password: string(hash),
	}

	if err := s.users.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) CreateTokensForUser(user *models.User) (string, string, error) {
	jti := uuid.New().String()

	atClaims := jwt.MapClaims{
		"sub": user.ID.Hex(),
		"jti": jti,
		"exp": time.Now().Add(config.AccessTokenExpiration()).Unix(),
		"iat": time.Now().Unix(),
	}

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	accessToken, err := at.SignedString(config.JwtAccessSecret())
	if err != nil {
		return "", "", err
	}

	// Сохраняем в Redis (опционально, не критично)
	if s.cache != nil && s.cache.IsEnabled() {
		redisKey := fmt.Sprintf("wp:auth:user:%s:access:%s", user.ID.Hex(), jti)
		s.cache.Set(redisKey, "valid", config.AccessTokenExpiration())
	}

	refreshPlain := uuid.New().String()
	sha := sha256.New()
	sha.Write([]byte(refreshPlain))
	rtHash := hex.EncodeToString(sha.Sum(nil))

	rt := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: rtHash,
		ExpiresAt: time.Now().Add(config.RefreshTokenExpiration()),
		Revoked:   false,
	}

	if err := s.tokens.Save(rt); err != nil {
		return "", "", err
	}

	return accessToken, refreshPlain, nil
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	user, err := s.users.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	return s.CreateTokensForUser(user)
}

func (s *AuthService) Refresh(refreshToken string) (string, string, error) {
	hashed := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(hashed[:])

	rt, err := s.tokens.FindValid(tokenHash)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	user, err := s.users.FindByID(rt.UserID.Hex())
	if err != nil {
		return "", "", err
	}

	rt.Revoked = true
	s.tokens.Update(rt)

	return s.CreateTokensForUser(user)
}

func (s *AuthService) Logout(refreshToken string) error {
	hashed := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(hashed[:])

	rt, err := s.tokens.FindValid(tokenHash)
	if err != nil {
		return err
	}

	rt.Revoked = true
	return s.tokens.Update(rt)
}

func (s *AuthService) LogoutAll(userID string) error {
	return s.tokens.RevokeAllByUser(userID)
}

func (s *AuthService) InvalidateUserCache(userID string) error {
	if s.cache != nil && s.cache.IsEnabled() {
		patterns := []string{
			fmt.Sprintf("wp:users:profile:%s", userID),
			fmt.Sprintf("wp:items:user:%s:*", userID),
		}
		for _, pattern := range patterns {
			s.cache.DeleteByPattern(pattern)
		}
	}
	return nil
}
