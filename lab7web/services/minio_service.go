package services

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioService struct {
	client   *minio.Client
	bucket   string
	endpoint string
}

type UploadResult struct {
	ObjectKey string
	Size      int64
	MimeType  string
}

func NewMinioService(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*MinioService, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	ctx := context.Background()

	// Проверяем существует ли bucket, если нет - создаем
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("Bucket '%s' created successfully", bucket)
	}

	return &MinioService{
		client:   client,
		bucket:   bucket,
		endpoint: endpoint,
	}, nil
}

// UploadFile загружает файл в MinIO используя поток
func (s *MinioService) UploadFile(fileHeader *multipart.FileHeader, userID string) (*UploadResult, error) {
	// Открываем файл как поток
	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Генерируем уникальный ключ объекта
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	objectKey := fmt.Sprintf("users/%s/%d%s", userID, time.Now().UnixNano(), ext)

	// Определяем MIME тип
	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Загружаем файл потоком
	ctx := context.Background()
	info, err := s.client.PutObject(ctx, s.bucket, objectKey, src, fileHeader.Size, minio.PutObjectOptions{
		ContentType: mimeType,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return &UploadResult{
		ObjectKey: objectKey,
		Size:      info.Size,
		MimeType:  mimeType,
	}, nil
}

// GetFileStream возвращает поток для скачивания файла
func (s *MinioService) GetFileStream(objectKey string) (io.ReadCloser, error) {
	ctx := context.Background()
	obj, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file stream: %w", err)
	}
	return obj, nil
}

// GetFileInfo возвращает информацию о файле
func (s *MinioService) GetFileInfo(objectKey string) (*minio.ObjectInfo, error) {
	ctx := context.Background()
	info, err := s.client.StatObject(ctx, s.bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}
	return &info, nil
}

// DeleteFile удаляет файл из MinIO
func (s *MinioService) DeleteFile(objectKey string) error {
	ctx := context.Background()
	err := s.client.RemoveObject(ctx, s.bucket, objectKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// FileExists проверяет существование файла
func (s *MinioService) FileExists(objectKey string) (bool, error) {
	ctx := context.Background()
	_, err := s.client.StatObject(ctx, s.bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetBucket возвращает имя бакета
func (s *MinioService) GetBucket() string {
	return s.bucket
}

// GetEndpoint возвращает endpoint
func (s *MinioService) GetEndpoint() string {
	return s.endpoint
}
