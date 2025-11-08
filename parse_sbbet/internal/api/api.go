package api

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/rs/zerolog"
	"golang.org/x/net/http2"
	"google.golang.org/protobuf/proto"
	"io"
	"livebets/parse_sbbet/cmd/config"
	"livebets/parse_sbbet/internal/api/web_odds"
	"livebets/parse_sbbet/internal/entity"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	acceptLanguage = "en-US,en;q=0.9"

	// iPhone 16 Pro - Safari : Class A,A
	userAgent     = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	secUserAgent  = `"Safari"; v="117", "Not)A;Brand"; v="8"`
	secPlatform   = `"iOS"`
	secUserMobile = "?1"
)

type API struct {
	cfg           config.APIConfig
	client        *http.Client
	StatSessionId string
	StatPrefix    string
}

func New(cfg config.APIConfig) *API {
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()

	transport := &http.Transport{}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			logger.Error().Err(err).Msgf("Bad proxy URL: %s", cfg.Proxy)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
			logger.Info().Msgf("Transport proxy: %s", proxyURL.String())
		}
	}

	err := http2.ConfigureTransport(transport) // upgrade to HTTP2, while keeping http.Transport
	if err != nil {
		logger.Fatal().Err(err).Msg("Cannot transport upgrade to HTTP2 protocol")
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("Got error while creating cookie jar")
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   time.Second * time.Duration(cfg.Timeout),
		Jar:       jar,
	}

	return &API{
		cfg:    cfg,
		client: client,
	}
}

func (api *API) grpcRequest(grpcUrl string, grpcPath string, requestBody string) ([][]byte, error) {
	start := time.Now()
	requestUrl, _ := url.Parse(grpcUrl)
	requestUrl.Path = grpcPath
	req, err := http.NewRequest(http.MethodPost, requestUrl.String(), strings.NewReader(requestBody))
	if err != nil {
		return nil, err
	}

	req.Header = http.Header{
		"Accept":             {"application/grpc-web-text"},
		"Accept-Encoding":    {"gzip, deflate, br, zstd"},
		"Accept-Language":    {acceptLanguage},
		"Content-Length":     {fmt.Sprintf("%d", len(requestBody))},
		"Content-Type":       {"application/grpc-web-text"},
		"Origin":             {api.cfg.Url},
		"Priority":           {"u=1, i"},
		"Referer":            {api.cfg.Url + "/"},
		"Sec-Ch-Ua":          {secUserAgent},
		"Sec-Ch-Ua-Mobile":   {secUserMobile},
		"Sec-Ch-Ua-Platform": {secPlatform},
		"Sec-Fetch-Dest":     {"empty"},
		"Sec-Fetch-Mode":     {"cors"},
		"Sec-Fetch-Site":     {"same-site"},
		"User-Agent":         {userAgent},
		"X-Grpc-Web":         {"1"},
	}

	resp, err := api.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	grpcMessage := resp.Header.Get("Grpc-Message")
	if grpcMessage != "" {
		return nil, errors.New(grpcMessage)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if len(body) == 0 {
		return nil, errors.New("empty response body")
	}

	// trim GRPC message suffix
	if suffixIndex := bytes.LastIndex(body, []byte("=g")); suffixIndex != -1 {
		body = body[:suffixIndex+1]
	}

	// Every message starts with 'A' and ends with '='
	// "=A" this is end of one message and begin of another
	messages := bytes.Split(body, []byte("=A"))

	protoMessages := make([][]byte, 0, len(messages)+10)

	for i, message := range messages {
		messageStr := string(message)
		// Add symbols removed by messages := bytes.Split(body, []byte("=A"))
		if len(messageStr) > 1 {
			if i > 0 {
				messageStr = "A" + messageStr
			}
			messageStr += "="
		}

		decodedMessage, _ := base64.StdEncoding.DecodeString(messageStr)

		//  decoded message may contain several messages
		for len(decodedMessage) > 5 {
			// First 5 bytes of message contains proto message length
			// Proto message begins from decodedMessage[5:]
			protoLength, err := protoMessageLength(decodedMessage[:5])
			if err != nil {
				break
			}

			if len(decodedMessage) < int(protoLength)+5 {
				break
			}

			protoMessage := decodedMessage[5 : 5+protoLength]
			protoMessages = append(protoMessages, protoMessage)

			decodedMessage = decodedMessage[5+protoLength:]
		}
	}

	log.Printf("[INFO] Время получения GRPC страницы /%s %s. Body lenght: %d", grpcPath, time.Since(start), len(body))

	return protoMessages, nil
}

func protoMessageLength(message []byte) (length int, err error) {
	fourBytes := message[1:5]
	var protoLength int32
	err = binary.Read(bytes.NewReader(fourBytes), binary.BigEndian, &protoLength)
	if err != nil {
		return
	}
	return int(protoLength), nil
}

func (api *API) GetWebEvents() (liveEvents []*web_odds.Event, preMatchEvents []*web_odds.Event, err error) {
	eventsStreamOrderedPath := "odds_stream.OddsStreamService/WebEventsStreamOrdered"
	protoMessages, err := api.grpcRequest(api.cfg.GrpcUrl, eventsStreamOrderedPath, "AAAAAAA=")
	if err != nil {
		return
	}

	liveEvents = make([]*web_odds.Event, 0, 128)
	preMatchEvents = make([]*web_odds.Event, 0, 2024)

	for _, protoMessage := range protoMessages {
		stream := &web_odds.Stream{}
		err = proto.Unmarshal(protoMessage, stream)
		if err != nil {
			continue
		}

		for _, event := range stream.LiveEvents.Events {
			if event.IsDisabled || len(event.Odds) == 0 {
				continue
			}

			if !api.inSportFilter(event) {
				continue
			}

			liveEvents = append(liveEvents, event)
		}

		const preMatchTimeDiff = 48 * time.Hour
		timeNow := time.Now()

		for _, event := range stream.PrematchEvents.Events {
			if event.IsDisabled || len(event.Odds) == 0 {
				continue
			}

			if !api.inSportFilter(event) {
				continue
			}

			eventTime := time.Unix(event.Timestamp.TimeStamp, 0)

			// Matches that start no later than 48 hours
			diff := -timeNow.Sub(eventTime) // -(minus) before timeNow.Sub() is to diff will be > 0
			if diff < 0 || diff > preMatchTimeDiff {
				continue
			}

			preMatchEvents = append(preMatchEvents, event)
		}
	}

	return liveEvents, preMatchEvents, nil
}

func (api *API) inSportFilter(event *web_odds.Event) bool {
	return api.cfg.SportConfig.Tennis && entity.SportId(event.SportId) == entity.TennisId ||
		api.cfg.SportConfig.Football && entity.SportId(event.SportId) == entity.FootballId
}

func (api *API) GetLeagueInfo(leagueId int32) (leagueInfo entity.LeagueInfo, err error) {
	start := time.Now()

	protoReq := &web_odds.CompetitionId{Id: leagueId}
	protoByte, err := proto.Marshal(protoReq)
	if err != nil {
		return
	}

	//bodyByte := "\x00"             // Compressed-Flag (без сжатия)
	//bodyByte += "\x00\x00\x00\x04" // Message-Length = 4
	bodyByte := []byte("\x00\x00\x00\x00\x00")
	bodyByte[4] = byte(len(protoByte))
	bodyByte = append(bodyByte, protoByte...)

	reqBody := base64.StdEncoding.EncodeToString(bodyByte)

	competitionPath := "web_odds.WebOddsService/GetMissingCompetition"
	protoMessages, err := api.grpcRequest(api.cfg.OptionsUrl, competitionPath, reqBody)
	if err != nil {
		return
	}

	if len(protoMessages) == 0 {
		err = errors.New("response is empty")
		return
	}
	protoMessage := protoMessages[0]

	competitionMessage := &web_odds.CompetitionMessage{}
	err = proto.Unmarshal(protoMessage, competitionMessage)
	if err != nil {
		return
	}

	// "Germany" + " " + "Njemačka 1" || 'england engleska u21' || 'serbia srbija 2' || 'russia rusija 2'
	leagueInfo.LeagueName = competitionMessage.Sport.Location.Name + " " + competitionMessage.Competition.Name
	leagueInfo.SportId = entity.SportId(competitionMessage.Sport.Id)

	if len(leagueInfo.LeagueName) == 0 {
		err = errors.New("response league name is empty")
		return
	}

	log.Printf("[INFO] Sport ID: %d. League ID: %d League: \"%s\". Время получения league страницы %s.", leagueInfo.SportId, leagueId, leagueInfo.LeagueName, time.Since(start))

	return leagueInfo, nil
}
