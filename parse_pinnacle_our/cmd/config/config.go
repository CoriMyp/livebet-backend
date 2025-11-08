package config

import (
	"livebets/parse_pinnacle_our/utils"
	"reflect"
	"strings"
	"sync"

	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

var (
	once         sync.Once
	cachedConfig AppConfig
)

type AppConfig struct {
	UserConfig   UserConfig   `mapstructure:"user"`
	APIConfig    APIConfig    `mapstructure:"pin"`
	SenderConfig SenderConfig `mapstructure:"sender"`
	Port         string       `mapstructure:"port"`
}

type UserConfig struct {
	Email            string `mapstructure:"email"`
	Password         string `mapstructure:"password"`
	CaptchaSolverKey string `mapstructure:"capsolver_key"`
}

type APIConfig struct {
	Url         string       `mapstructure:"url"`
	EventsUrl   string       `mapstructure:"events_url"`
	OddsUrl     string       `mapstructure:"odds_url"`
	Proxy       string       `mapstructure:"proxy"`
	Timeout     int          `mapstructure:"timeout"`
	Live        StreamConfig `mapstructure:"live"`
	Prematch    StreamConfig `mapstructure:"prematch"`
	SportConfig SportConfig  `mapstructure:"sport"`
	ParseLive   bool         `mapstructure:"parse_live"`
}

type StreamConfig struct {
	EventsInterval int `mapstructure:"events_interval"`
	OddsInterval   int `mapstructure:"odds_interval"`
}

type SportConfig struct {
	Football   bool `mapstructure:"football"`
	Tennis     bool `mapstructure:"tennis"`
	Basketball bool `mapstructure:"basketball"`
}

type SenderConfig struct {
	Url string `mapstructure:"url"`
}

func ProvideAppMPConfig() (AppConfig, error) {
	var err error
	once.Do(func() {
		viper.AutomaticEnv()
		viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		viper.AddConfigPath("configs")
		viper.SetConfigName("common")
		viper.SetConfigType("yml")
		err = viper.ReadInConfig()
		if err != nil {
			return
		}

		BindEnvs(cachedConfig)

		hooks := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(utils.DefaultDecodeHooks()...))
		err = viper.Unmarshal(&cachedConfig, hooks)
		if err != nil {
			return
		}
	})

	return cachedConfig, err
}

func BindEnvs(iface interface{}, parts ...string) {
	ifv := reflect.ValueOf(iface)
	ift := reflect.TypeOf(iface)
	for i := 0; i < ift.NumField(); i++ {
		v := ifv.Field(i)
		t := ift.Field(i)
		tv, ok := t.Tag.Lookup("mapstructure")
		if !ok {
			continue
		}
		switch v.Kind() {
		case reflect.Struct:
			BindEnvs(v.Interface(), append(parts, tv)...)
		default:
			viper.BindEnv(strings.Join(append(parts, tv), "."))
		}
	}
}
