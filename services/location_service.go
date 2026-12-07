package services

import (
	"fmt"
	"net/url"
	"strings"

	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"
)

type LocationService struct {
	baseURL     string
	origin      string
	jsonService *JSONService
}

func NewLocationService(
	baseURL string,
	origin string,
	jsonService *JSONService,
) *LocationService {
	return &LocationService{
		baseURL:     baseURL,
		origin:      origin,
		jsonService: jsonService,
	}
}

func (s *LocationService) ResolveLocation(keyword string) (string, error) {
	keyword = strings.TrimSpace(keyword)

	if keyword == "" {
		return "", fmt.Errorf("location keyword is empty")
	}

	params := url.Values{}
	params.Set("keyword", keyword)

	apiURL := utils.TravelAPIURL(
		s.baseURL,
		"/location",
		params,
	)

	var response models.LocationResponse

	err := s.jsonService.Fetch(
		apiURL,
		&response,
		s.origin,
	)
	if err != nil {
		return "", fmt.Errorf(
			"failed to resolve location %q: %w",
			keyword,
			err,
		)
	}

	slug := strings.TrimSpace(response.GeoInfo.LocationSlug)

	if slug == "" {
		return "", fmt.Errorf(
			"location slug not found for %q",
			keyword,
		)
	}

	return slug, nil
}
