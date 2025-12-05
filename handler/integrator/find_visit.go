package integrator

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type findVisitResponse struct {
	Code    int         `json:"code"`
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type getTokenResponse struct {
	Token   string `json:"token"`
	Expired string `json:"expired"`
}

type tokenAPIResponse struct {
	Code    int              `json:"code"`
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    getTokenResponse `json:"data"`
}

func (u *Integrator) FindVisit(c *gin.Context) {
	// Get token by calling GetTokenIntegrator first
	token, err := u.getTokenFromExternalAPI()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to get token: " + err.Error(),
		})
		return
	}

	// Read multi params
	norm := strings.TrimSpace(c.Query("norm"))
	nik := strings.TrimSpace(c.Query("nik"))
	visitID := strings.TrimSpace(c.Query("visit_id"))

	// Backward compatibility: allow type/value
	if norm == "" && nik == "" && visitID == "" {
		searchType := c.Query("type")
		searchValue := c.Query("value")
		switch searchType {
		case "norm":
			norm = searchValue
		case "nik":
			nik = searchValue
		case "visit_id":
			visitID = searchValue
		}
	}

	if norm == "" && nik == "" && visitID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"status":  "error",
			"message": "Provide at least one of: norm, nik, visit_id (or type/value)",
		})
		return
	}

	type result struct {
		key  string
		data interface{}
		err  error
	}

	ch := make(chan result, 3)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 30 * time.Second}

	fetch := func(key, url string) {
		defer wg.Done()
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			ch <- result{key: key, data: nil, err: err}
			return
		}
		req.Header.Set("X-Kirimobat-Token", token)
		req.Header.Set("Cookie", "ci_session=1ktfcdtcphpjer7cjj83eu1trrna4s9d")

		resp, err := client.Do(req)
		if err != nil {
			ch <- result{key: key, data: nil, err: err}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			ch <- result{key: key, data: nil, err: err}
			return
		}
		var ext findVisitResponse
		if err := json.Unmarshal(body, &ext); err != nil {
			ch <- result{key: key, data: nil, err: err}
			return
		}
		if ext.Code != 200 {
			ch <- result{key: key, data: nil, err: fmt.Errorf(ext.Message)}
			return
		}
		ch <- result{key: key, data: ext.Data, err: nil}
	}

	if norm != "" {
		wg.Add(1)
		go fetch("norm", "https://rspkusruweng.morbis.id/dev/api/index.php/kirimobat/visit/bynorm/"+norm)
	}
	if nik != "" {
		wg.Add(1)
		go fetch("nik", "https://rspkusruweng.morbis.id/dev/api/index.php/kirimobat/visit/bynik/"+nik)
	}
	if visitID != "" {
		wg.Add(1)
		go fetch("visit_id", "https://rspkusruweng.morbis.id/dev/api/index.php/kirimobat/visit/bynovisit/"+visitID)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	responseData := map[string]interface{}{"norm": nil, "nik": nil, "visit_id": nil}
	hasAnySuccess := false
	for r := range ch {
		if r.err == nil && r.data != nil {
			responseData[r.key] = r.data
			hasAnySuccess = true
		} else {
			// keep nil on errors/no data
		}
	}

	if !hasAnySuccess {
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"status":  "success",
			"message": "No data found",
			"data":    responseData,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"status":  "success",
		"message": "OK",
		"data":    responseData,
	})
}

// getTokenFromExternalAPI gets token from external API
func (u *Integrator) getTokenFromExternalAPI() (string, error) {
	// Hardcoded credentials
	clientID := "pku$ruweng"
	clientSecret := "secret"

	// Hit ke API eksternal untuk mendapatkan token
	externalAPIURL := "https://rspkusruweng.morbis.id/dev/api/index.php/kirimobat/token"

	// Prepare form data for external API
	externalFormData := url.Values{}
	externalFormData.Set("kirimobat_client_id", clientID)
	externalFormData.Set("kirimobat_client_secret", clientSecret)

	// Create HTTP request
	req, err := http.NewRequest("POST", externalAPIURL, strings.NewReader(externalFormData.Encode()))
	if err != nil {
		return "", err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", "ci_session=qcq73k4430kpmmhiisjlb8ms67iefbpg")

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Parse response from external API
	var tokenResp tokenAPIResponse
	err = json.Unmarshal(responseBody, &tokenResp)
	if err != nil {
		return "", err
	}

	// Check if external API returned success
	if tokenResp.Code != 200 {
		return "", fmt.Errorf("external API returned error: %s", tokenResp.Message)
	}

	return tokenResp.Data.Token, nil
}

// SendIntegrator sends delivery data to external API and updates order
func (u *Integrator) SendIntegrator(c *gin.Context) {
	// Get token by calling getTokenFromExternalAPI first
	token, err := u.getTokenFromExternalAPI()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to get token: " + err.Error(),
		})
		return
	}

	// Get delivery_no and no_visit from form data
	deliveryNo := strings.TrimSpace(c.PostForm("delivery_no"))
	noVisit := strings.TrimSpace(c.PostForm("no_visit"))

	// Validate required fields
	if deliveryNo == "" || noVisit == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"status":  "error",
			"message": "delivery_no and no_visit are required",
		})
		return
	}

	// Parse delivery_no to uint (delivery_no is actually order.ID from UI)
	var orderID uint
	if _, err := fmt.Sscanf(deliveryNo, "%d", &orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"status":  "error",
			"message": "Invalid delivery_no format",
		})
		return
	}

	// Check if order exists
	var order database.Order
	if err := u.db.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    http.StatusNotFound,
			"status":  "error",
			"message": "Order not found",
		})
		return
	}

	// Prepare form data for external API
	formData := url.Values{}
	formData.Set("delivery_no", deliveryNo)
	formData.Set("no_visit", noVisit)

	// Create HTTP request
	externalAPIURL := "https://rspkusruweng.morbis.id/dev/api/index.php/kirimobat/delivery"
	req, err := http.NewRequest("POST", externalAPIURL, strings.NewReader(formData.Encode()))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to create request: " + err.Error(),
		})
		return
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Kirimobat-Token", token)
	req.Header.Set("Cookie", "ci_session=rkd6m92g3dv9jhu6f9piig7nttmt1tfu")

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to send request: " + err.Error(),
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
			"message": "Failed to read response: " + err.Error(),
		})
		return
	}

	// Parse response from external API
	var apiResp findVisitResponse
	err = json.Unmarshal(responseBody, &apiResp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"status":  "error",
			"message": "Failed to parse response: " + err.Error(),
		})
		return
	}

	// Check if external API returned success
	if apiResp.Code != 200 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    apiResp.Code,
			"status":  "error",
			"message": apiResp.Message,
			"data":    apiResp.Data,
		})
		return
	}

	// Update order with delivery_no and no_visit
	order.DeliveryNo = deliveryNo
	order.NoVisit = noVisit
	if err := u.db.Save(&order).Error; err != nil {
		// Log the error but don't fail the request since external API was successful
		fmt.Printf("Warning: Failed to update order %d: %v\n", orderID, err)
	}

	// Return success response
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"status":  "success",
		"message": "Delivery data sent successfully and order updated",
		"data": gin.H{
			"external_response": apiResp.Data,
			"order_id":          orderID,
			"delivery_no":       deliveryNo,
			"no_visit":          noVisit,
		},
	})
}
