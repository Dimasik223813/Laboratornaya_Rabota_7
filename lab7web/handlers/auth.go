package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"goapp/config"
	"goapp/models"
	"goapp/repository"
	"goapp/services"
)

func generateState() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

type RegisterInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func setTokenCookies(c *gin.Context, accessToken, refreshToken string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("access_token", accessToken, int(config.AccessTokenExpiration().Seconds()), "/", "", false, true)
	c.SetCookie("refresh_token", refreshToken, int(config.RefreshTokenExpiration().Seconds()), "/", "", false, true)
}

func clearTokenCookies(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)
}

func RegisterHandler(userRepo *repository.UserRepo, cacheService *services.CacheService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input RegisterInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if _, err := userRepo.FindByEmail(input.Email); err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user already exists"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot hash password"})
			return
		}

		user := &models.User{
			Email:    input.Email,
			Password: string(hash),
		}

		if err := userRepo.Create(user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot create user"})
			return
		}

		c.JSON(http.StatusCreated, UserResponse{
			ID:    user.ID.Hex(),
			Email: user.Email,
		})
	}
}

func LoginHandler(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		accessToken, refreshToken, err := authService.Login(input.Email, input.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		setTokenCookies(c, accessToken, refreshToken)
		c.JSON(http.StatusOK, gin.H{
			"message":       "logged in successfully",
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		})
	}
}

func RefreshHandler(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		refreshToken, err := c.Cookie("refresh_token")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no refresh token"})
			return
		}

		newAccess, newRefresh, err := authService.Refresh(refreshToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
			return
		}

		setTokenCookies(c, newAccess, newRefresh)
		c.JSON(http.StatusOK, gin.H{"message": "tokens refreshed successfully"})
	}
}

func WhoAmIHandler(userRepo *repository.UserRepo, cacheService *services.CacheService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		user, err := userRepo.FindByID(userID.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
			return
		}

		c.JSON(http.StatusOK, UserResponse{
			ID:    user.ID.Hex(),
			Email: user.Email,
		})
	}
}

func LogoutHandler(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		refreshToken, err := c.Cookie("refresh_token")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no refresh token"})
			return
		}

		authService.Logout(refreshToken)
		clearTokenCookies(c)
		c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
	}
}

func LogoutAllHandler(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("currentUser")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		authService.LogoutAll(userID.(string))
		clearTokenCookies(c)
		c.JSON(http.StatusOK, gin.H{"message": "logged out from all sessions"})
	}
}

func OAuthStartHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if provider != "yandex" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider"})
			return
		}

		state := generateState()
		c.SetCookie("oauth_state", state, 600, "/", "", false, true)

		clientID := os.Getenv("CLIENT_ID")
		callback := os.Getenv("CALLBACK_URL")

		authURL := fmt.Sprintf("https://oauth.yandex.ru/authorize?response_type=code&client_id=%s&redirect_uri=%s&state=%s",
			url.QueryEscape(clientID), url.QueryEscape(callback), url.QueryEscape(state))

		c.Redirect(http.StatusFound, authURL)
	}
}

func OAuthCallbackHandler(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if provider != "yandex" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider"})
			return
		}

		code := c.Query("code")
		state := c.Query("state")

		savedState, err := c.Cookie("oauth_state")
		if err != nil || savedState != state {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid oauth state"})
			return
		}

		tokenResp, err := http.PostForm("https://oauth.yandex.ru/token", url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {code},
			"client_id":     {os.Getenv("CLIENT_ID")},
			"client_secret": {os.Getenv("CLIENT_SECRET")},
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tokenResp.Body.Close()

		body, _ := io.ReadAll(tokenResp.Body)
		var tokenData struct {
			AccessToken string `json:"access_token"`
		}
		json.Unmarshal(body, &tokenData)

		req, _ := http.NewRequest("GET", "https://login.yandex.ru/info", nil)
		req.Header.Set("Authorization", "OAuth "+tokenData.AccessToken)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		profileBody, _ := io.ReadAll(resp.Body)
		var profile struct {
			ID           string `json:"id"`
			DefaultEmail string `json:"default_email"`
		}
		json.Unmarshal(profileBody, &profile)

		userRepo := authService.GetUserRepo()
		user, err := userRepo.FindByYandexID(profile.ID)

		if err != nil {
			user = &models.User{
				Email:    profile.DefaultEmail,
				YandexID: profile.ID,
				Password: "",
			}
			userRepo.Create(user)
		}

		accessToken, refreshToken, _ := authService.CreateTokensForUser(user)
		setTokenCookies(c, accessToken, refreshToken)
		clearTokenCookies(c)

		c.JSON(http.StatusOK, gin.H{
			"message": "oauth success",
			"user":    UserResponse{ID: user.ID.Hex(), Email: user.Email},
		})
	}
}
