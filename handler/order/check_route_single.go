package order

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/config"
)

type routeSingleForm struct {
	Jobs []struct {
		ID          int    `json:"id"`
		Description string `json:"description"`
		Lat         string `json:"lat"`
		Long        string `json:"long"`
	} `json:"jobs"`
}

type routeSingleResponse struct {
	Code   int `json:"code"`
	Routes []struct {
		Vehicle     int    `json:"vehicle"`
		Cost        int    `json:"cost"`
		Description string `json:"description"`
		Service     int    `json:"service"`
		Duration    int    `json:"duration"`
		WaitingTime int    `json:"waiting_time"`
		Priority    int    `json:"priority"`
		Distance    int    `json:"distance"`
		Steps       []struct {
			Type        string        `json:"type"`
			Location    []float64     `json:"location"`
			Service     int           `json:"service"`
			WaitingTime int           `json:"waiting_time"`
			Arrival     int           `json:"arrival"`
			Duration    int           `json:"duration"`
			Violations  []interface{} `json:"violations"`
			Distance    int           `json:"distance"`
			Description string        `json:"description,omitempty"`
			ID          int           `json:"id,omitempty"`
			Job         int           `json:"job,omitempty"`
		} `json:"steps"`
		Violations []interface{} `json:"violations"`
		Geometry   string        `json:"geometry"`
	} `json:"routes"`
}

func (u *Order) CheckRouteSingle(c *gin.Context) {
	var form routeSingleForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := handleCheckRouteSingle(form)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Get route successfully",
		"data": map[string]interface{}{
			"distance": result.Routes[0].Distance,
			"duration": result.Routes[0].Duration,
			"geometry": result.Routes[0].Geometry,
		},
	})
}

func handleCheckRouteSingle(form routeSingleForm) (routeSingleResponse, error) {

	// Load environment variables
	config.Init()

	cfg := config.GetAll()
	url := cfg.Vroom.VroomUrl
	method := "POST"

	// create payload http request
	payloadStr := fmt.Sprintf(`{
		"vehicles": [
			{
				"id": 1,
				"profile": "bike",
				"description": "%s",
				"start": [%s, %s]
			}
		],
		"jobs": [
			{
				"id": 2,
				"description": "%s",
				"location": [%s, %s]
			}
		],
		"options": {
			"g": true
		}
	}`, form.Jobs[0].Description, form.Jobs[0].Long, form.Jobs[0].Lat, form.Jobs[1].Description, form.Jobs[1].Long, form.Jobs[1].Lat)

	payload := strings.NewReader(payloadStr)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		fmt.Println("Error on request.\n", err)
		return routeSingleResponse{}, err
	}

	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error on response.\n", err)
		return routeSingleResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response body.\n", err)
		return routeSingleResponse{}, err
	}

	// json marshal parse response from body
	var response routeSingleResponse
	json.Unmarshal(body, &response)

	return response, nil
}
