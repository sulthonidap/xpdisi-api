package integrator

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type getTokenIntegratorResponse struct {
	Token   string `json:"token"`
	Expired string `json:"expired"`
}

type externalAPIResponse struct {
	Code    int                        `json:"code"`
	Status  string                     `json:"status"`
	Message string                     `json:"message"`
	Data    getTokenIntegratorResponse `json:"data"`
}

func (u *Integrator) GetTokenIntegrator(c *gin.Context) {
	// Get credentials from form data
	clientID := c.Request.FormValue("kirimobat_client_id")
	clientSecret := c.Request.FormValue("kirimobat_client_secret")

	// If form data is empty, use hardcoded credentials as fallback
	if clientID == "" || clientSecret == "" {
		clientID = "pku$ruweng"
		clientSecret = "secret"
	}

	// Validate credentials (hardcoded for now)
	expectedClientID := "pku$ruweng"
	expectedClientSecret := "secret"

	if clientID != expectedClientID || clientSecret != expectedClientSecret {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"status":  "error",
			"message": "Client ID atau Client Secret salah",
		})
		return
	}

	// Hit ke API eksternal
	externalAPIURL := "https://rspkusruweng.morbis.id/dev/api/index.php"

	// Prepare form data for external API
	externalFormData := url.Values{}
	externalFormData.Set("kirimobat_client_id", clientID)
	externalFormData.Set("kirimobat_client_secret", clientSecret)

	// Create HTTP request
	req, err := http.NewRequest("POST", externalAPIURL, strings.NewReader(externalFormData.Encode()))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to create HTTP request",
		})
		return
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", "ci_session=qcq73k4430kpmmhiisjlb8ms67iefbpg")

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to connect to external API",
		})
		return
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to read response from external API",
		})
		return
	}

	// Parse response from external API
	var externalResp externalAPIResponse
	err = json.Unmarshal(responseBody, &externalResp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to parse response from external API",
		})
		return
	}

	// Check if external API returned success
	if externalResp.Code != 200 {
		c.JSON(externalResp.Code, gin.H{
			"code":    externalResp.Code,
			"status":  externalResp.Status,
			"message": externalResp.Message,
		})
		return
	}

	// Return the response from external API
	c.JSON(http.StatusOK, gin.H{
		"code":    externalResp.Code,
		"status":  externalResp.Status,
		"message": externalResp.Message,
		"data":    externalResp.Data,
	})
}
