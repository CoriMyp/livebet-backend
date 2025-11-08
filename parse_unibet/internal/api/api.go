package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"livebets/parse_unibet/cmd/config"
	"livebets/parse_unibet/internal/entity"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type API struct {
	cfg     config.APIConfig
	proxies map[string]bool
}

func New(cfg config.APIConfig) *API {
	fmt.Printf("Proxies: %v\n", cfg.Proxies)
	proxies := make(map[string]bool, len(cfg.Proxies))
	for _, proxy := range cfg.Proxies {
		proxies[proxy] = true
	}

	return &API{
		cfg:     cfg,
		proxies: proxies,
	}
}

const userAgent = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"

func (api *API) GetAllEvents(sport entity.SportId) ([]*entity.Event, error) {
	matches_url := strings.ReplaceAll(api.cfg.LiveUrl, "{sport}", strings.ToLower(string(sport)))

	req, err := http.NewRequest(
		http.MethodGet,
		api.cfg.Url+matches_url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	query.Add("lang", "en_US")
	query.Add("market", "BE")
	query.Add("client_id", "2")
	query.Add("channel_id", "1")
	query.Add("ncid", fmt.Sprintf("%d", time.Now().UnixMilli()))
	query.Add("useCombined", "true")
	req.URL.RawQuery = query.Encode()

	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "en-US;q=0.7,en;q=0.3")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Host", "eu1.offering-api.kambicdn.com")
	req.Header.Set("Origin", "https://www.unibet.be")
	req.Header.Set("Referer", "https://www.unibet.be/")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("User-Agent", userAgent)

	respBody := api.makeRequest(req)
	if respBody == nil {
		return nil, errors.New("response with empty body")
	}
	defer respBody.Close()

	encodedBody, err := gzip.NewReader(respBody)
	if err != nil {
		return nil, err
	}
	defer encodedBody.Close()

	body, err := io.ReadAll(encodedBody)
	if err != nil {
		return nil, err
	}

	bodyString := string(body)
	_ = bodyString

	if len(body) == 0 {
		return nil, errors.New("response with empty body")
	}

	var eventsData entity.ResponseEvents
	if err := json.Unmarshal(body, &eventsData); err != nil {
		return nil, err
	}

	return eventsData.Events, nil
}

func (api *API) GetEventOdds(matchId int64) (*entity.EventOdds, error) {
	odds_url := strings.ReplaceAll(api.cfg.ODDSUrl, "{matchId}", fmt.Sprintf("%d", matchId))
	req, err := http.NewRequest(
		http.MethodGet,
		api.cfg.Url+odds_url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	query.Add("lang", "en_US")
	query.Add("market", "BE")
	query.Add("client_id", "2")
	query.Add("channel_id", "1")
	query.Add("ncid", fmt.Sprintf("%d", time.Now().UnixMilli()))
	query.Add("includeParticipants", "true")
	req.URL.RawQuery = query.Encode()

	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "en-US;q=0.7,en;q=0.3")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Host", "eu1.offering-api.kambicdn.com")
	req.Header.Set("Origin", "https://www.unibet.be")
	req.Header.Set("Referer", "https://www.unibet.be/")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("User-Agent", userAgent)

	respBody := api.makeRequest(req)
	if respBody == nil {
		return nil, errors.New("response with empty body")
	}
	defer respBody.Close()

	encodedBody, err := gzip.NewReader(respBody)
	if err != nil {
		return nil, err
	}
	defer encodedBody.Close()

	var bodyBuffer bytes.Buffer
	_, err = bodyBuffer.ReadFrom(encodedBody)
	if err != nil {
		return nil, err
	}

	var requested entity.RequestedOdds
	if err = json.NewDecoder(&bodyBuffer).Decode(&requested); err != nil {
		return nil, err
	}

	return &entity.EventOdds{
		EventId:   matchId,
		BetOffers: requested.BetOffers,
	}, nil
}

func (api *API) getClient() (*http.Client, string) {
	proxy := api.getProxy()
	if proxy == nil {
		return nil, "proxy nil"
	}
	fmt.Printf("Choosen proxy: %s\n", *proxy)

	proxyURL, err := url.Parse(*proxy)
	if err != nil {
		fmt.Printf("Wrong proxy URL: %v\n", err)
		api.blockProxy(*proxy)
		return nil, *proxy
	}

	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
	}

	return &http.Client{
		Transport: transport,
		Timeout:   time.Second * time.Duration(api.cfg.Timeout),
	}, *proxy
}

func (api *API) makeRequest(req *http.Request) io.ReadCloser {
	client, proxy := api.getClient()
	if client == nil {
		fmt.Printf("client is nil\n")
		api.blockProxy(proxy)
		return nil
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[CLIENT.DO ERROR]: %v\n", err)
		api.blockProxy(proxy)
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("status code: %d\n", resp.StatusCode)
		api.blockProxy(proxy)
		return nil
	}

	return resp.Body
}

func (api *API) blockProxy(proxy string) {
	fmt.Printf("[BLOCKED PROXY] %s\n", proxy)
	api.proxies[proxy] = false
}

func (api *API) getProxy() *string {
	for proxy, isActive := range api.proxies {
		if isActive {
			return &proxy
		}
	}
	log.Fatalln("No active proxies")
	return nil
}
