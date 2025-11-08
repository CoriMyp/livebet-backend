package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"livebets/parse_pinnacle_our/cmd/config"
	"livebets/parse_pinnacle_our/internal/utils"
	"net/http"
	"sync"
	"time"
)

type User struct {
	email    string
	password string
	client   *http.Client
	userData map[string]interface{}
	deviceID string

	captchaSolverKey string

	loginLock sync.Mutex

	logger *zerolog.Logger
}

const (
	acceptLanguage = "en-US,en;q=0.9"

	// iPhone 16 Pro - Safari : Class A,A
	userAgent     = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	secUserAgent  = `"Safari"; v="117", "Not(A;Brand"; v="8"`
	secPlatform   = `"iOS"`
	secUserMobile = "?1"
)

var (
	//userAgents = map[string]string{
	//	"Windows": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	//	"macOS":   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	//	"Linux":   "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	//}
	ErrUserAuth = errors.New("user authentication error")

	defaultHeaders = map[string]string{
		"Accept":             "application/json",
		"Accept-Encoding":    "gzip, deflate, br, zstd",
		"Accept-Language":    acceptLanguage,
		"Content-Type":       "application/json",
		"Origin":             "https://www.pinnacle.com",
		"Priority":           "u=1, i",
		"Referer":            "https://www.pinnacle.com/",
		"Sec-Ch-Ua":          secUserAgent,
		"Sec-Ch-Ua-Mobile":   secUserMobile,
		"Sec-Ch-Ua-Platform": secPlatform,
		"Sec-Fetch-Dest":     "empty",
		"Sec-Fetch-Mode":     "cors",
		"Sec-Fetch-Site":     "same-site",
		"User-Agent":         userAgent,
		"X-Api-Key":          "CmX2KcMrXuFmNg6YFbmTxE0y9CIrOi0R",
	}
)

const (
	deviceURL   = "https://guest.api.arcadia.pinnacle.com/0.1/devices"
	loginURL    = "https://guest.api.arcadia.pinnacle.com/0.1/sessions"
	checkURL    = "https://api.arcadia.pinnacle.com/0.1/sessions/%s"
	maxAttempts = 3
)

func New(cfg config.UserConfig, client *http.Client, logger *zerolog.Logger) *User {
	user := &User{
		email:            cfg.Email,
		password:         cfg.Password,
		captchaSolverKey: cfg.CaptchaSolverKey,
		client:           client,
		logger:           logger,
	}

	//err := user.Login()
	//if err != nil {
	//	return nil, err
	//}
	//
	return user
}

func (u *User) createDeviceID() error {
	deviceUUID := uuid.New().String()
	jsonData := map[string]interface{}{
		"clientVersion":  "8.1.80-rel",
		"country":        "KG",
		"language":       "en-US",
		"osName":         secPlatform, //strings.ReplaceAll(secPlatform, `"`, ""),
		"osVersion":      "x86_64",
		"tzOffset":       21600,
		"uuid":           deviceUUID,
		"browserName":    "Safari",
		"browserVersion": "117",
	}

	headers := defaultHeaders // u.baseHeaders()
	headers["x-device-uuid"] = deviceUUID

	resp, err := u.makeRequest(http.MethodPost, deviceURL, headers, jsonData)
	if err != nil {
		return fmt.Errorf("%w: create device error: %v", ErrUserAuth, err)
	}
	_ = resp

	u.deviceID = deviceUUID
	return nil
}

func (u *User) Login() error {
	u.logger.Info().Msg("Try to login as user on pinnacle.com . . .")
	start := time.Now()

	u.loginLock.Lock()
	defer u.loginLock.Unlock()

	// Clear existing data
	u.userData = nil

	// Create device ID if not exists
	if u.deviceID == "" {
		if err := u.createDeviceID(); err != nil {
			return err
		}
	}

	// Solve captcha
	captchaToken, err := utils.SolveCaptcha(u.captchaSolverKey)
	if err != nil {
		return fmt.Errorf("%w: captcha solving failed: %v", ErrUserAuth, err)
	}

	// Prepare login data
	jsonData := map[string]interface{}{
		"username":     u.email,
		"password":     u.password,
		"captchaToken": fmt.Sprintf("v2:%s", captchaToken),
		"trustCode":    "",
		"geolocation":  "",
		"queryFields":  "",
	}

	headers := defaultHeaders
	headers["x-device-uuid"] = u.deviceID

	resp, err := u.makeRequest(http.MethodPost, loginURL, headers, jsonData)
	if err != nil {
		return fmt.Errorf("%w: login error: %v", ErrUserAuth, err)
	}

	u.userData = resp

	u.logger.Info().Msgf("Successfully login as user on pinnacle.com. Elapsed: %v", time.Since(start))

	return nil
}

func (u *User) GetUserData(loginAgain bool) (map[string]interface{}, error) {
	if u.userData == nil {
		if err := u.Login(); err != nil {
			return nil, err
		}
		return u.userData, nil
	}

	if loginAgain && !u.CheckAuthentication() {
		if err := u.Login(); err != nil {
			return nil, err
		}
	}

	return u.userData, nil
}

func (u *User) CheckAuthentication() bool {
	if u.userData == nil {
		return false
	}

	token, ok := u.userData["token"].(string)
	if !ok || token == "" {
		return false
	}

	headers := defaultHeaders
	headers["x-device-uuid"] = u.deviceID
	headers["x-session"] = token

	_, err := u.makeRequest(http.MethodPut, fmt.Sprintf(checkURL, token), headers, nil)
	return err == nil
}

func (u *User) GetHeaders(loginAgain bool) (map[string]string, error) {
	userData, err := u.GetUserData(loginAgain)
	if err != nil {
		return nil, err
	}

	token, ok := userData["token"].(string)
	if !ok {
		return nil, fmt.Errorf("%w: invalid token in user data", ErrUserAuth)
	}

	headers := defaultHeaders
	headers["x-device-uuid"] = u.deviceID
	headers["x-session"] = token

	return headers, nil
}

func (u *User) makeRequest(method, url string, headers map[string]string, data interface{}) (map[string]interface{}, error) {
	var reqBody []byte
	var err error

	if data != nil {
		reqBody, err = json.Marshal(data)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	body, err := utils.GetResponseBody(resp)
	if err != nil {
		return nil, err
	}
	bodyStr := string(*body)
	_ = bodyStr

	var result map[string]interface{}
	if err := json.Unmarshal(*body, &result); err != nil {
		return nil, err
	}

	return result, nil
}
