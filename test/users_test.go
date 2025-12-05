package test

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	log "xpdisi.id/api/log"

	"github.com/stretchr/testify/assert"
	"xpdisi.id/api/config"
	"xpdisi.id/api/routes"
)

func TestAdd(t *testing.T) {
	var err error
	db, err := initDB(testDBConn)
	assert.Equal(t, err, nil)
	err = initSeed(db)
	assert.Equal(t, err, nil)

	redisClient, err := initRedis(testRedisConn)
	assert.Equal(t, err, nil)

	config.GetAll()

	r := routes.SetupRouter(redisClient, db)

	// Auth
	payloadBytes := []byte(`{"username":"admin@xpdisi.id","password":"admin","captchaResponse":null}`)
	log.Info(string(payloadBytes))
	req, err := http.NewRequest("POST", "/user/login", bytes.NewBuffer(payloadBytes))
	assert.Equal(t, err, nil)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)
	responseData, err := ioutil.ReadAll(response.Body)
	assert.Equal(t, err, nil)
	assert.Equal(t, http.StatusOK, response.Code)
	var token TokenResponse
	err = json.Unmarshal(responseData, &token)
	assert.Equal(t, err, nil)

	req, err = http.NewRequest("GET", "/users", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.Token)
	assert.Equal(t, err, nil)
	response = httptest.NewRecorder()
	r.ServeHTTP(response, req)

	responseData, err = ioutil.ReadAll(response.Body)
	assert.Equal(t, err, nil)
	log.Info(string(responseData))
	assert.Equal(t, http.StatusOK, response.Code)
}
