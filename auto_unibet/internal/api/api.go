package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"livebets/analazer/pkg/cache"
	"livebets/auto_unibet/cmd/config"
	"livebets/auto_unibet/internal/entity"
	"livebets/auto_unibet/internal/tglogs"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"slices"
	"time"

	"golang.org/x/net/http2"
)

const (

	// iPhone 16 Pro - Safari : Class A,A
	userAgent     = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	secUserAgent  = `"Safari"; v="117", "Not)A;Brand"; v="8"`
	secPlatform   = `"iOS"`
	secUserMobile = "?1"

	// Windows - Yandex browser : Class M,M
	//userAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 YaBrowser/25.2.0.0 Safari/537.36"
	//secUserAgent  = `"Not A(Brand";v="8", "Chromium";v="132", "YaBrowser";v="25.2", "Yowser";v="2.5"`
	//secPlatform   = `"Windows"`
	//secUserMobile = "?0"

	// MacBook - Google Chrome
	// userAgent     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"
	// secUserAgent  = `"Not(A:Brand";v="99", "Google Chrome";v="133", "Chromium";v="133"`
	// secPlatform   = `"macOS"`
	// secUserMobile = "?0"

	acceptLanguage = "ru,en;q=0.9" // "en-US,en;q=0.9"
)

const (
	cookiesAddress        = "nl.unibetsports.be"
	cookiesFileName       = "cookies.txt"
	cookiesSetFileName    = "cookies.set.txt"
	placedMatchesFileName = "placed_matches.json"
)

type ApiUnibet struct {
	cfg                config.ApiUnibetConfig
	matchLimitsStorage cache.MemoryCacheInterface[int, int64]
	tempBlockedMatches cache.MemoryCacheInterface[int, time.Time]
	attemptsPlaceBet   cache.MemoryCacheInterface[int, int]
	placedMatches      []int64
	client             *http.Client
}

func NewApiUnibet(cfg config.ApiUnibetConfig) *ApiUnibet {
	transport := &http.Transport{}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			log.Printf("[ERROR] Неверный URL прокси: %v\n", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
			log.Println("[INFO] Transport proxy:", proxyURL.String())
		}
	}

	err := http2.ConfigureTransport(transport) // upgrade to HTTP2, while keeping http.Transport
	if err != nil {
		log.Fatalf("Cannot switch to HTTP2: %v", err)
	}

	jar, err := cookiejar.New(nil) // Add cookies storage
	placedMatches := []int64{}

	if err = loadPlacedMatches(&placedMatches); err != nil {
		log.Printf("Error loading placed matches: %v\n", err)
	}

	// Load cookies from file if exists
	if err = loadCookies(jar, cookiesFileName); err != nil {
		log.Printf("Error loading cookies.txt: %v\n", err)
	}

	// Load cookies from cookies.set.txt file if exists
	if err = loadCookies(jar, cookiesSetFileName); err != nil {
		log.Printf("Error loading cookies.set.txt: %v\n", err)
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   time.Second * time.Duration(cfg.Timeout),
		Jar:       jar,
	}

	return &ApiUnibet{
		cfg:                cfg,
		matchLimitsStorage: cache.NewMemoryCache[int, int64](),
		tempBlockedMatches: cache.NewMemoryCache[int, time.Time](),
		attemptsPlaceBet:   cache.NewMemoryCache[int, int](),
		client:             client,
		placedMatches:      placedMatches,
	}
}

func cookieUrl() *url.URL {
	return &url.URL{Scheme: "https", Host: cookiesAddress}
}

// loadPlacedMatches loading ids from a file
func loadPlacedMatches(placedMatches *[]int64) error {
	file, err := os.Open("placed_matches.json")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	var placedMatchesReaded []int64
	if err := json.Unmarshal(data, &placedMatchesReaded); err != nil {
		return err
	}

	*placedMatches = append(*placedMatches, placedMatchesReaded...)

	return nil
}

// SavePlacedMatches saving ids to a file
func (api *ApiUnibet) SavePlacedMatches() error {
	file, err := os.Create("placed_matches.json")
	if err != nil {
		return err
	}
	defer file.Close()

	json.NewEncoder(file).Encode(api.placedMatches)

	return nil
}

// loadCookies loads cookies from a file
func loadCookies(jar *cookiejar.Jar, fileName string) error {
	file, err := os.Open(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No file
		}
		return err
	}
	defer file.Close()

	// Читаем содержимое файла
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	// Если файл пуст, ничего не делаем
	if len(data) == 0 {
		return nil
	}

	cookieString := string(data)

	// Make dummy request
	req := http.Request{Header: make(map[string][]string)}
	req.Header.Set("Cookie", cookieString)

	cookies := req.Cookies()

	for i, cookie := range cookies {
		if cookie.Name == "sp" {
			cookies[i].Domain = "unibetsports.be"
		}

		if cookie.Name == "refresh_token" || cookie.Name == "device_id" {
			cookie.Path = "/login-api"
		}
	}

	jar.SetCookies(cookieUrl(), cookies)

	return nil
}

// SaveCookies saves cookies to a file
func (api *ApiUnibet) SaveCookies() error {
	file, err := os.Create(cookiesFileName)
	if err != nil {
		return err
	}
	defer file.Close()

	// Make dummy request
	req := http.Request{Header: make(map[string][]string)}

	cookiesUrl := cookieUrl()
	cookiesUrl.Path = "/login-api"
	cookies := api.client.Jar.Cookies(cookiesUrl)
	for _, cookie := range cookies {
		// fmt.Printf("Save cookie: %s=%s\n", cookie.Name, cookie.Value)
		req.AddCookie(cookie)
	}

	cookieString := req.Header.Get("Cookie")

	_, err = file.WriteString(cookieString)

	// Clear cookies.set.txt file
	file, err = os.Create(cookiesSetFileName)
	if err != nil {
		return err
	}
	defer file.Close()

	return err
}

func (api *ApiUnibet) Close() error {
	if err := api.SavePlacedMatches(); err != nil {
		return err
	}
	if err := api.SaveCookies(); err != nil {
		return err
	}
	return nil
}

func (api *ApiUnibet) CalcBet(pair entity.PairOutcome) (*entity.CalcBetResponse, error) {
	url := "http://localhost:7010/calc-bet"

	payload := map[string]interface{}{
		"userId": "1",
		"pair":   pair,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	response, err := http.Post(url, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	body, err := getResponseBody(response)
	if err != nil {
		return nil, err
	}

	var responseData entity.CalcBetResponse
	if err := json.Unmarshal(*body, &responseData); err != nil {
		return nil, err
	}

	return &responseData, nil
}

func (api *ApiUnibet) LogBetAccept(pair entity.PairOutcome, calculatedBet *entity.CalcBetResponse, sum float64, coef float64, time string) error {
	url := "http://localhost:7010/log-bet-accept"

	payload := map[string]interface{}{
		"pair":   pair,
		"bet":    calculatedBet,
		"sum":    sum,
		"coef":   coef,
		"time":   time,
		"userId": 1,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	response, err := http.Post(url, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return err
	}

	defer response.Body.Close()

	return nil
}

func (api *ApiUnibet) PlaceBet(request entity.ApiRequest) error {
	// Если матч заблокирован, то проверить насколько давно
	// если прошло достаточно времени, то разблокировать и продолжить проставление на исход
	if blockedWhen, ok := api.tempBlockedMatches.Read(int(request.EventID)); ok {
		if time.Since(blockedWhen) < time.Duration(api.cfg.BlockedTime)*time.Minute {
			return fmt.Errorf("matches blocked")
		}
		api.tempBlockedMatches.Delete(int(request.EventID))
	}

	// Если на матч уже была проставлена ставка, то не проставляем снова
	if slices.Contains(api.placedMatches, request.EventID) {
		return fmt.Errorf("on event %d bet already placed", request.EventID)
	}

	// Учитываем лимит на матч
	if limitStake, ok := api.matchLimitsStorage.Read(int(request.EventID)); ok {
		if limitStake < 20 {
			return fmt.Errorf("limitStake less than 20, so don't place bet")
		}
		request.Stake = limitStake
	}

	betType := "prematch"
	if request.IsLive {
		betType = "live"
	}

	payload := map[string]interface{}{
		"couponRows": []map[string]interface{}{
			{
				"index":     0,
				"odds":      int64(request.Odds * 1000),
				"outcomeId": request.OutcomeID,
				"type":      "SIMPLE",
			},
		},
		"allowOddsChange": "NO",
		"bets": []map[string]interface{}{
			{
				"couponRowIndexes": []int{0},
				"eachWay":          false,
				"stake":            request.Stake * 1000,
			},
		},
		"requestId": fmt.Sprintf("%d", time.Now().UnixNano()), // python: uuid.uuid4()
		"channel":   "WEB",
		"trackingData": map[string]interface{}{
			"hasTeaser":               false,
			"isBetBuilderCombination": false,
			"selectedOutcomes": []map[string]interface{}{
				{
					"id":                 request.OutcomeID,
					"outcomeId":          request.OutcomeID,
					"betofferId":         request.BetOfferID,
					"eventId":            request.EventID,
					"approvedOdds":       int64(request.Odds * 1000),
					"isLiveBetoffer":     betType == "live",
					"isPrematchBetoffer": betType == "prematch",
					"fromBetBuilder":     false,
					"oddsApproved":       true,
					"eachWayApproved":    true,
					"path":               request.Path,
					"criterion":          request.Criterion,
					"betOfferTags": []string{
						"MAIN",
					},
				},
			},
			"reward":               map[string]interface{}{},
			"isMultiBuilder":       false,
			"isPrePackCombination": false,
			"partnerSpecials":      []interface{}{},
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		api.cfg.ApiUrl,
		bytes.NewBuffer(payloadBytes),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	query := req.URL.Query()
	query.Add("lang", "fr_BE")
	query.Add("market", "BE")
	query.Add("client_id", "2")
	query.Add("channel_id", "1")
	req.URL.RawQuery = query.Encode()

	req.Header = http.Header{
		"Accept":          {"application/json, text/javascript, */*; q=0.01"},
		"Accept-Encoding": {"gzip, deflate, br, zstd"},
		"Accept-Language": {acceptLanguage},
		"Authorization":   {"Bearer " + api.cfg.Token},
		"Connection":      {"keep-alive"},
		"Content-Type":    {"application/json"},
		"Host":            {"cf-mt-auth-api.kambicdn.com"},
		"Origin":          {api.cfg.SportsUrl},
		"Priority":        {"u=1"},
		"Referer":         {api.cfg.SportsUrl + "/"},
		"Sec-Fetch-Dest":  {"empty"},
		"Sec-Fetch-Mode":  {"cors"},
		"Sec-Fetch-Site":  {"cross-site"},
		"TE":              {"trailers"},
		"User-Agent":      {userAgent},
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := getResponseBody(resp)
	if err != nil {
		return fmt.Errorf("failed to read body: %v", err)
	}

	var responseData map[string]interface{}
	if err := json.Unmarshal(*body, &responseData); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted:
		api.placedMatches = append(api.placedMatches, request.EventID)
		return nil
	case http.StatusUnauthorized:
		return fmt.Errorf("[FATAL] unauthorized\n\n%s", string(*body))
	default:
		if responseData["status"] == "LIMIT_FAIL" {
			if betErrors, ok := responseData["betErrors"].([]interface{}); ok {
				for _, betError := range betErrors {
					if errors, ok := betError.(map[string]interface{})["errors"].([]interface{}); ok {
						for _, error := range errors {
							if error.(map[string]interface{})["type"] == "STAKE_TOO_HIGH" {
								maxStake := int64(error.(map[string]interface{})["arguments"].([]interface{})[0].(map[string]interface{})["value"].(float64)) / 1000
								maxStake = (maxStake - (maxStake % 5))

								api.matchLimitsStorage.Write(int(request.EventID), maxStake)
								request.Stake = maxStake
								tglogs.LogToTG("[AutoService.Run] Stake too high, setting to: " + fmt.Sprintf("%d", maxStake))

								if request.Stake < 20 {
									return fmt.Errorf("maxStake less than 20, so don't place bet")
								}
								return api.PlaceBet(request)
							}
						}
					}
				}
			}
		}

		if generalErrors, ok := responseData["generalErrors"].([]interface{}); ok {
			for _, generalError := range generalErrors {
				errorType := generalError.(map[string]interface{})["type"].(string)
				switch errorType {
				case "NOT_ENOUGH_FUNDS":
					return fmt.Errorf("[FATAL] insufficient funds\n\n%s", string(*body))
				case "TECHNICAL_ERROR":
					return fmt.Errorf("[FATAL] technical error\n\n%s", string(*body))
				case "ACCOUNT_BLOCKED":
					return fmt.Errorf("[FATAL] account blocked\n\n%s", string(*body))
				}
			}
		}

		if attemptsCount, ok := api.attemptsPlaceBet.Read(int(request.EventID)); ok {
			api.attemptsPlaceBet.Write(int(request.EventID), attemptsCount+1)

			if attemptsCount+1 >= 3 {
				api.attemptsPlaceBet.Delete(int(request.EventID))
				api.tempBlockedMatches.Write(int(request.EventID), time.Now())
			}
		} else {
			api.attemptsPlaceBet.Write(int(request.EventID), 1)
		}

		time.Sleep(time.Second * 5)
		return fmt.Errorf("failed to place bet: %s", string(*body))
	}
}

func (api *ApiUnibet) RefreshCookies() error {
	refreshUrl, _ := url.Parse(api.cfg.SportsUrl)
	refreshUrl.Path = "login-api/refreshToken"

	reqBody := []byte("{\"oauthClientId\":\"unibet_webapp\"}")

	req, err := http.NewRequest(http.MethodPost, refreshUrl.String(), bytes.NewReader(reqBody))
	if err != nil {
		return err
	}

	req.Header = http.Header{
		"Accept":             {"application/json"},
		"Accept-Encoding":    {"gzip, deflate, br, zstd"},
		"Accept-Language":    {acceptLanguage},
		"Content-Type":       {"application/json"},
		"Content-Length":     {fmt.Sprintf("%d", len(reqBody))},
		"Origin":             {api.cfg.SportsUrl},
		"Priority":           {"u=1, i"},
		"Referer":            {api.cfg.SportsUrl + "/betting/sports/home"},
		"Sec-Ch-Ua":          {secUserAgent},
		"Sec-Ch-Ua-Mobile":   {secUserMobile},
		"Sec-Ch-Ua-Platform": {secPlatform},
		"Sec-Fetch-Dest":     {"empty"},
		"Sec-Fetch-Mode":     {"cors"},
		"Sec-Fetch-Site":     {"same-origin"},
		"User-Agent":         {userAgent},
	}

	// Set cookie from previous response
	cookiesUrl := cookieUrl()
	cookiesUrl.Path = "/login-api"
	cookies := api.client.Jar.Cookies(cookiesUrl)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status: %s", resp.Status)
	}

	return nil
}

func (api *ApiUnibet) RefreshAuthToken() (*entity.LoginData, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		api.cfg.TokenUrl,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	query := req.URL.Query()
	query.Add("_", fmt.Sprintf("%d", time.Now().UnixNano()))
	query.Add("useRealMoney", "true")
	query.Add("brand", "unibet")
	query.Add("jurisdiction", "BE")
	query.Add("locale", "nl_BE")
	query.Add("currency", "EUR")
	query.Add("deviceGroup", "desktop")
	query.Add("clientId", "polopoly_desktop")
	query.Add("deviceOs", "")
	query.Add("marketLocale", "nl_BE")
	query.Add("loadHTML5client", "true")
	query.Add("enablePoolBetting", "false")
	req.URL.RawQuery = query.Encode()

	req.Header = http.Header{
		"Accept":             {"*/*"},
		"Accept-Encoding":    {"gzip, deflate, br, zstd"},
		"Accept-Language":    {acceptLanguage},
		"Priority":           {"u=1, i"},
		"Referer":            {api.cfg.SportsUrl + "/"},
		"Sec-GPC":            {"1"},
		"Connection":         {"keep-alive"},
		"Sec-Ch-Ua":          {secUserAgent},
		"Sec-Ch-Ua-Mobile":   {secUserMobile},
		"Sec-Ch-Ua-Platform": {secPlatform},
		"Sec-Fetch-Dest":     {"empty"},
		"Sec-Fetch-Mode":     {"cors"},
		"Sec-Fetch-Site":     {"same-origin"},
		"TE":                 {"trailers"},
		"User-Agent":         {userAgent},
	}

	// Set cookie from previous response
	cookiesUrl := cookieUrl()
	cookiesUrl.Path = "/login-api"
	cookies := api.client.Jar.Cookies(cookiesUrl)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed (%s): %s", resp.Status, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status: %s", resp.Status)
	}

	body, err := getResponseBody(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %v", err)
	}

	var loginData entity.LoginData
	if err := json.Unmarshal(*body, &loginData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	return &loginData, nil
}

func (api *ApiUnibet) RefreshToken(loginData *entity.LoginData) error {
	payload := map[string]interface{}{
		"punterId":         loginData.PlayerId,
		"ticket":           loginData.AuthToken,
		"requestStreaming": true,
		"channel":          "WEB",
		"market":           "BE",
		"sessionAttributes": map[string]interface{}{
			"fingerprintHash": "b361620f2b1180e7a725c3b540a257be",
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		api.cfg.LoginUrl,
		bytes.NewBuffer(payloadBytes),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	query := req.URL.Query()
	query.Add("market", "BE")
	query.Add("lang", "nl_BE")
	query.Add("channel_id", "1")
	query.Add("client_id", "2")
	query.Add("settings", "true")
	req.URL.RawQuery = query.Encode()

	req.Header = http.Header{
		"Accept":             {"*/*"},
		"Accept-Encoding":    {"gzip, deflate, br, zstd"},
		"Accept-Language":    {acceptLanguage},
		"Content-Type":       {"application/json"},
		"Priority":           {"u=1, i"},
		"Origin":             {api.cfg.SportsUrl},
		"Referer":            {api.cfg.SportsUrl + "/"},
		"Sec-GPC":            {"1"},
		"Connection":         {"keep-alive"},
		"Sec-Ch-Ua":          {secUserAgent},
		"Sec-Ch-Ua-Mobile":   {secUserMobile},
		"Sec-Ch-Ua-Platform": {secPlatform},
		"Sec-Fetch-Dest":     {"empty"},
		"Sec-Fetch-Mode":     {"cors"},
		"Sec-Fetch-Site":     {"same-origin"},
		"TE":                 {"trailers"},
		"User-Agent":         {userAgent},
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed (%s): %s", resp.Status, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status: %s", resp.Status)
	}

	body, err := getResponseBody(resp)
	if err != nil {
		return fmt.Errorf("failed to read body: %v", err)
	}

	var bearerToken entity.BearerToken
	if err := json.Unmarshal(*body, &bearerToken); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if bearerToken.Token == "" {
		return fmt.Errorf("empty token in response: %s", string(*body))
	}

	fmt.Printf("New token set: %s\n", bearerToken.Token)
	tglogs.LogToTG("[AutoService] New token set: " + bearerToken.Token)

	api.cfg.Token = bearerToken.Token

	return nil
}

func getResponseBody(response *http.Response) (*[]byte, error) {
	var reader io.Reader
	var err error

	switch response.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(response.Body)
		if err != nil {
			return nil, err
		}
	//case "br":
	//	reader = brotli.NewReader(response.Body)
	//case "zstd":
	//	reader, err = zstd.NewReader(response.Body)
	//	if err != nil {
	//		return nil, err
	//	}
	default:
		reader = response.Body
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	return &body, nil
}
