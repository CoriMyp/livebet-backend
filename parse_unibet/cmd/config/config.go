package config

import (
	"livebets/parse_unibet/utils"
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
	APIConfig    `mapstructure:"api"`
	SenderConfig `mapstructure:"sender"`
	SportConfig  `mapstructure:"sport"`
	Port         string `mapstructure:"port"`
}

type APIConfig struct {
	Url           string   `mapstructure:"url"`
	Timeout       int      `mapstructure:"timeout"`
	Proxies       []string `mapstructure:"proxies"`
	LiveUrl       string   `mapstructure:"live_url"`
	PreMatchUrl   string   `mapstructure:"prematch_url"`
	ODDSUrl       string   `mapstructure:"odds_url"`
	IntervalMatch int      `mapstructure:"interval_match"`
	IntervalODDS  int      `mapstructure:"interval_odds"`
}

type SenderConfig struct {
	Url string `mapstructure:"url"`
}

type SportConfig struct {
	Football   bool `mapstructure:"football"`
	Tennis     bool `mapstructure:"tennis"`
	Basketball bool `mapstructure:"basketball"`
}

func ProvideAppMPConfig() (AppConfig, error) {
	var err error
	once.Do(func() {
		viper.AutomaticEnv()
		viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		viper.AddConfigPath("configs")
		viper.SetConfigName("common")
		viper.SetConfigType("yaml")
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
