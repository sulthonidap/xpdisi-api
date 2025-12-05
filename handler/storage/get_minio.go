package storage

import (
	"context"
	"io"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// GetFile from local storage
func GetMinioStorage(c *gin.Context) {
	year := c.Param("year")
	month := c.Param("month")
	date := c.Param("date")
	objectKey := c.Param("objectKey")

	// Prepare storage instance
	endpoint := getEnv("STORAGE_ENDPOINT", "")
	accessKeyID := getEnv("STORAGE_ACCESS", "")
	secretAccessKey := getEnv("STORAGE_SECRET", "")
	bucketName := getEnv("STORAGE_BUCKET_NAME", "")

	// Initialize minio client object.
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		// Secure: useSSL,
	})
	if err != nil {
		log.Error("Errornya ini")
		log.Error(err)
		return
	}
	filePath := year + "/" + month + "/" + date + "/" + objectKey

	object, err := minioClient.GetObject(
		context.Background(),
		bucketName,
		filePath,
		minio.GetObjectOptions{})

	if err != nil {
		log.Error(err)
		return
	}

	buff, buffErr := io.ReadAll(object)
	if buffErr != nil {
		log.Error(buffErr)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Finish
	c.Data(http.StatusOK, http.DetectContentType(buff), buff)
}
