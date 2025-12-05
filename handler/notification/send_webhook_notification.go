package notification

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"strconv"
)

func SendWebhookNotification(url string, idOrder int64, status string, msg string) error {
	method := "POST"
	payload := &bytes.Buffer{}

	writer := multipart.NewWriter(payload)
	_ = writer.WriteField("id", fmt.Sprintf("%d", idOrder))
	_ = writer.WriteField("status", status)
	_ = writer.WriteField("message", msg)
	err := writer.Close()
	if err != nil {
		fmt.Println(err)
		return err
	}
	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		fmt.Println(err)
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer res.Body.Close()
	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println(string(body))
	return nil
}

// func to test send webhook notification
func TestSendWebhookNotification(url string, idOrder string, status string, msg string) {
	// convert string to int64
	id, err := strconv.ParseInt(idOrder, 10, 64)
	if err != nil {
		fmt.Println(err)
		return
	}
	SendWebhookNotification(url, id, status, msg)
}
