package transaction

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/config"
)

type Coordinates struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

type DetailRespVroom struct {
	Code       int64         `json:"code"`
	Summary    Summary       `json:"summary"`
	Unassigned []interface{} `json:"unassigned"`
	Routes     []Summary     `json:"routes"`
}

type Summary struct {
	Vehicle        *int64          `json:"vehicle,omitempty"`
	Cost           int64           `json:"cost"`
	Service        int64           `json:"service"`
	Duration       int64           `json:"duration"`
	Distance       int64           `json:"distance"`
	WaitingTime    int64           `json:"waiting_time"`
	Priority       int64           `json:"priority"`
	Steps          []Step          `json:"steps,omitempty"`
	Violations     []interface{}   `json:"violations"`
	Unassigned     *int64          `json:"unassigned,omitempty"`
	ComputingTimes *ComputingTimes `json:"computing_times,omitempty"`
}

type ComputingTimes struct {
	Loading int64 `json:"loading"`
	Solving int64 `json:"solving"`
}

type Step struct {
	Type        string        `json:"type"`
	Location    []float64     `json:"location"`
	Service     int64         `json:"service"`
	WaitingTime int64         `json:"waiting_time"`
	Arrival     int64         `json:"arrival"`
	Duration    int64         `json:"duration"`
	Violations  []interface{} `json:"violations"`
	ID          *int64        `json:"id,omitempty"`
	Job         *int64        `json:"job,omitempty"`
}

func GetDetailDeliveries(c *gin.Context, coordinates []Coordinates) (duration int, distance int, err error) {
	// Load environment variables
	config.Init()

	url := ""
	method := "POST"

	payload := strings.NewReader(`{
	  "vehicles": [
		  {
			  "id": 0,
			  "profile": "bike",
		  }
	  ],
	  "jobs": [
		  {
			  "id": 0,
			  "location": [
				  106.829535,
				  -6.473455
			  ]
		  },
		  {
			  "id": 1,
			  "location": [
				  106.804473,
				  -6.461065
			  ]
		  }
	  ]
  }`)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)

	if err != nil {
		fmt.Println(err)
		return
	}
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(body))
	var stringBody = string(body)

	var data DetailRespVroom
	if err := json.Unmarshal([]byte(stringBody), &data); err != nil {
		log.Println("Failed to read the data")
	}

	return int(data.Summary.Duration), int(data.Summary.Distance), nil

}
