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

	originURL, err := beego.AppConfig.String("origin_url")
	if err != nil {
		return nil, err
	}

	baseURL = strings.TrimSpace(baseURL)
	originURL = strings.TrimSpace(originURL)

	if baseURL == "" {
		return nil, fmt.Errorf("base_url is missing in app.conf")
	}

	if originURL == "" {
		return nil, fmt.Errorf("origin_url is missing in app.conf")
	}

	siteName, _, found := strings.Cut(originURL, ".")

	if !found || siteName == "" {
		return nil, fmt.Errorf("invalid origin_url")
	}

	return &Config{
		BaseURL: strings.TrimRight(baseURL, "/") + "/" + siteName + "/",
	}, nil
}
