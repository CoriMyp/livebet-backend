package config

import (
	"fmt"
	"livebets/auto_unibet/pkg/utils"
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
	Stake              int64 `mapstructure:"stake"`
	PostgresConfig     `mapstructure:"postgres"`
	RedisConfig        `mapstructure:"redis"`
	OutcomeStorage     `mapstructure:"outcome_storage"`
	ApiUnibetConfig    `mapstructure:"api_unibet"`
	TokenRefreshConfig `mapstructure:"token_refresh"`
}

type PostgresConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"db"`
	SSLMode  string `mapstructure:"sslmode"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	DB       int64  `mapstructure:"db"`
	Password string `mapstructure:"password"`
	HashTTL  int64  `mapstructure:"hash_ttl"`
}

type OutcomeStorage struct {
	RoiPositive   int `mapstructure:"roi_positive"`
	PositiveDelay int `mapstructure:"positive_delay"`
	ClearInterval int `mapstructure:"clear_interval"`
	DataTimeout   int `mapstructure:"data_timeout"`
}

type ApiUnibetConfig struct {
	ApiUrl      string `mapstructure:"api_url"`
	TokenUrl    string `mapstructure:"token_url"`
	LoginUrl    string `mapstructure:"login_url"`
	Proxy       string `mapstructure:"proxy"`
	Timeout     int    `mapstructure:"timeout"`
	BlockedTime int64  `mapstructure:"blocked_time"`
	SportsUrl   string `mapstructure:"sports_url"`
	Token       string `mapstructure:"token"`
}

type TokenRefreshConfig struct {
	CookiesInterval int `mapstructure:"cookies_interval"`
	TokenInterval   int `mapstructure:"token_interval"`
}

func (cfg PostgresConfig) ConnectionString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.SSLMode)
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
