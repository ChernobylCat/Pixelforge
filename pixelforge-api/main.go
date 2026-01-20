package main

import (
	"log"

	"pixelforge-api/handlers"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	// Initialize MinIO Client
	// In production, load these from environment variables
	endpoint := "localhost:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalln(err)
	}

	// Create Handler
	h := &handlers.FileHandler{
		MinioClient: minioClient,
		BucketName:  "pixelforge-images",
	}

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes
	e.POST("/upload", h.UploadSourceImage)
	
	e.GET("/", func(c echo.Context) error {
		return c.String(200, "PixelForge API is running")
	})

	// Start Server
	e.Logger.Fatal(e.Start(":8080"))
}
