package supabase

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	storage_go "github.com/supabase-community/storage-go"
)

const (
	MaxImageUploadBytes int64 = 5 << 20  // 5 MB
	MaxWartaUploadBytes int64 = 20 << 20 // 20 MB
)

var ErrInvalidUpload = errors.New("invalid upload")

var allowedImageExtMIME = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

var allowedWartaExtMIME = map[string]string{
	".pdf":  "application/pdf",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

type Client struct {
	storage *storage_go.Client
	bucket  string
	baseURL string
}

func NewClient(url, key, bucket string) *Client {
	client := storage_go.NewClient(url, key, nil)
	return &Client{
		storage: client,
		bucket:  bucket,
		baseURL: url,
	}
}

// ValidateAndReadUpload validates extension, bounded size, and magic-byte MIME content type.
func ValidateAndReadUpload(file io.Reader, filename string, maxBytes int64, allowedExtMIME map[string]string, defaultExt string) ([]byte, string, string, error) {
	if file == nil {
		return nil, "", "", fmt.Errorf("%w: file is empty", ErrInvalidUpload)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" && defaultExt != "" {
		ext = strings.ToLower(defaultExt)
	}

	expectedMIME, ok := allowedExtMIME[ext]
	if !ok {
		return nil, "", "", fmt.Errorf("%w: unsupported file extension %q", ErrInvalidUpload, ext)
	}

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to read file: %w", err)
	}
	if len(data) == 0 {
		return nil, "", "", fmt.Errorf("%w: file is empty", ErrInvalidUpload)
	}
	if int64(len(data)) > maxBytes {
		return nil, "", "", fmt.Errorf("%w: file exceeds maximum allowed size of %d bytes", ErrInvalidUpload, maxBytes)
	}

	detected := strings.TrimSpace(strings.SplitN(http.DetectContentType(data), ";", 2)[0])
	if detected != expectedMIME {
		return nil, "", "", fmt.Errorf("%w: file content type %q does not match extension %q", ErrInvalidUpload, detected, ext)
	}

	return data, ext, expectedMIME, nil
}

func (c *Client) uploadBytes(filePath string, data []byte, contentType string) (string, error) {
	upsert := true
	_, err := c.storage.UploadFile(
		c.bucket,
		filePath,
		bytes.NewReader(data),
		storage_go.FileOptions{
			ContentType: &contentType,
			Upsert:      &upsert,
		},
	)
	if err != nil {
		return "", fmt.Errorf("upload to supabase failed: %w", err)
	}

	publicURL := fmt.Sprintf("%s/object/public/%s/%s",
		c.baseURL,
		c.bucket,
		filePath,
	)

	return publicURL, nil
}

// Member Avatar (Anggota Jemaat)
func (c *Client) UploadAvatar(file multipart.File, fileHeader *multipart.FileHeader, memberID uint) (string, error) {
	data, ext, contentType, err := ValidateAndReadUpload(file, fileHeader.Filename, MaxImageUploadBytes, allowedImageExtMIME, "")
	if err != nil {
		return "", err
	}

	fileName := fmt.Sprintf("%d_%d%s", memberID, time.Now().Unix(), ext)
	filePath := fmt.Sprintf("avatars/%s", fileName)
	return c.uploadBytes(filePath, data, contentType)
}

func (c *Client) DeleteFile(publicURL string) error {
	// Contoh publicURL:
	// https://xxxx.supabase.co/storage/v1/object/public/DevelopNC/avatars/42_123.jpg

	parts := strings.Split(publicURL, fmt.Sprintf("/%s/", c.bucket))
	if len(parts) < 2 {
		return fmt.Errorf("invalid file URL")
	}
	filePath := parts[1]

	// 🗑️ Hapus file dari Supabase Storage
	_, err := c.storage.RemoveFile(c.bucket, []string{filePath})
	if err != nil {
		return fmt.Errorf("failed to delete old file: %v", err)
	}

	return nil
}

// Upload Warta Jemaat
func (c *Client) UploadWartaJemaat(file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	data, ext, contentType, err := ValidateAndReadUpload(file, fileHeader.Filename, MaxWartaUploadBytes, allowedWartaExtMIME, ".pdf")
	if err != nil {
		return "", err
	}

	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	// Buat random suffix (pakai UnixNano biar unik)
	fileName := fmt.Sprintf("warta-%d-%02d-%d%s", year, month, time.Now().UnixNano(), ext)
	filePath := fmt.Sprintf("wartajemaat/%s", fileName)
	return c.uploadBytes(filePath, data, contentType)
}

// Upload Organization Photo
func (c *Client) UploadOrganizationPhoto(file multipart.File, fileHeader *multipart.FileHeader, orgID uint) (string, error) {
	data, ext, contentType, err := ValidateAndReadUpload(file, fileHeader.Filename, MaxImageUploadBytes, allowedImageExtMIME, "")
	if err != nil {
		return "", err
	}

	filePath := fmt.Sprintf("organization/%d_%d%s", orgID, time.Now().Unix(), ext)
	return c.uploadBytes(filePath, data, contentType)
}
