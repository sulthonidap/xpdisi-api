package notification

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/config"
	"xpdisi.id/api/log"
)

func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func fixNumber(number string) string {
	if strings.HasPrefix(number, "0") {
		number = "62" + number[1:]
	} else if strings.HasPrefix(number, "62") {
		number = number
	} else if strings.HasPrefix(number, "8") {
		number = "62" + number
	} else if strings.HasPrefix(number, "+") {
		number = number
	} else {
		number = "62" + number
	}
	return number
}

func SendWhatsappNotification(msg string, target string, whatsappid string) error {
	fixNumber := fixNumber(target)
	config.Init()

	cfg := config.GetAll()
	url := cfg.Whatsapp.WaUrl + "/api/sendText"
	username := cfg.Whatsapp.WaUsername
	pass := cfg.Whatsapp.WaPassword
	session := "kirimobat"

	if whatsappid != "" {
		session = whatsappid
	}

	// Membentuk JSON payload
	payloadData := map[string]string{
		"session": session,
		"chatId":  fixNumber,
		"text":    msg,
	}
	log.Error(payloadData)
	payload, err := json.Marshal(payloadData)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return err
	}

	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		log.Error(err)
		fmt.Println("Error creating request:", err)
		return err
	}

	// Menambahkan header sesuai dengan konfigurasi
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", pass)
	req.Header.Set("User-Agent", username)

	// Mengirim permintaan HTTP
	res, err := client.Do(req)
	if err != nil {
		log.Error(err)
		fmt.Println("Error sending request:", err)
		return err
	}
	defer res.Body.Close()

	// Membaca respons dari server
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err)
		fmt.Println("Error reading response:", err)
		return err
	}

	fmt.Println("Response:", string(body))
	return nil
}

// func SendWhatsappNotification(msg string, target string, whatsappid string) error {
// 	// Load environment variables
// 	config.Init()

// 	cfg := config.GetAll()
// 	sender := cfg.Whatsapp.WaSender
// 	username := cfg.Whatsapp.WaUsername
// 	pass := cfg.Whatsapp.WaPassword

// 	if whatsappid != "" {
// 		sender = whatsappid
// 	}

// 	url := cfg.Whatsapp.WaUrl + "/send-message"
// 	method := "POST"

// 	payload := &bytes.Buffer{}
// 	writer := multipart.NewWriter(payload)
// 	_ = writer.WriteField("sender", sender)
// 	_ = writer.WriteField("number", target)
// 	_ = writer.WriteField("message", msg)
// 	err := writer.Close()
// 	if err != nil {
// 		fmt.Println(err)
// 		return err
// 	}

// 	client := &http.Client{}
// 	req, err := http.NewRequest(method, url, payload)

// 	if err != nil {
// 		fmt.Println(err)
// 		return err
// 	}
// 	req.Header.Add("Authorization", "Basic "+basicAuth(username, pass))
// 	req.Header.Set("Content-Type", writer.FormDataContentType())

// 	res, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err
// 	}
// 	defer res.Body.Close()

// 	body, err := ioutil.ReadAll(res.Body)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err
// 	}
// 	fmt.Println(string(body))

// 	return nil
// }

func SendHelloWhatsapp(c *gin.Context) {
	num := c.Param("number")
	SendWhatsappNotification("Hello World", num, "")
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Test sent."})
}
