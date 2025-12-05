package storage

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"xpdisi.id/api/growthbook"
)

// SaveFile in local storage
func SaveMinioStorage(c *gin.Context) {
	addr := getEnv("URL_STORAGE", "https://xpdisi.id/")

	// Prepare storage instance
	endpoint := getEnv("STORAGE_ENDPOINT", "")
	accessKeyID := getEnv("STORAGE_ACCESS", "")
	secretAccessKey := getEnv("STORAGE_SECRET", "")
	bucketName := getEnv("STORAGE_BUCKET_NAME", "")
	// useSSL := true

	// Initialize minio client object.
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		// Secure: useSSL,
	})
	if err != nil {
		log.Error(err)
		return
	}

	// Use growthbook to control how many memory being allocated for file parsing
	// Default is 32MB
	gb := growthbook.NewGrowthBook(growthbook.GBFeatures, "")
	parseMultiForm := gb.EvalFeature("request-parse-multipart-form").GetValueWithDefault(32.0).(float64)
	c.Request.ParseMultipartForm(int64(parseMultiForm) << 20) // 32MB
	defer c.Request.MultipartForm.RemoveAll()

	file, _ := c.FormFile("file")
	src, _ := file.Open()
	log.Info(file.Size)
	defer src.Close()

	// Upload to storage
	currentTime := time.Now()
	datePath := currentTime.Format("2006/01/02")
	objectKeyPrefix := strconv.FormatInt(time.Now().Unix(), 10)
	fileName := datePath + "/" + objectKeyPrefix + "-" + url.QueryEscape(file.Filename)
	uploadInfo, err := minioClient.PutObject(
		context.Background(),
		bucketName,
		fileName,
		src,
		file.Size,
		minio.PutObjectOptions{ContentType: file.Header.Get("Content-Type")})

	if err != nil {
		log.Info(uploadInfo)
		log.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    map[string]string{"filename": addr + "get/" + fileName},
		"message": uploadInfo,
	})
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
