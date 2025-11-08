package api

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/andybalholm/brotli"
	"io"
	"livebets/parse_ladbrokes/cmd/config"
	"livebets/parse_ladbrokes/internal/entity"
	"livebets/shared"
	"log"
	"net/http"
	"net/url"
	"time"
)

type API struct {
	cfg    config.APIConfig
	client *http.Client
}

func New(cfg config.APIConfig) *API {
	transport := &http.Transport{}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			fmt.Printf("[ERROR] Неверный URL прокси: %v\n", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   time.Second * time.Duration(cfg.Timeout),
	}

	return &API{
		cfg:    cfg,
		client: client,
	}
}

func (api *API) GetAllLiveEvents() ([]entity.SportItem, error) {
	start := time.Now()

	req, err := http.NewRequest(
		http.MethodGet,
		api.cfg.Url+api.cfg.Live.EventsUrl,
		nil)

	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"User-Agent":           {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"},
		"Accept":               {"application/json, text/plain, */*"},
		"Accept-Encoding":      {"gzip, deflate, br, zstd"},
		"Accept-Language":      {"en;q=0.9"},
		"Priority":             {"u=1, i"},
		"Referer":              {"https://www.ladbrokes.be/en/sports-live/"},
		"Sec-Fetch-Dest":       {"empty"},
		"Sec-Fetch-Mode":       {"cors"},
		"Sec-Fetch-Site":       {"same-origin"},
		"X-Eb-Accept-Language": {"en_BE"},
		"X-Eb-Marketid":        {"5"},
		"X-Eb-Platformid":      {"1"},
	}

	query := req.URL.Query()
	query.Add("prematch", "0")
	query.Add("live", "1")
	req.URL.RawQuery = query.Encode()

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	var apiResponse entity.EventsData
	if err := json.Unmarshal(*body, &apiResponse); err != nil {
		return nil, err
	}

	log.Printf("[INFO] Время получения данных %s", time.Since(start))

	return apiResponse.Result.SportList, nil
}

func (api *API) GetLiveOneEvent(event *entity.Event) (*entity.Event, error) {
	urlString := api.cfg.Url + api.cfg.Live.OddsUrl + event.BreadCrumbInfo.FullUrl + "/tutte" // v.2.0 "/live-popular" // v.3.0 "/tutte"
	req, err := http.NewRequest(http.MethodGet, urlString, nil)
	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"User-Agent":           {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"},
		"Accept":               {"application/json, text/plain, */*"},
		"Accept-Encoding":      {"gzip, deflate, br, zstd"},
		"Accept-Language":      {"en;q=0.9"},
		"If-Modified-Since":    {event.SendTime.UTC().Format(http.TimeFormat)}, // "Tue, 14 Jan 2025 16:29:14 GMT"
		"Priority":             {"u=1, i"},
		"Referer":              {"https://www.ladbrokes.be/en/sports-live/"},
		"Sec-Ch-Ua":            {`"Chromium";v="130", "YaBrowser";v="24.12", "Not?A_Brand";v="99", "Yowser";v="2.5"`},
		"Sec-Ch-Ua-Mobile":     {"?0"},
		"Sec-Ch-Ua-Platform":   {`"Windows"`},
		"Sec-Fetch-Dest":       {"empty"},
		"Sec-Fetch-Mode":       {"cors"},
		"Sec-Fetch-Site":       {"same-origin"},
		"X-Eb-Accept-Language": {"en_BE"},
		"X-Eb-Marketid":        {"5"},
		"X-Eb-Platformid":      {"1"},
	}

	query := req.URL.Query()
	query.Add("prematch", "0")
	query.Add("live", "1")
	req.URL.RawQuery = query.Encode()

	event.SendTime = time.Now() // Запоминаем время отправки запроса

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		// Match data has not changed since the previous request.
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	var matchResponse entity.MatchData
	if err := json.Unmarshal(*body, &matchResponse); err != nil {
		return nil, err
	}

	return &matchResponse.Result, nil
}

func (api *API) GetPreMatchEvents(sportName shared.SportName) (*[]*entity.Event, error) {
	start := time.Now()

	sportUrl := ""
	switch sportName {
	case shared.SOCCER:
		sportUrl = "calcio" // Football
	case shared.TENNIS:
		sportUrl = "tennis"
	default:
		return nil, fmt.Errorf("incorrect events sport name: %s", sportName)
	}

	urlString := api.cfg.Url + api.cfg.Prematch.EventsUrl + sportUrl //+ "/tutte" // "/tutte" = All

	req, err := http.NewRequest(http.MethodGet, urlString, nil)
	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"User-Agent":      {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"},
		"Accept":          {"application/json, text/plain, */*"},
		"Accept-Encoding": {"gzip, deflate, br, zstd"},
		"Accept-Language": {"fr,en;q=0.9"},
		//"If-Modified-Since":    {time.Now().Add(-48 * time.Minute).UTC().Format(http.TimeFormat)}, // "Tue, 14 Jan 2025 16:29:14 GMT"
		//"If-None-Match":        {`W/"da2cbeac1c384c20a3720a799f4ca632"`},
		"Priority":             {"u=1, i"},
		"Referer":              {"https://www.ladbrokes.be/en/sports/"},
		"Sec-Ch-Ua":            {`"Chromium";v="130", "YaBrowser";v="24.12", "Not?A_Brand";v="99", "Yowser";v="2.5"`},
		"Sec-Ch-Ua-Mobile":     {"?0"},
		"Sec-Ch-Ua-Platform":   {`"Windows"`},
		"Sec-Fetch-Dest":       {"empty"},
		"Sec-Fetch-Mode":       {"cors"},
		"Sec-Fetch-Site":       {"same-origin"},
		"X-Eb-Accept-Language": {"en_BE"},
		"X-Eb-Marketid":        {"5"},
		"X-Eb-Platformid":      {"1"},
	}

	query := req.URL.Query()
	query.Add("prematch", "1")
	query.Add("live", "0")
	query.Add("temporalFilter", "TEMPORAL_FILTER_OGGI_DOMANI") // "TEMPORAL_FILTER_OGGI_DOMANI" = today and tomorrow
	req.URL.RawQuery = query.Encode()

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	var preMatchData entity.PreMatchData
	if err = json.Unmarshal(*body, &preMatchData); err != nil {
		return nil, err
	}

	events := make([]*entity.Event, 0, 256)

	for _, group := range preMatchData.Result.GroupList {
		//fmt.Printf("Данные на дату: %s. Количество: %d\n", time.Unix(group.Date/1000, 0).Add(time.Hour).UTC().Format(http.TimeFormat), len(group.EventList))
		for _, event := range group.EventList {

			// Оставляем только матчи с коэффициентами
			if len(event.BetGroupList) == 0 {
				continue
			}

			events = append(events, &event)
		}
	}

	log.Printf("[INFO] Время получения %s данных: %s. Количество матчей: %d", sportName, time.Since(start), len(events))

	return &events, nil
}

func (api *API) GetPreMatchOneEvent(event *entity.Event) (*entity.Event, error) {

	urlString := api.cfg.Url + api.cfg.Prematch.OddsUrl + event.BreadCrumbInfo.FullUrl + "/tutte" // v.3.0 "/tutte"
	req, err := http.NewRequest(http.MethodGet, urlString, nil)
	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"User-Agent":      {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"},
		"Accept":          {"application/json, text/plain, */*"},
		"Accept-Encoding": {"gzip, deflate, br, zstd"},
		"Accept-Language": {"fr,en;q=0.9"},
		//"If-Modified-Since":    {event.SendTime.UTC().Format(http.TimeFormat)}, // "Tue, 14 Jan 2025 16:29:14 GMT"
		"Priority":             {"u=1, i"},
		"Referer":              {"https://www.ladbrokes.be/en/sports/"},
		"Sec-Ch-Ua":            {`"Chromium";v="130", "YaBrowser";v="24.12", "Not?A_Brand";v="99", "Yowser";v="2.5"`},
		"Sec-Ch-Ua-Mobile":     {"?0"},
		"Sec-Ch-Ua-Platform":   {`"Windows"`},
		"Sec-Fetch-Dest":       {"empty"},
		"Sec-Fetch-Mode":       {"cors"},
		"Sec-Fetch-Site":       {"same-origin"},
		"X-Eb-Accept-Language": {"en_BE"},
		"X-Eb-Marketid":        {"5"},
		"X-Eb-Platformid":      {"1"},
	}

	query := req.URL.Query()
	query.Add("prematch", "1")
	query.Add("live", "0")
	req.URL.RawQuery = query.Encode()

	event.SendTime = time.Now() // Запоминаем время отправки запроса

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		// Match data has not changed since the previous request.
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	var matchResponse entity.MatchData
	if err := json.Unmarshal(*body, &matchResponse); err != nil {
		return nil, err
	}

	if matchResponse.Code != 1 {
		return nil, nil // errors.New(matchResponse.Description)
	}

	return &matchResponse.Result, nil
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
