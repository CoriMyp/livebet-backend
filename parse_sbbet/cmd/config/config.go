package config

import (
	"livebets/parse_sbbet/utils"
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
	Port         string `mapstructure:"port"`
}

type APIConfig struct {
	Url               string       `mapstructure:"url"`
	GrpcUrl           string       `mapstructure:"grpc_url"`
	OptionsUrl        string       `mapstructure:"options_url"`
	Timeout           int          `mapstructure:"timeout"`
	Live              StreamConfig `mapstructure:"live"`
	Prematch          StreamConfig `mapstructure:"prematch"`
	Proxy             string       `mapstructure:"proxy"`
	SportConfig       SportConfig  `mapstructure:"sport"`
	AskHomeTeamName   bool         `mapstructure:"ask_home_team_name"`
	PrintEvent        bool         `mapstructure:"print_event"`
	PrintParsedData   bool         `mapstructure:"print_parsed_data"`
	PrintUnparsedData bool         `mapstructure:"print_unparsed_data"`
	ParseLive         bool         `mapstructure:"parse_live"`
}

type StreamConfig struct {
	EventsInterval int `mapstructure:"events_interval"`
}

type SenderConfig struct {
	Url string `mapstructure:"url"`
}

type SportConfig struct {
	Football bool `mapstructure:"football"`
	Tennis   bool `mapstructure:"tennis"`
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
