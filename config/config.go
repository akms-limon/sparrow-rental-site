package config

import (
	"fmt"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
)

type Config struct {
	BaseURL string
}

func Load() (*Config, error) {
	baseURL, err := beego.AppConfig.String("base_url")
	if err != nil {
		return nil, err
	}

	baseURL = strings.TrimSpace(baseURL)

	if baseURL == "" {
		return nil, fmt.Errorf("base_url is missing in app.conf")
	}

	return &Config{
		BaseURL: baseURL,
	}, nil
}