package utils

import "strings"

func BuildJSONURL(baseURL, requestPath string) string {
	page := strings.Trim(requestPath, "/")

	if page == "" {
		page = "home"
	}

	return strings.TrimRight(baseURL, "/") + "/" + page + ".json"
}