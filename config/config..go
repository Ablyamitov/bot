package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"

	_ "github.com/joho/godotenv"
)

const (
	AppEnv      = "APP_ENV"
	LocalEnv    = "local"
	DefaultPath = "./config/config."

	BotapiDBURL = "BOTAPI_DB_URL"
	BotToken    = "BOT_TOKEN"
)

type Configuration struct {
	DB         DB         `yaml:"db"`
	Migration  Migration  `yaml:"migration"`
	Bot        Bot        `yaml:"bot"`
	HTTPServer HTTPServer `yaml:"http_server"`
}

type HTTPServer struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type DB struct {
	BotapiURL       string `yaml:"botapi_url"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

type Migration struct {
	BotapiPath string `yaml:"botapi_path"`
}

type Bot struct {
	Token  string `yaml:"token"`
	Update struct {
		Offset  int `json:"offset"`
		Timeout int `json:"timeout"`
	} `yaml:"update"`
}

func NewConfig() *Configuration {
	return &Configuration{}
}
func LoadConfig() (*Configuration, error) {

	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	config := NewConfig()

	env := os.Getenv(AppEnv)
	if env == "" {
		env = LocalEnv
	}
	configPath := fmt.Sprintf("%s%s.yaml", DefaultPath, env)

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error reading config.yaml: %v", err)
	}
	err = yaml.Unmarshal(configFile, &config)

	if err != nil {
		return nil, fmt.Errorf("error parsing config.yaml: %v", err)
	}

	config.DB.BotapiURL = getEnv(BotapiDBURL, config.DB.BotapiURL)
	config.Bot.Token = getEnv(BotToken, config.Bot.Token)

	return config, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
