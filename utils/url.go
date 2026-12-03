package utils

import (
	"fmt"
	"net/url"
	"strings"
)

func BuildJSONURL(baseURL, requestPath string) (string, error) {
	page := strings.Trim(requestPath, "/")

	if page == "" {
		page = "home"
	}

	segments := strings.Split(page, "/")

	for i, segment := range segments {
		if segment == "" || segment == "." ||
			segment == ".." ||
			strings.ContainsAny(segment, "\\\x00") {
			return "", fmt.Errorf("invalid page path")
		}

		segments[i] = url.PathEscape(segment)
	}

	return strings.TrimRight(baseURL, "/") +
		"/" + strings.Join(segments, "/") + ".json", nil
}
