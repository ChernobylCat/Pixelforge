package handlers

import (
	"context"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go/v7"
)

type FileHandler struct {
	MinioClient *minio.Client
	BucketName  string
}

// UploadSourceImage streams the upload directly to Object Storage
func (h *FileHandler) UploadSourceImage(c echo.Context) error {
	// 1. Get the multipart reader, do NOT parse the whole form
	// This prevents Echo from reading the whole 50MB into memory
	mr, err := c.Request().MultipartReader()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid multipart request")
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Error reading part")
		}

		// Only handle the "file" part
		if part.FormName() == "file" {
			contentType := part.Header.Get("Content-Type")
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			
			// 2. Stream to MinIO
			// Use PutObject taking the part (io.Reader) directly.
			fileName := part.FileName()
			if fileName == "" {
				fileName = "uploaded-image" // Fallback
			}

			uploadInfo, err := h.MinioClient.PutObject(
				context.Background(),
				h.BucketName,
				fileName,
				part, // implements io.Reader
				-1,   // size unknown, works for stream
				minio.PutObjectOptions{ContentType: contentType},
			)
			if err != nil {
				// Log error in real app
				return echo.NewHTTPError(http.StatusInternalServerError, "Storage upload failed: " + err.Error())
			}

			return c.JSON(http.StatusOK, map[string]string{
				"message": "File uploaded successfully",
				"url":     uploadInfo.Location,
				"key":     uploadInfo.Key,
				"bucket":  uploadInfo.Bucket,
			})
		}
	}
	return echo.NewHTTPError(http.StatusBadRequest, "No file field found in request")
}
