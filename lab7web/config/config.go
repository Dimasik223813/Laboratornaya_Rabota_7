package config

import (
	"os"
	"strconv"
	"time"
)

func MongoURI() string {
	return os.Getenv("MONGO_URI")
}

func DatabaseName() string {
	return os.Getenv("DB_NAME")
}

func JwtAccessSecret() []byte {
	return []byte(os.Getenv("JWT_ACCESS_SECRET"))
}

func JwtRefreshSecret() []byte {
	return []byte(os.Getenv("JWT_REFRESH_SECRET"))
}

func AccessTokenExpiration() time.Duration {
	d, _ := time.ParseDuration(os.Getenv("JWT_ACCESS_EXPIRATION"))
	if d == 0 {
		return 15 * time.Minute
	}
	return d
}

func RefreshTokenExpiration() time.Duration {
	d, _ := time.ParseDuration(os.Getenv("JWT_REFRESH_EXPIRATION"))
	if d == 0 {
		return 7 * 24 * time.Hour
	}
	return d
}

func RedisHost() string {
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		return "localhost"
	}
	return host
}

func RedisPort() string {
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		return "6379"
	}
	return port
}

func RedisPassword() string {
	return os.Getenv("REDIS_PASSWORD")
}

func RedisDB() int {
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	return db
}

func RedisTTL() time.Duration {
	ttl, _ := strconv.Atoi(os.Getenv("REDIS_TTL"))
	if ttl == 0 {
		return 3600 * time.Second
	}
	return time.Duration(ttl) * time.Second
}

// MinIO config
func MinIOEndpoint() string {
	return os.Getenv("MINIO_ENDPOINT")
}

func MinIOAccessKey() string {
	return os.Getenv("MINIO_ACCESS_KEY")
}

func MinIOSecretKey() string {
	return os.Getenv("MINIO_SECRET_KEY")
}

func MinIOBucket() string {
	return os.Getenv("MINIO_BUCKET")
}

func MinIOUseSSL() bool {
	return os.Getenv("MINIO_USE_SSL") == "true"
}

func MaxFileSize() int64 {
	size, _ := strconv.ParseInt(os.Getenv("MAX_FILE_SIZE"), 10, 64)
	if size == 0 {
		return 10 * 1024 * 1024 // 10MB default
	}
	return size
}

func AllowedMimeTypes() []string {
	return []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"application/pdf",
		"text/plain",
	}
}
