package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"livebets/parse_pinnacle_our/cmd/config"
	"livebets/parse_pinnacle_our/internal/entity"
	"livebets/parse_pinnacle_our/internal/user"
	"livebets/parse_pinnacle_our/internal/utils"
	"net/http"
	"net/url"
	"time"
)

const (
	eventsURL = "https://api.arcadia.pinnacle.com/0.1/sports/%d/matchups/live"
	oddsURL   = "https://api.arcadia.pinnacle.com/0.1/sports/%d/markets/live/straight"
)

const (
	ODDS_FORMAT      = "Decimal"
	SINCE            = "0" // важный параметр, чтобы цены передавались актуальные
	preMatchTimeDiff = 48 * time.Hour
)

type API struct {
	cfg    config.APIConfig
	client *http.Client
	user   *user.User
}

func NewClient(cfg config.APIConfig) *http.Client {

	transport := &http.Transport{}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			fmt.Printf("[ERROR] Неверный URL прокси: %v\n", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   time.Second * time.Duration(cfg.Timeout),
	}
}

func New(cfg config.APIConfig, client *http.Client, user *user.User) *API {
	return &API{
		cfg:    cfg,
		client: client,
		user:   user,
	}
}

func (api *API) GetEvents(sportId entity.SportId) ([]*entity.Event, error) {
	urlString := fmt.Sprintf(eventsURL, sportId)
	req, err := http.NewRequest(http.MethodGet, urlString, nil)
	if err != nil {
		return nil, err
	}

	params := req.URL.Query()
	params.Add("withSpecials", "false")
	params.Add("brandId", "0")
	req.URL.RawQuery = params.Encode()

	resp := &http.Response{}
	for attempts := 0; attempts < 2; attempts++ {
		headers, err := api.user.GetHeaders(false)
		if err != nil {
			return nil, err
		}

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err = api.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			break
		}

		if resp.StatusCode == http.StatusUnauthorized {
			if err = api.user.Login(); err != nil {
				return nil, err
			}
		}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := utils.GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	bodyStr := string(*body)
	_ = bodyStr

	var events []*entity.Event
	if err = json.Unmarshal(*body, &events); err != nil {
		return nil, err
	}

	return events, nil
}

func (api *API) GetOdds(sportId entity.SportId, isLive string) ([]*entity.EventOdd, error) {
	urlString := fmt.Sprintf(oddsURL, sportId)
	req, err := http.NewRequest(http.MethodGet, urlString, nil)
	if err != nil {
		return nil, err
	}

	params := req.URL.Query()
	params.Add("primaryOnly", "false")
	params.Add("withSpecials", "false")
	req.URL.RawQuery = params.Encode()

	resp := &http.Response{}
	for attempts := 0; attempts < 2; attempts++ {
		headers, err := api.user.GetHeaders(false)
		if err != nil {
			return nil, err
		}

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err = api.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			break
		}

		if resp.StatusCode == http.StatusUnauthorized {
			if err = api.user.Login(); err != nil {
				return nil, err
			}
		}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	body, err := utils.GetResponseBody(resp)
	if err != nil {
		return nil, err
	}

	bodyStr := string(*body)
	_ = bodyStr

	var odds []*entity.EventOdd
	if err = json.Unmarshal(*body, &odds); err != nil {
		return nil, err
	}

	return odds, nil
}
