package services

import (
	"fmt"
	"net/url"
	"strings"

	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"
)

const propertyLimit = 12

type PropertyService struct {
	baseURL         string
	origin          string
	imageBaseURL    string
	jsonService     *JSONService
	locationService *LocationService
	imageService    *PropertyImageService
}

func NewPropertyService(
	baseURL string,
	origin string,
	imageBaseURL string,
	jsonService *JSONService,
	locationService *LocationService,
	imageService *PropertyImageService,
) *PropertyService {
	return &PropertyService{
		baseURL:         baseURL,
		origin:          origin,
		imageBaseURL:    imageBaseURL,
		jsonService:     jsonService,
		locationService: locationService,
		imageService:    imageService,
	}
}

func (s *PropertyService) LoadProperties(
	keyword string,
) ([]models.PropertyItem, error) {
	slug := strings.Trim(strings.TrimSpace(keyword), "/")
	if slug == "" || strings.Contains(slug, "?") || strings.Contains(slug, "#") {
		return nil, fmt.Errorf("invalid location slug %q", keyword)
	}

	location := strings.ReplaceAll(slug, "/", ":")

	params := url.Values{}

	params.Set("items", "1")

	apiURL := utils.TravelAPIURL(
		s.baseURL,
		"/v1/category/details/"+location,
		params,
	)

	var response models.PropertyResponse

	err := s.jsonService.Fetch(
		apiURL,
		&response,
		s.origin,
	)
	if err != nil {
		return nil, err
	}

	candidates := collectProperties(response.Result)

	return s.filterValidProperties(candidates), nil
}

func collectProperties(
	result models.PropertyResult,
) []models.PropertyItem {
	properties := make([]models.PropertyItem, 0)

	seen := make(map[string]bool)

	addProperties := func(items []models.PropertyItem) {
		for _, item := range items {

			if item.ID == "" {
				continue
			}

			if seen[item.ID] {
				continue
			}

			// The new API may omit Published; do not reject such properties.

			if item.Property.IsActivityType {
				continue
			}

			seen[item.ID] = true

			properties = append(properties, item)
		}
	}

	addProperties(result.Items)

	for _, section := range result.Sections {
		addProperties(section.Items)
	}

	return properties
}

// Temporary mode: show API properties without checking the original image host.
// Every card uses the same fixed test image from utils.PropertyImageURL.
func (s *PropertyService) filterValidProperties(candidates []models.PropertyItem) []models.PropertyItem {
	if len(candidates) > propertyLimit {
		return candidates[:propertyLimit]
	}
	return candidates
}
