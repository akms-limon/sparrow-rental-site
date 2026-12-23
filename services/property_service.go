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
	baseURL     string
	origin      string
	jsonService *JSONService
}

func NewPropertyService(baseURL, origin string, jsonService *JSONService) *PropertyService {
	return &PropertyService{baseURL: baseURL, origin: origin, jsonService: jsonService}
}

func (s *PropertyService) LoadProperties(
	locationSlug string,
) ([]models.PropertyItem, error) {
	slug := strings.Trim(strings.TrimSpace(locationSlug), "/")
	if slug == "" || strings.Contains(slug, "?") || strings.Contains(slug, "#") {
		return nil, fmt.Errorf("invalid location slug %q", locationSlug)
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

// Limit cards per section; images are selected locally during card construction.
func (s *PropertyService) filterValidProperties(candidates []models.PropertyItem) []models.PropertyItem {
	if len(candidates) > propertyLimit {
		return candidates[:propertyLimit]
	}
	return candidates
}
