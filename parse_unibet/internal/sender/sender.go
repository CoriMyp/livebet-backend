package sender

import (
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"livebets/parse_unibet/cmd/config"
	"livebets/shared"
	"sync"
	"time"
)

type Sender struct {
	cfg      config.SenderConfig
	conn     *websocket.Conn
	sendChan <-chan *shared.GameData
}

func New(cfg config.SenderConfig, sendChan <-chan *shared.GameData) *Sender {
	conn := connectToAnalyzer(cfg)
	return &Sender{
		cfg:      cfg,
		conn:     conn,
		sendChan: sendChan,
	}
}

func connectToAnalyzer(cfg config.SenderConfig) *websocket.Conn {
	var analyzerConnection *websocket.Conn
	var err error
	for {
		analyzerConnection, _, err = websocket.DefaultDialer.Dial(cfg.Url, nil)
		if err != nil {
			log.Printf("[ERROR] Ошибка подключения к анализатору: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		break
	}
	return analyzerConnection
}

func (s *Sender) SendingToAnalyzer(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case gameData := <-s.sendChan:
			gameData.IsLive = true
			gameData.CreatedAt = time.Now()
			gameData.Source = shared.UNIBET

			byteMsg, err := json.MarshalIndent(gameData, "", "  ")
			if err != nil {
				continue
			}

			if err := s.conn.WriteMessage(websocket.TextMessage, byteMsg); err != nil {
				log.Printf("[ERROR] Ошибка отправки данных клиенту (%v): %v", s.conn.RemoteAddr(), err)
				continue
			}

		case <-ctx.Done():
			return
		}
	}
}
