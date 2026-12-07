package utils

import (
	"net/url"
	"strings"
)

func TravelAPIURL(
	baseURL string,
	path string,
	params url.Values,
) string {

	apiURL := strings.TrimRight(baseURL, "/") +
		"/" + strings.TrimLeft(path, "/")

	if len(params) > 0 {
		apiURL += "?" + params.Encode()
	}

	return apiURL
}
