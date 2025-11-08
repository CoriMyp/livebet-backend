package utils

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"github.com/andybalholm/brotli"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// RandomString generates a random string of specified length
func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	sb := strings.Builder{}
	sb.Grow(length)
	for i := 0; i < length; i++ {
		sb.WriteByte(charset[rand.Intn(len(charset))])
	}
	return sb.String()
}

// CustomSerializer handles custom JSON serialization
func CustomSerializer(v interface{}) (interface{}, error) {
	switch v := v.(type) {
	case time.Time:
		return v.Format(time.RFC3339), nil
	default:
		return nil, fmt.Errorf("type %T not serializable", v)
	}
}

// SolveCaptcha handles captcha solving using Capsolver service
func SolveCaptcha(captchaSolverKey string) (string, error) {
	if captchaSolverKey == "" {
		return "", fmt.Errorf("CAPSOLVER_KEY not configured")
	}

	payload := map[string]interface{}{
		"clientKey": captchaSolverKey,
		"task": map[string]interface{}{
			"type":       "ReCaptchaV2TaskProxyLess",
			"websiteURL": "https://www.pinnacle.com",
			"websiteKey": "6LdQsj0UAAAAAAuxOxGkO5EZdZIQDk_b8d6gK8e0",
			"anchor":     "тут очень длинный ключ",
			"reload":     "и тут шифр какой-то",
			"apiDomain":  "www.recaptcha.net",
		},
	}

	// Create task
	resp, err := postJSON("https://api.capsolver.com/createTask", payload)
	if err != nil {
		return "", fmt.Errorf("failed to create task: %w", err)
	}

	taskID, ok := resp["taskId"].(string)
	if !ok || taskID == "" {
		return "", fmt.Errorf("invalid task ID in response: %v", resp)
	}

	// Check task result
	for i := 0; i < 60; i++ {
		time.Sleep(1 * time.Second)

		checkPayload := map[string]interface{}{
			"clientKey": captchaSolverKey,
			"taskId":    taskID,
		}

		resp, err = postJSON("https://api.capsolver.com/getTaskResult", checkPayload)
		if err != nil {
			continue
		}

		status, _ := resp["status"].(string)
		if status == "ready" {
			if solution, ok := resp["solution"].(map[string]interface{}); ok {
				if token, ok := solution["gRecaptchaResponse"].(string); ok {
					return token, nil
				}
			}
			return "", fmt.Errorf("invalid solution format")
		}
	}

	return "", fmt.Errorf("captcha solving timed out")
}

// postJSON helper function for making JSON POST requests
func postJSON(url string, payload interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func GetResponseBody(response *http.Response) (*[]byte, error) {
	var reader io.Reader

	switch response.Header.Get("Content-Encoding") {
	case "gzip":
		var err error
		reader, err = gzip.NewReader(response.Body)
		if err != nil {
			return nil, err
		}
	case "br":
		reader = brotli.NewReader(response.Body)
	default:
		reader = response.Body
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	return &body, nil
}
