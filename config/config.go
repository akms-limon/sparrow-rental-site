package config

import (
	"fmt"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
)

type Config struct {
	BaseURL          string
	TravelAPIBaseURL string
	TravelAPIOrigin  string
	ImageBaseURL     string
	OfflineMode      bool
}

func Load() (*Config, error) {
	baseURL, err := requiredString("base_url")
	if err != nil {
		return nil, err
	}

	originURL, err := requiredString("origin_url")
	if err != nil {
		return nil, err
	}

	travelAPIBaseURL := optionalString("property_api_base_url")
	travelAPIOrigin := optionalString("travel_api_origin")
	imageBaseURL := optionalString("image_base_url")
	offlineMode, _ := beego.AppConfig.Bool("offline_mode")

	siteName, _, found := strings.Cut(originURL, ".")

	if !found || siteName == "" {
		return nil, fmt.Errorf("invalid origin_url")
	}

	return &Config{
		BaseURL: strings.TrimRight(baseURL, "/") +
			"/" + siteName + "/",

		TravelAPIBaseURL: strings.TrimRight(travelAPIBaseURL, "/"),
		TravelAPIOrigin:  travelAPIOrigin,
		ImageBaseURL:     strings.TrimRight(imageBaseURL, "/"),
		OfflineMode:      offlineMode,
	}, nil
}

func requiredString(key string) (string, error) {
	value, err := beego.AppConfig.String(key)
	if err != nil {
		return "", err
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return "", fmt.Errorf("%s is missing in app.conf", key)
	}

	return value, nil
}

func optionalString(key string) string {
	value, err := beego.AppConfig.String(key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}
