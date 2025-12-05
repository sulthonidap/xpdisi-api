package storage

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/growthbook"
)

// SaveFile in local storage
func SaveLocalStorage(c *gin.Context) {
	addr := getEnv("URL_STORAGE", "https://xpdisi.id/")

	// Use growthbook to control how many memory being allocated for file parsing
	// Default is 32MB
	gb := growthbook.NewGrowthBook(growthbook.GBFeatures, "")
	parseMultiForm := gb.Feature("request-parse-multipart-form").GetValueWithDefault(32.0).(float64)
	c.Request.ParseMultipartForm(int64(parseMultiForm) << 20) // 32MB
	defer c.Request.MultipartForm.RemoveAll()

	file, _ := c.FormFile("file")
	body, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File must be provided"})
		return
	}
	defer body.Close()

	currentTime := time.Now()
	datePath := currentTime.Format("2006/01/02")
	objectKeyPrefix := strconv.FormatInt(time.Now().Unix(), 10)
	filename := objectKeyPrefix + "-" + url.QueryEscape(file.Filename)

	dir, err := os.Getwd()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	usedPath := "storage/" + datePath
	errMkdir := os.MkdirAll(dir+"/"+usedPath, os.ModePerm)
	if errMkdir != nil {
		log.Println("errmkdir: " + errMkdir.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMkdir.Error()})
		return
	}

	fileLocation := filepath.Join(dir, usedPath, filename)
	targetFile, err := os.OpenFile(fileLocation, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer targetFile.Close()
	if _, err := io.Copy(targetFile, body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]string{"filename": addr + usedPath + "/" + filename},
	})
}

// SaveFile in local storage
func SaveByteToLocalStorage(c *gin.Context) {
	addr := getEnv("URL_STORAGE", "https://xpdisi.id/")

	// Use growthbook to control how many memory being allocated for file parsing
	// Default is 32MB
	gb := growthbook.NewGrowthBook(growthbook.GBFeatures, "")
	parseMultiForm := gb.Feature("request-parse-multipart-form").GetValueWithDefault(32.0).(float64)
	c.Request.ParseMultipartForm(int64(parseMultiForm) << 20) // 32MB
	defer c.Request.MultipartForm.RemoveAll()

	fileF := c.Request.FormValue("file")
	fileByte := []byte(fileF)
	body := bytes.NewReader(fileByte)

	currentTime := time.Now()
	datePath := currentTime.Format("2006/01/02")
	objectKeyPrefix := strconv.FormatInt(time.Now().Unix(), 10)
	filename := objectKeyPrefix + ".jpg"

	dir, err := os.Getwd()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	usedPath := "storage/" + datePath
	errMkdir := os.MkdirAll(dir+"/"+usedPath, os.ModePerm)
	if errMkdir != nil {
		log.Println("errmkdir: " + errMkdir.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMkdir.Error()})
		return
	}

	fileLocation := filepath.Join(dir, usedPath, filename)
	targetFile, err := os.OpenFile(fileLocation, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer targetFile.Close()
	if _, err := io.Copy(targetFile, body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": map[string]string{"filename": addr + usedPath + "/" + filename},
	})
}
