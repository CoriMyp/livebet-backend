package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"livebets/parse_betcenter/cmd/config"
	"livebets/parse_betcenter/internal/entity"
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

func (api *API) GetAllMatches() ([]entity.Game, error) {
	start := time.Now()

	payloadJsonString := `{"gameTypes": [1]}`

	req, err := http.NewRequest(
		http.MethodPost,
		api.cfg.Url+api.cfg.MatchesUrl,
		bytes.NewBuffer([]byte(payloadJsonString)),
	)
	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"User-Agent":      {"Mozilla/5.0 (X11; Linux x86_64; rv:129.0) Gecko/20100101 Firefox/129.0"},
		"Accept":          {"application/json, text/plain, */*"},
		"Accept-Language": {"en-US,en;q=0.5"},
		"Accept-Encoding": {"gzip, deflate, br, zstd"},
		"x-system-id":     {"0"},
		"x-language":      {"2"},
		"Content-Type":    {"application/json"},
		"Origin":          {"https://www.betcenter.be"},
		"Connection":      {"keep-alive"},
		"Referer":         {"https://www.betcenter.be/"},
		"Sec-Fetch-Dest":  {"empty"},
		"Sec-Fetch-Mode":  {"cors"},
		"Sec-Fetch-Site":  {"same-site"},
		"Priority":        {"u=0"},
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.Body == nil {
		return nil, err // err ?
	}

	encodedBody, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, err
	}
	defer encodedBody.Close()

	body, err := io.ReadAll(encodedBody)
	if err != nil {
		return nil, err
	}

	var apiResponse entity.RequestMatchData
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, err
	}

	matches := make([]entity.Game, 0, 32)

	for _, match := range apiResponse.Games {
		// Оставляем только матчи с коэффициентами
		if len(match.Markets) == 0 {
			continue
		}
		matches = append(matches, match)
	}

	elapsed := time.Since(start)
	log.Printf("[INFO] Время получения данных %s", elapsed)

	return matches, nil
}
